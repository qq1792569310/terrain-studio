package render

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
)

type waterScope struct {
	rect   [4]float32
	planes [6][4]float32 // WC3外平面；最小支持角全部<0才接纳。
}
type waterDraw struct {
	chunk   *waterChunk
	typ     *waterType
	phase   WaterPhaseState
	texture AssetKey
}
type waterFrame struct {
	phase  []WaterPhaseState
	scope  waterScope
	active []*waterChunk
	hash   AssetKey
	stats  WaterFrameStats
}

func encodeWaterPhase(b *bytes.Buffer, p WaterPhaseState) {
	waterKey(b, p.Definition)
	waterWord(b, uint32(p.UpdateSerial))
	waterWord(b, uint32(p.UpdateSerial>>32))
	for _, v := range p.Offset {
		waterFloat(b, v)
	}
	for _, v := range p.Direction {
		waterWord(b, uint32(v))
	}
	waterFloat(b, p.TextureTime)
	waterWord(b, uint32(p.TextureIndex))
}
func equalWaterPhase(a, b WaterPhaseState) bool {
	var x, y bytes.Buffer
	encodeWaterPhase(&x, a)
	encodeWaterPhase(&y, b)
	return bytes.Equal(x.Bytes(), y.Bytes())
}
func (w *waterData) validatePhase(input *WaterFrameInput) ([]WaterPhaseState, error) {
	if input == nil || input.CatalogHash != w.catalog || len(input.Types) != len(w.types) {
		return nil, fmt.Errorf("%w：水目录/完整相位输入", ErrConflict)
	}
	owned := append([]WaterPhaseState(nil), input.Types...)
	for i, p := range owned {
		if p.Definition != w.types[i].definition.Key || p.TextureIndex < 0 || int(p.TextureIndex) >= len(w.types[i].definition.Frames) || !finite(p.TextureTime) || p.TextureTime < 0 {
			return nil, fmt.Errorf("%w：水%d相位身份/索引/时基", ErrInvalidInput, i)
		}
		for a := 0; a < 3; a++ {
			if !finite(p.Offset[a]) || (p.Direction[a] != 1 && p.Direction[a] != -1) {
				return nil, fmt.Errorf("%w：水%d偏移/方向", ErrInvalidInput, i)
			}
		}
		if len(w.lastPhase) != 0 {
			old := w.lastPhase[i]
			if p.UpdateSerial < old.UpdateSerial || p.UpdateSerial == old.UpdateSerial && !equalWaterPhase(p, old) {
				return nil, fmt.Errorf("%w：水实际update序号倒退或同号异正文", ErrConflict)
			}
		}
	}
	return owned, nil
}

// 只生成当前Vulkan相机的scope；不声称它是原KKWE256B相机现场逐bit副本。
func makeWaterScope(view ViewState) (waterScope, error) {
	var out waterScope
	m := multiply(view.Projection, view.View)
	inv, ok := inverseWaterMatrix(m)
	if !ok {
		return out, fmt.Errorf("%w：水相机scope不可逆", ErrInvalidInput)
	}
	lo, hi := [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
	for i := 0; i < 8; i++ {
		clip := [4]float64{-1, -1, 0, 1}
		if i&1 != 0 {
			clip[0] = 1
		}
		if i&2 != 0 {
			clip[1] = 1
		}
		if i&4 != 0 {
			clip[2] = 1
		}
		var p [4]float64
		for r := 0; r < 4; r++ {
			for c := 0; c < 4; c++ {
				p[r] += inv[c*4+r] * clip[c]
			}
		}
		if p[3] == 0 {
			return out, fmt.Errorf("%w：水相机无有限远角", ErrUnsupported)
		}
		wc := [2]float64{p[0] / p[3], p[2] / p[3]}
		for a, n := range wc {
			if math.IsNaN(n) || math.IsInf(n, 0) {
				return out, fmt.Errorf("%w：水相机范围非有限", ErrInvalidInput)
			}
			lo[a] = min(lo[a], n)
			hi[a] = max(hi[a], n)
		}
	}
	for a := 0; a < 2; a++ {
		l, h := float32(lo[a]), float32(hi[a])
		if !finite(l) || !finite(h) {
			return out, fmt.Errorf("%w：水相机范围越f32域", ErrInvalidInput)
		}
		if float64(l) > lo[a] {
			l = math.Nextafter32(l, float32(math.Inf(-1)))
		}
		if float64(h) < hi[a] {
			h = math.Nextafter32(h, float32(math.Inf(1)))
		}
		out.rect[a], out.rect[a+2] = l, h
	}
	// clip内域x+w/w-x/y+w/w-y/z/w-z>=0，取负后转WC3的XZY。
	for i := 0; i < 6; i++ {
		var q [4]float32
		for c := 0; c < 4; c++ {
			switch i {
			case 0:
				q[c] = -(m[c*4] + m[c*4+3])
			case 1:
				q[c] = m[c*4] - m[c*4+3]
			case 2:
				q[c] = -(m[c*4+1] + m[c*4+3])
			case 3:
				q[c] = m[c*4+1] - m[c*4+3]
			case 4:
				q[c] = -m[c*4+2]
			case 5:
				q[c] = m[c*4+2] - m[c*4+3]
			}
			if !finite(q[c]) {
				return out, fmt.Errorf("%w：水相机平面越界", ErrInvalidInput)
			}
		}
		out.planes[i] = [4]float32{q[0], q[2], q[1], q[3]}
	}
	return out, nil
}
func inverseWaterMatrix(m [16]float32) ([16]float64, bool) {
	var a [4][8]float64
	for r := 0; r < 4; r++ {
		for c := 0; c < 4; c++ {
			a[r][c] = float64(m[c*4+r])
		}
		a[r][4+r] = 1
	}
	for c := 0; c < 4; c++ {
		pivot := c
		for r := c + 1; r < 4; r++ {
			if math.Abs(a[r][c]) > math.Abs(a[pivot][c]) {
				pivot = r
			}
		}
		if a[pivot][c] == 0 {
			return [16]float64{}, false
		}
		a[c], a[pivot] = a[pivot], a[c]
		s := a[c][c]
		for j := 0; j < 8; j++ {
			a[c][j] /= s
		}
		for r := 0; r < 4; r++ {
			if r == c {
				continue
			}
			v := a[r][c]
			for j := 0; j < 8; j++ {
				a[r][j] -= v * a[c][j]
			}
		}
	}
	var out [16]float64
	for r := 0; r < 4; r++ {
		for c := 0; c < 4; c++ {
			v := a[r][c+4]
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return out, false
			}
			out[c*4+r] = v
		}
	}
	return out, true
}
func (s waterScope) accepts(c *waterChunk) bool {
	if !(c.min[0] < s.rect[2] && c.min[1] < s.rect[3] && c.max[0] > s.rect[0] && c.max[1] > s.rect[1]) {
		return false
	}
	for _, p := range s.planes {
		var v [3]float32
		for a := 0; a < 3; a++ {
			v[a] = c.min[a]
			if p[a] < 0 {
				v[a] = c.max[a]
			}
		}
		d := float32(((float64(v[0])*float64(p[0]) + float64(v[1])*float64(p[1])) + float64(v[2])*float64(p[2])) + float64(p[3]))
		if d >= 0 {
			return false
		}
	}
	return true
}

