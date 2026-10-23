package render

import (
	"crypto/sha256"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func r7Texture(flags uint32, color [4]byte) TextureAsset {
	t := TextureAsset{Key: AssetKey{207}, Sampling: SamplingNativeBlight, NativeSamplerFlags: flags}
	for n := uint32(8); n > 0; n /= 2 {
		pixels := make([]byte, n*n*4)
		for i := 0; i < len(pixels); i += 4 {
			copy(pixels[i:], color[:])
		}
		t.Levels = append(t.Levels, rendering.TextureMipRGBA{Width: n, Height: n, Pixels: pixels})
		if flags == 0x80ff0001 {
			break
		}
	}
	return t
}

func r7Attach(t *testing.T, s InitialScene, asset TextureAsset, outcome BlightTextureOutcome, extended bool) InitialScene {
	t.Helper()
	if s.Cliffs == nil {
		state, ground, _, err := prepareTerrainState(s)
		if err != nil {
			t.Fatal(err)
		}
		s.Cliffs = &CliffSource{Key: AssetKey{201}, State: state, Ground: ground, Profile: DefaultCliffProfile(), ColdCatalogBytes: 4096, RuntimeGround: append([]GroundTexture(nil), s.Ground...)}
		for i := range s.Ground {
			s.Cliffs.RuntimeGroundObjects = append(s.Cliffs.RuntimeGroundObjects, cliff.TextureObjectKey{byte(i + 1), 199})
		}
	} else {
		source := *s.Cliffs
		s.Cliffs = &source
	}
	for _, level := range asset.Levels {
		s.Cliffs.ColdCatalogBytes += uint64(len(level.Pixels))
	}
	s.Textures = append(append([]TextureAsset(nil), s.Textures...), asset)
	p := DefaultBlightProfile(s.GroundProfile)
	binding := BlightTextureBinding{Texture: asset.Key, SourceKey: LogicalSourceKey(sha256.Sum256([]byte("R7独立夹具真实合成纹理源"))), NativeSamplerFlags: asset.NativeSamplerFlags}
	resource, err := BlightResourceKey(binding, outcome, extended, p)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: resource, Extended: extended, UVQualityCache: s.GroundProfile.UVQualityCache})
	if err != nil {
		t.Fatal(err)
	}
	state, err := blight.CompileCold(blight.ColdInput{Definition: definition, Ground: cliff.GroundSnapshot{Stamp: s.Cliffs.State.Info().GroundStamp, View: terrainGroundView(s.Terrain, nil), Ground: s.Cliffs.Ground}, Surface: s.Cliffs.State, Limits: blightLimits(s.Terrain)})
	if err != nil {
		t.Fatal(err)
	}
	s.Blight = &BlightSource{Definition: definition, State: state, Texture: binding, Outcome: outcome, Extended: extended, Profile: p}
	s.Environment.ShowBlight = true
	return s
}

func r7Scene(t *testing.T, size int) InitialScene {
	t.Helper()
	s := testScene(size)
	s.Models = nil
	s.Objects = nil
	for y := 1; y < size-1; y++ {
		for x := 1; x < size-1; x++ {
			s.Terrain.Points[y*size+x][4] |= 0x20
		}
	}
	return r7Attach(t, s, r7Texture(14, [4]byte{255, 0, 0, 128}), BlightOrdinary, false)
}

func r7Material(r *Renderer, points []TerrainPointChange) ChangeSet {
	return ChangeSet{DocID: r.scene.docID, BaseRevision: r.scene.revision, Revision: r.scene.revision + 1, Terrain: points, TerrainChanges: TerrainChangeGroundMaterial}
}

