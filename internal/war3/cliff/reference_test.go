package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"math/big"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 参考端只消费手写7B/MDX数组；不调用生产numeric/matrix/selection来制造期望。
// 算术用另一套256位计算后逐条量化到64位；三角函数固定160项高精度级数。
func rr(v float64) *big.Float       { return new(big.Float).SetPrec(256).SetFloat64(v) }
func rq(v *big.Float) *big.Float    { return new(big.Float).SetPrec(64).SetMode(big.ToNearestEven).Set(v) }
func ra(a, b *big.Float) *big.Float { return rq(new(big.Float).SetPrec(256).Add(a, b)) }
func rs(a, b *big.Float) *big.Float { return rq(new(big.Float).SetPrec(256).Sub(a, b)) }
func rm(a, b *big.Float) *big.Float { return rq(new(big.Float).SetPrec(256).Mul(a, b)) }
func rd(a, b *big.Float) *big.Float { return rq(new(big.Float).SetPrec(256).Quo(a, b)) }
func rf(v *big.Float) float32       { f, _ := v.Float32(); return f }
func r32(v float32) *big.Float      { return rr(float64(v)) }
func rsqrt(v *big.Float) *big.Float { return rq(new(big.Float).SetPrec(256).Sqrt(v)) }
func rtrig(x float32, cos bool) *big.Float {
	return rq(rtrigHigh(x, cos))
}
func rtrigHigh(x float32, cos bool) *big.Float {
	term := rr(float64(x))
	if cos {
		term = rr(1)
	}
	sum := rr(0)
	xx := new(big.Float).SetPrec(256).Mul(rr(float64(x)), rr(float64(x)))
	for i := 0; i < 160; i++ {
		sum.Add(sum, term)
		a, b := 2*i+2, 2*i+3
		if cos {
			a, b = 2*i+1, 2*i+2
		}
		term = new(big.Float).SetPrec(256).Mul(term, xx)
		term.Quo(term, rr(float64(a*b)))
		term.Neg(term)
	}
	return sum
}
func rangle() float32 {
	return rf(rm(r32(rf(rm(r32(math.Float32frombits(0x40490fdb)), r32(math.Float32frombits(0x3bb60b61))))), rr(-90)))
}
func rrotate(p Vec3) Vec3 {
	return rworld(p, Vec3{})
}
func rworld(p, anchor Vec3) Vec3 {
	s, c := rtrig(rangle(), false), rtrig(rangle(), true)
	c32, s32 := rf(c), rf(s)
	t32 := rf(rs(rr(1), c))
	zscale := rf(ra(r32(t32), c))
	return Vec3{rf(ra(ra(rm(r32(-s32), r32(p[1])), rm(r32(c32), r32(p[0]))), r32(anchor[0]))), rf(ra(ra(rm(r32(s32), r32(p[0])), rm(r32(c32), r32(p[1]))), r32(anchor[1]))), rf(ra(rm(r32(zscale), r32(p[2])), r32(anchor[2])))}
}
func rpointXY(w uint32, origin Vec2, id PointID) Vec2 {
	x := uint32(int64(math.Trunc((float64(uint32(id)%w)*128 + float64(origin[0]) + 32768) / 128)))
	y := uint32(int64(math.Trunc((float64(uint32(id)/w)*128 + float64(origin[1]) + 32768) / 128)))
	p := (y | x<<9) << 14
	return Vec2{float32((p>>23)&511)*128 - 32768, float32((p>>14)&511)*128 - 32768}
}
func rraw(points [][7]byte, id PointID) float32 {
	return float32(int32(binary.LittleEndian.Uint16(points[id][:2])&16383)-8192) / 4
}
func rnormal(w, h uint32, origin Vec2, p [][7]byte, id PointID) Vec3 {
	x, y := uint32(id)%w, uint32(id)/w
	dx, dy, hx, hy := float32(1), float32(1), float32(0), float32(0)
	if x > 0 && x+1 < w {
		a, b := rpointXY(w, origin, id-1), rpointXY(w, origin, id+1)
		dx = b[0] - a[0]
		hx = rraw(p, id+1) - rraw(p, id-1)
	}
	if y > 0 && y+1 < h {
		a, b := rpointXY(w, origin, id-PointID(w)), rpointXY(w, origin, id+PointID(w))
		dy = b[1] - a[1]
		hy = rraw(p, id+PointID(w)) - rraw(p, id-PointID(w))
	}
	nx := rs(rm(r32(hy), rr(0)), rm(r32(dy), r32(hx)))
	ny := rs(rm(r32(hx), rr(0)), rm(r32(hy), r32(dx)))
	nz := rm(r32(dy), r32(dx))
	zs := rf(nz)
	l := ra(ra(rm(nz, r32(zs)), rm(ny, ny)), rm(nx, nx))
	inv := rd(rr(1), rsqrt(l))
	is := rf(inv)
	return Vec3{rf(rm(nx, inv)), rf(rm(ny, r32(is))), rf(rm(r32(zs), r32(is)))}
}
func rbits(t *testing.T, got, want Vec3) {
	t.Helper()
	for i := range got {
		if math.Float32bits(got[i]) != math.Float32bits(want[i]) {
			t.Fatalf("分量%d got=%08x %g want=%08x %g", i, math.Float32bits(got[i]), got[i], math.Float32bits(want[i]), want[i])
		}
	}
}
func rlimits() Limits { return Limits{InstanceBudgetBytes, InstanceBudgetBytes} }
func rground(t *testing.T) *water.GroundDefinition {
	t.Helper()
	g, e := water.CompileGround(water.GroundRules{MaxHeight: 1536})
	if e != nil {
		t.Fatal(e)
	}
	return g
}
func rsnapshot(t *testing.T, w, h uint32, origin Vec2) (*GridLayout, GroundSnapshot) {
	t.Helper()
	l, e := CompileLayout(GridInput{w, h, origin})
	if e != nil {
		t.Fatal(e)
	}
	p := make([][7]byte, uint64(w)*uint64(h))
	for i := range p {
		binary.LittleEndian.PutUint16(p[i][:2], 8192)
		p[i][6] = 2
	}
	return l, GroundSnapshot{Stamp: GroundStamp{"手写夹具", sha256.Sum256([]byte("手写原W3E")), 1}, View: water.GroundView{Width: w, Height: h, Points: p, Deformation: water.GroundDeformationInactive}, Ground: rground(t)}
}
func rheight(p *[7]byte, v uint16) {
	old := binary.LittleEndian.Uint16(p[:2])
	binary.LittleEndian.PutUint16(p[:2], old&0xc000|v&0x3fff)
}
func rchunk(tag string, b []byte) []byte {
	out := append([]byte(nil), tag...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(b)))
	return append(out, b...)
}
func ru32(v ...uint32) []byte {
	var b []byte
	for _, n := range v {
		b = binary.LittleEndian.AppendUint32(b, n)
	}
	return b
}
func rvec(v ...float32) []byte {
	var b []byte
	for _, n := range v {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(n))
	}
	return b
}
func rsource(t *testing.T, positions, normals []Vec3, layerCount int, primitiveType uint32) *mdx.TerrainSourceDefinition {
	t.Helper()
	verts, nrms := ru32(uint32(len(positions))), ru32(uint32(len(normals)))
	for _, v := range positions {
		verts = append(verts, rvec(v[:]...)...)
	}
	for _, v := range normals {
		nrms = append(nrms, rvec(v[:]...)...)
	}
	g := append([]byte("VRTX"), verts...)
	g = append(g, append([]byte("NRMS"), nrms...)...)
	g = append(g, append([]byte("PTYP"), ru32(1, primitiveType)...)...)
	g = append(g, append([]byte("PCNT"), ru32(1, uint32(len(positions)))...)...)
	i := ru32(uint32(len(positions)))
	for n := range positions {
		i = binary.LittleEndian.AppendUint16(i, uint16(n))
	}
	g = append(g, append([]byte("PVTX"), i...)...)
	g = append(g, append([]byte("GNDX"), ru32(uint32(len(positions)))...)...)
	g = append(g, make([]byte, len(positions))...)
	g = append(g, append([]byte("MTGC"), ru32(0)...)...)
	g = append(g, append([]byte("MATS"), ru32(0)...)...)
	g = append(g, ru32(0, 0, 0)...)
	g = append(g, make([]byte, 28)...)
	g = append(g, ru32(0)...)
	g = append(g, append([]byte("UVAS"), ru32(1)...)...)
	g = append(g, append([]byte("UVBS"), ru32(uint32(len(positions)))...)...)
	g = append(g, make([]byte, len(positions)*8)...)
	g = append(ru32(uint32(len(g)+4)), g...)
	m := ru32(uint32(20+28*layerCount), 0, 0)
	m = append(m, []byte("LAYS")...)
	m = append(m, ru32(uint32(layerCount))...)
	for n := 0; n < layerCount; n++ {
		m = append(m, ru32(28, 0, 0, 0, 0xffffffff, 0, math.Float32bits(1))...)
	}
	tex := make([]byte, 268)
	binary.LittleEndian.PutUint32(tex, 11)
	b := []byte("MDLX")
	b = append(b, rchunk("VERS", ru32(800))...)
	b = append(b, rchunk("TEXS", tex)...)
	b = append(b, rchunk("MTLS", m)...)
	b = append(b, rchunk("GEOS", g)...)
	d, e := mdx.CompileTerrainSource(b, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 32 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func rselection(t *testing.T, l *GridLayout, s GroundSnapshot, profile Profile, ground []FourCC) (*Selection, []ModelProbe) {
	t.Helper()
	p, e := PlanSelection(SelectionInput{Layout: l, Snapshot: s, GroundIDs: ground, CliffIDs: []FourCC{{'C', 'L', 'F', 'F'}}, Profile: profile, Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	rows := []CliffTypeRow{{PaletteIndex: 0, ID: FourCC{'C', 'L', 'F', 'F'}, ModelStem: "Cliffs\\Cliffs", RampStem: "CliffTrans\\CliffTrans", GroundTile: CliffTileField{Kind: CliffTileID, ID: FourCC{'L', 'd', 'r', 't'}}, UpperTile: CliffTileField{Kind: CliffTileNothing, Raw: "_"}}}
	step, e := BeginSelection(p, rows)
	if e != nil {
		t.Fatal(e)
	}
	var probes []ModelProbe
	for step.Selection == nil {
		q := step.Probes[0]
		probes = append(probes, q)
		step, e = AdvanceSelection(step.Cursor, []ModelPresence{{q.ID, q.Path, strings.HasSuffix(q.Path, "0.mdl")}})
		if e != nil {
			t.Fatal(e)
		}
	}
	return step.Selection, probes
}
func rcliff(t *testing.T, w, h uint32, origin Vec2, profile Profile, positions, normals []Vec3, layers int) (*State, GroundSnapshot) {
	t.Helper()
	l, s := rsnapshot(t, w, h, origin)
	for y := uint32(0); y < h; y++ {
		for x := uint32(0); x < w; x++ {
			if x >= 3 {
				s.View.Points[y*w+x][6] = 3
			}
		}
	}
	return rprepare(t, l, s, profile, []FourCC{{'L', 'd', 'r', 't'}}, positions, normals, layers), s
}
func rprepare(t *testing.T, l *GridLayout, s GroundSnapshot, profile Profile, ground []FourCC, positions, normals []Vec3, layers int) *State {
	t.Helper()
	sel, _ := rselection(t, l, s, profile, ground)
	src := rsource(t, positions, normals, layers, 4)
	res := Resources{NormalLineTexture: TextureObjectKey{12}}
	for _, r := range sel.ModelRequests() {
		res.Models = append(res.Models, ModelResource{r.ID, src})
		if layers > 0 {
			res.Textures = append(res.Textures, TextureBinding{r.ID, 0, TextureObjectKey{1}})
		}
	}
	state, e := CompileCold(ColdInput{l, s, sel, res, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	return state
}
func rupdate(t *testing.T, s *State, snap GroundSnapshot, ids []PointID, delta int) UpdateInput {
	t.Helper()
	snap.View.Patch = map[uint32][7]byte{}
	in := UpdateInput{Before: snap, Next: snap.Stamp, Limits: rlimits()}
	in.Next.Revision++
	for _, id := range ids {
		before := snap.View.Points[id]
		after := before
		rheight(&after, uint16(int(binary.LittleEndian.Uint16(before[:2])&16383)+delta))
		in.Before.View.Patch[uint32(id)] = after
		in.Changes = append(in.Changes, PointChange{id, before, after})
	}
	return in
}