func (r *Renderer) prepareWaterFrame(input *WaterFrameInput, f *classicFrame) error {
	w := r.scene.water
	if w == nil {
		if input != nil {
			return fmt.Errorf("%w：无水场景带水相位", ErrConflict)
		}
		return nil
	}
	phase, err := w.validatePhase(input)
	if err != nil {
		return err
	}
	if !r.view.NativeCamera.Present {
		return fmt.Errorf("%w：水排序缺少同包原相机", ErrInvalidInput)
	}
	scope, err := makeWaterScope(r.view)
	if err != nil {
		return err
	}
	wf := &waterFrame{phase: phase, scope: scope}
	wf.stats.Types = uint64(len(w.types))
	wf.stats.ChangedChunks = w.lastUpdate.ChangedChunks
	wf.stats.GeometryCreated = w.lastUpdate.GeometryCreated
	wf.stats.GeometryRetired = w.lastUpdate.GeometryRetired
	for _, c := range w.chunks {
		if scope.accepts(c) {
			wf.active = append(wf.active, c)
		}
	}
	wf.stats.ActiveChunks = uint64(len(wf.active))
	eye := r.view.NativeCamera.Eye
	for ti := len(w.types) - 1; ti >= 0; ti-- {
		for _, c := range wf.active {
			wf.stats.QueueCollected++
			f.stats.Queue24Collected++
			x, y, z := float64(c.center[0])-float64(eye[0]), float64(c.center[1])-float64(eye[1]), float64(c.center[2])-float64(eye[2])
			dist := float32(z*z + x*x + y*y)
			if !finite(dist) {
				return fmt.Errorf("%w：水排序距离非有限", ErrInvalidInput)
			}
			wf.stats.Quads += uint64(c.geometry[ti].count / 6)
			if len(f.q24) >= nativeQueueLimit {
				continue
			}
			p := phase[ti]
			d := &waterDraw{chunk: c, typ: &w.types[ti], phase: p, texture: w.types[ti].definition.Frames[p.TextureIndex].Texture}
			f.q24 = append(f.q24, modelRecord24{words: [6]uint32{5, uint32(0xffffff9c), math.Float32bits(dist), 0x57415452, uint32(c.index + 1), uint32(ti)}, water: d})
			wf.stats.QueueAccepted++
		}
	}
	f.water = wf
	return nil
}
func (r *Renderer) finishWaterFrame(f *classicFrame) {
	if f.water == nil {
		return
	}
	var b bytes.Buffer
	b.WriteString("v3-water-sample-v1\x00")
	waterKey(&b, r.scene.water.catalog)
	for _, p := range f.water.phase {
		encodeWaterPhase(&b, p)
	}
	b.Write(f.uniform)
	for _, c := range f.water.active {
		waterWord(&b, uint32(c.index))
		waterKey(&b, c.digest)
	}
	for _, record := range f.q24 {
		raw := record.bytes()
		b.Write(raw[:])
	}
	f.water.hash = AssetKey(sha256.Sum256(b.Bytes()))
}