func TestR7BlightColdPublicationOrderAndBounds(t *testing.T) {
	s := r7Scene(t, 9)
	r, _ := r6Open(t, s)
	p := r6Packet(t, r)
	defer p.Lease.Release()
	var want []rendering.SceneResourceRef
	for i, c := range r.scene.chunks {
		if !r.modelFrame.blight.visible[i] {
			continue
		}
		for _, g := range c.groups {
			want = append(want, g.geometry)
		}
		b := r.scene.blight.chunks[i]
		if b != nil && b.geometry.Valid() {
			want = append(want, b.geometry)
		}
	}
	if len(want) == 0 || len(p.Passes[0].Runs) < len(want) {
		t.Fatal("未形成真实地表/荒芜子批")
	}
	for i, ref := range want {
		if p.Passes[0].Runs[i].Geometry != ref {
			t.Fatal("不是逐chunk ordinary→同chunk blight", i)
		}
	}
	for i, c := range r.scene.blight.chunks {
		if c != nil && c.geometry.Valid() {
			union := r.scene.chunks[i].groundBounds(c)
			for a := 0; a < 3; a++ {
				if union.min[a] > c.box.min[a] || union.max[a] < c.box.max[a] {
					t.Fatal("独立范围未并入", i, a)
				}
			}
		}
	}
	// 独立B消费者负例：ordinary没有贡献/在视锥外，不能删掉实际A荒芜Ref。
	i := 5 % len(r.scene.chunks)
	c := r.scene.blight.chunks[i]
	if c == nil || !c.geometry.Valid() {
		t.Fatal("控例缺独立荒芜")
	}
	r.scene.chunks[i].groups = nil
	r.scene.chunks[i].box = bounds{min: [3]float32{1e6, 1e6, 1e6}, max: [3]float32{1e6 + 1, 1e6 + 1, 1e6 + 1}, valid: true}
	q := r6Packet(t, r)
	defer q.Lease.Release()
	found := false
	for _, run := range q.Passes[0].Runs {
		found = found || run.Geometry == c.geometry
	}
	if !found {
		t.Fatal("零ordinary或ordinary范围掩掉独立荒芜")
	}
	e := r.scene.environment
	e.Revision++
	e.ShowBlight = false
	if err := r.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	off := r6Packet(t, r)
	defer off.Lease.Release()
	if r.modelFrame.blight.stats.Draws != 0 || r.modelFrame.blight.hash == (AssetKey{}) {
		t.Fatal("关闭仍绘制或prepared空draw无身份")
	}
	for _, run := range off.Passes[0].Runs {
		if run.Pipeline == r.target.blightPipeline {
			t.Fatal("显示关闭仍提交荒芜")
		}
	}
	plain, _ := testRenderer(t, 5)
	defer plain.Close()
	if plain.scene.blight != nil {
		t.Fatal("旧夹具被伪准备")
	}
	frame := testFrame(t, plain)
	defer frame.Lease.Release()
	if plain.progress[frame.Identity.Token].receipt.BlightSampleHash != (AssetKey{}) {
		t.Fatal("未prepared域必须为零")
	}
}

func TestR7BlightInputIdentityAndJointBudget(t *testing.T) {
	for _, c := range []struct {
		surface cliff.Cost
		extra   blight.Cost
		ok      bool
	}{
		{cliff.Cost{OwnedBytes: cliff.InstanceBudgetBytes - 1}, blight.Cost{OwnedBytes: 1}, true},
		{cliff.Cost{OwnedBytes: cliff.InstanceBudgetBytes - 1}, blight.Cost{OwnedBytes: 2}, false},
		{cliff.Cost{}, blight.Cost{VertexCount: math.MaxUint64}, false},
		{cliff.Cost{OwnedBytes: 1}, blight.Cost{OwnedBytes: math.MaxUint64}, false},
	} {
		_, err := jointTerrainInstanceBytes(c.surface, c.extra)
		if (err == nil) != c.ok {
			t.Fatal("联合边界/checked乘加不符", c, err)
		}
	}
	s := r7Scene(t, 9)
	cost := s.Blight.State.Cost()
	r6 := s.Cliffs.State.Cost()
	want, _ := cliffInstanceBytes(r6)
	want += cost.OwnedBytes + cost.ExportBytes + 108*cost.VertexCount + 4*cost.IndexCount
	if got, err := jointTerrainInstanceBytes(r6, cost); err != nil || got != want {
		t.Fatal("共享Surface重复收费或漏上传声明", got, want, err)
	}
	for _, kind := range []string{"shape", "canonical", "profile", "flags", "definition", "catalog"} {
		t.Run(kind, func(t *testing.T) {
			bad := s
			source := *s.Blight
			bad.Blight = &source
			switch kind {
			case "shape":
				bad.Terrain.Points = bad.Terrain.Points[:len(bad.Terrain.Points)-1]
			case "canonical":
				bad.Terrain.Points = append([][7]byte(nil), bad.Terrain.Points...)
				bad.Terrain.Points[0][4] ^= 0x20
			case "profile":
				source.Profile.LODBiasBits = 0
			case "flags":
				source.Texture.NativeSamplerFlags = 1
			case "definition":
				source.Extended = true
			case "catalog":
				c := *s.Cliffs
				c.ColdCatalogBytes = cliff.CatalogBudgetBytes + 1
				bad.Cliffs = &c
			}
			f := &r7FailureResources{fakeResources: newFakeResources()}
			r := newRenderer(f, 871)
			r.camera = f.ref()
			if err := r.SetView(testView()); err != nil {
				t.Fatal(err)
			}
			if err := r.Open(bad); err == nil || r.scene != nil || f.textureCalls != 0 {
				t.Fatal("坏输入未在纹理/GPU候选前拒绝", err, f.textureCalls)
			}
			_ = r.Close()
		})
	}
	r, f := r6Open(t, s)
	before := r.scene.blight.source.State.Cost()
	if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, r.scene.blight.source.State.Cost()) || r.Status().BlightUpdate.ExportBytes != 0 || r.Status().BlightUpdate.GeometryCreated != 0 {
		t.Fatal("对象-only污染完整Cost或导出全图")
	}
	if len(f.geometry) == 0 {
		t.Fatal("没有真实登记控制")
	}
}
