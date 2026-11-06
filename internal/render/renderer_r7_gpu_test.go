//go:build windows

package render_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

const r7GPUWidth, r7GPUHeight = 128, 96
const r7GPUChannelTolerance = 2

type r7GPUOptions struct {
	alpha                                      byte
	extended, null, hidden, atlas, wrap, empty bool
	width, height                              uint32
	origin                                     [2]float32
	order                                      bool
}

func r7GPUDefaults() r7GPUOptions {
	return r7GPUOptions{alpha: 128, width: 9, height: 9, origin: [2]float32{-512, -512}}
}

// 事前合成逐mip正文；首级红、次级绿、再蓝、其余黄，绝不从读回取颜色。
func r7GPULevels(o r7GPUOptions) []rendering.TextureMipRGBA {
	w, h := uint32(256), uint32(256)
	if o.extended {
		w = 512
	}
	if o.null {
		w, h = 8, 8
	}
	var out []rendering.TextureMipRGBA
	for level := 0; ; level++ {
		pixels := make([]byte, w*h*4)
		for y := uint32(0); y < h; y++ {
			for x := uint32(0); x < w; x++ {
				color := [4]byte{255, 255, 0, o.alpha}
				switch level {
				case 0:
					color = [4]byte{255, 0, 0, o.alpha}
				case 1:
					color = [4]byte{0, 255, 0, o.alpha}
				case 2:
					color = [4]byte{0, 0, 255, o.alpha}
				}
				if o.null {
					color = [4]byte{255, 0, 0, 128}
				}
				if o.atlas && level == 0 {
					color = [4]byte{80, 160, 200, o.alpha}
					x0 := uint32(0)
					if o.extended {
						x0 = 256
					}
					if x >= x0 && x < x0+64 && y < 64 {
						colors := [4][4]byte{{255, 0, 0, o.alpha}, {0, 255, 0, o.alpha}, {0, 0, 255, o.alpha}, {255, 255, 255, o.alpha}}
						index := int((x-x0)/32) + 2*int(y/32)
						color = colors[index]
					}
				}
				if o.wrap && level == 2 {
					color = [4]byte{0, 255, 0, o.alpha}
					if x == 0 {
						color = [4]byte{255, 0, 0, o.alpha}
					}
					if x == w-1 {
						color = [4]byte{0, 0, 255, o.alpha}
					}
				}
				copy(pixels[(y*w+x)*4:], color[:])
			}
		}
		out = append(out, rendering.TextureMipRGBA{Width: w, Height: h, Pixels: pixels})
		if o.null || w == 1 && h == 1 {
			break
		}
		w, h = max(1, w/2), max(1, h/2)
	}
	return out
}

func r7GPUInput(t *testing.T, o r7GPUOptions) v3.InitialScene {
	t.Helper()
	s := gpuScene()
	s.DocID = "R7事前声明合成v11地表"
	s.ModelState.DocID = s.DocID
	s.Models = nil
	s.Objects = nil
	s.Environment.ShowBlight = true
	s.Terrain.Width, s.Terrain.Height, s.Terrain.Center = o.width, o.height, o.origin
	s.Terrain.Points = make([][7]byte, uint64(o.width)*uint64(o.height))
	for y := uint32(0); y < o.height; y++ {
		for x := uint32(0); x < o.width; x++ {
			at := y*o.width + x
			p := &s.Terrain.Points[at]
			binary.LittleEndian.PutUint16(p[:2], 8192)
			p[6] = 2
			p[4] = 0x20
			if o.hidden && (x+y)%2 != 0 {
				p[6] = 3
				binary.LittleEndian.PutUint16(p[:2], 7680)
			}
			if o.order {
				p[4] = 0
				if x <= 1 {
					p[4] = 0x20
				}
				if x >= 512 {
					p[4] = 1
				}
			}
			if o.empty {
				p[4] &^= 0x20
			}
		}
	}
	for i := range s.Textures {
		if s.Textures[i].Key == (v3.AssetKey{1}) {
			for at := 0; at < len(s.Textures[i].Levels[0].Pixels); at += 4 {
				copy(s.Textures[i].Levels[0].Pixels[at:], []byte{20, 40, 80, 255})
			}
		}
	}
	if o.order {
		s.Terrain.GroundTiles = append(s.Terrain.GroundTiles, 123)
		s.Ground = append(s.Ground, v3.GroundTexture{TileID: 123, Texture: v3.AssetKey{231}, Columns: 4})
		s.Textures = append(s.Textures, v3.TextureAsset{Key: v3.AssetKey{231}, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 0, 255, 255}}}})
	}
	var raw bytes.Buffer
	raw.WriteString("R7独立原7B合成身份")
	for _, n := range []uint32{o.width, o.height, math.Float32bits(o.origin[0]), math.Float32bits(o.origin[1])} {
		_ = binary.Write(&raw, binary.LittleEndian, n)
	}
	for _, p := range s.Terrain.Points {
		raw.Write(p[:])
	}
	layout, err := cliff.CompileLayout(cliff.GridInput{Width: o.width, Height: o.height, AuthorOrigin: cliff.Vec2(o.origin)})
	if err != nil {
		t.Fatal(err)
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: s.DocID, Revision: 1, SourceSHA: sha256.Sum256(raw.Bytes())}, View: terrainR7GPUView(s.Terrain)}
	ids := make([]cliff.FourCC, len(s.Terrain.GroundTiles))
	for i, id := range s.Terrain.GroundTiles {
		binary.LittleEndian.PutUint32(ids[i][:], id)
	}
	surface, err := cliff.CompileSurface(cliff.SurfaceInput{Layout: layout, Snapshot: snapshot, GroundIDs: ids, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	if err != nil {
		t.Fatal(err)
	}
	levels := r7GPULevels(o)
	var material bytes.Buffer
	material.WriteString("R7独立完整mip纹理")
	for _, level := range levels {
		_ = binary.Write(&material, binary.LittleEndian, level.Width)
		_ = binary.Write(&material, binary.LittleEndian, level.Height)
		material.Write(level.Pixels)
	}
	key := v3.AssetKey(sha256.Sum256(material.Bytes()))
	flags := uint32(14)
	outcome := v3.BlightOrdinary
	if o.null {
		flags = 0x80ff0001
		outcome = v3.BlightNativeNullFallback
	}
	asset := v3.TextureAsset{Key: key, Sampling: v3.SamplingNativeBlight, NativeSamplerFlags: flags, Levels: levels}
	s.Textures = append(s.Textures, asset)
	profile := v3.DefaultBlightProfile(s.GroundProfile)
	binding := v3.BlightTextureBinding{Texture: key, SourceKey: v3.LogicalSourceKey(sha256.Sum256(append([]byte("R7合成源/"), material.Bytes()...))), NativeSamplerFlags: flags}
	resource, err := v3.BlightResourceKey(binding, outcome, o.extended, profile)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: resource, Extended: o.extended, UVQualityCache: 0})
	if err != nil {
		t.Fatal(err)
	}
	limits := blight.Limits{MaxPoints: uint64(o.width) * uint64(o.height), MaxQuads: uint64(o.width-1) * uint64(o.height-1), MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	state, err := blight.CompileCold(blight.ColdInput{Definition: definition, Ground: snapshot, Surface: surface, Limits: limits})
	if err != nil {
		t.Fatal(err)
	}
	s.Blight = &v3.BlightSource{Definition: definition, State: state, Texture: binding, Outcome: outcome, Extended: o.extended, Profile: profile}
	s.Cliffs = &v3.CliffSource{Key: v3.AssetKey(sha256.Sum256(append(raw.Bytes(), material.Bytes()...))), State: surface, ColdCatalogBytes: 4096 + uint64(material.Len()), Profile: v3.DefaultCliffProfile(), RuntimeGround: append([]v3.GroundTexture(nil), s.Ground...)}
	for i := range s.Ground {
		s.Cliffs.RuntimeGroundObjects = append(s.Cliffs.RuntimeGroundObjects, cliff.TextureObjectKey{byte(i + 1), 230})
	}
	return s
}

// 仅装配GroundView，不实现mask/UV/H7/normal；完整期望仍由下方独立字面控例固定。
func terrainR7GPUView(t v3.TerrainSource) water.GroundView {
	return water.GroundView{Width: t.Width, Height: t.Height, Points: t.Points, Deformation: water.GroundDeformationInactive}
}

func r7GPUSetView(t *testing.T, s *r6GPUSide, extent float32, world [2]float32) {
	t.Helper()
	h := s.h
	v := gpuView(h.view.Width, h.view.Height)
	v.Revision = h.view.Revision + 1
	v.Projection[0] = 1 / extent
	v.Projection[5] = -float32(v.Width) / (extent * float32(v.Height))
	v.View[12] = world[0] + extent/float32(v.Width)
	v.View[13] = world[1] - extent/float32(v.Width)
	v.Clear = [4]float32{20.0 / 255, 40.0 / 255, 80.0 / 255, 1}
	if err := h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
}

func r7GPUCapture(t *testing.T, s *r6GPUSide, name string) v3.CaptureResult {
	t.Helper()
	c := s.capture(t, name)
	if c.Receipt.BlightSampleHash == (v3.AssetKey{}) {
		t.Fatal("真实R7完成回执缺冻结draw hash", name)
	}
	return c
}

// 此算式只用事前投影/纹理和原UV字面跨度62，不读取A输出或实际像素。
func r7GPUAssertLODReference(t *testing.T) {
	t.Helper()
	rho := 62.0 * 246.5 / 8192.0
	lambda := math.Log2(rho)
	bias := float64(math.Float32frombits(0xbf004189))
	if math.Abs(lambda-.9) > .002 || int(math.Floor(lambda+.5)) != 1 || int(math.Floor(lambda+bias+.5)) != 0 || int(math.Floor(lambda+2+bias+.5)) != 2 {
		t.Fatal("事前解析导数/nearest-mip跨级证书不成立", rho, lambda, bias)
	}
	// wrap控点worldX=.5，cell从0开始；level2宽64，u*64-.5=-.189453125。
	u := (1 + (.5/128)*62) / 256.0
	if math.Abs(u*64-.5-(-.189453125)) > 1e-12 {
		t.Fatal("事前wrap双线性权重证书不成立")
	}
	t.Logf("事前固定：rho=%.12f lambda=%.12f bias=%08x LOD=%.12f；bias0选1/固定bias选0，远4倍选2", rho, lambda, uint32(0xbf004189), lambda+bias)
}

func TestR7BlightActualVulkanCompositeAndLifetime(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需显式TERRAIN_V3_GPU_TEST=1执行R7实际Vulkan门")
	}
	r7GPUAssertLODReference(t)
	o := r7GPUDefaults()
	h := startGPUScene(t, r7GPUInput(t, o))
	r6GPUResize(t, h, r7GPUWidth, r7GPUHeight)
	s := &r6GPUSide{h: h, observer: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, flights: map[uint32]int{}, seen: map[rendering.SceneFrameIdentity]bool{}}
	t.Cleanup(func() {
		h.host.SetSceneFrameSource(nil)
		if err := h.renderer.Close(); err != nil {
			t.Error(err)
		}
	})
	h.view.Width, h.view.Height = r7GPUWidth, r7GPUHeight
	r7GPUSetView(t, s, 246.5, [2]float32{64, 64})
	s.presentationReady(t, "R7初次128×96无截图准备")
	bg := [4]byte{20, 40, 80, 255}
	red := [4]byte{138, 20, 40, 191}
	center := [3]float64{64, 64, 0}
	for _, tc := range []struct {
		name   string
		extent float32
		want   [4]byte
	}{{"近点级0", 64, red}, {"lambda约0.9固定bias跨级", 246.5, red}, {"远四倍级2", 986, [4]byte{10, 20, 168, 191}}} {
		t.Run(tc.name, func(t *testing.T) {
			r7GPUSetView(t, s, tc.extent, [2]float32{64, 64})
			c := r7GPUCapture(t, s, tc.name)
			r6GPUControl(t, c, h.view, tc.name, center, tc.want, r7GPUChannelTolerance)
		})
	}
	for _, extended := range []bool{false, true} {
		t.Run(fmt.Sprintf("二维非对称atlas-%t", extended), func(t *testing.T) {
			p := r7GPUDefaults()
			p.atlas, p.extended = true, extended
			s.install(t, r7GPUInput(t, p))
			r7GPUSetView(t, s, 128, [2]float32{64, 64})
			c := r7GPUCapture(t, s, "二维atlas")
			for _, tc := range []struct {
				world [3]float64
				color [4]byte
			}{{[3]float64{32, 32, 0}, [4]byte{10, 20, 168, 191}}, {[3]float64{96, 32, 0}, [4]byte{138, 148, 168, 191}}, {[3]float64{32, 96, 0}, red}, {[3]float64{96, 96, 0}, [4]byte{10, 148, 40, 191}}} {
				r6GPUControl(t, c, h.view, "字面四象限/原V方向", tc.world, tc.color, r7GPUChannelTolerance)
			}
		})
	}
	t.Run("wrap与双线性非clamp", func(t *testing.T) {
		p := r7GPUDefaults()
		p.wrap = true
		s.install(t, r7GPUInput(t, p))
		r7GPUSetView(t, s, 986, [2]float32{.5, 64})
		c := r7GPUCapture(t, s, "级2跨纹理边界wrap")
		r6GPUControl(t, c, h.view, "首末列权重0.810546875/0.189453125", [3]float64{.5, 64, 0}, [4]byte{114, 20, 64, 191}, r7GPUChannelTolerance)
	})
	for _, tc := range []struct {
		name         string
		alpha        byte
		behind, null bool
		want         [4]byte
	}{{"GEQUAL3拒绝", 3, false, false, bg}, {"GEQUAL4等号", 4, false, false, [4]byte{24, 39, 79, 251}}, {"alpha3不写Z", 3, true, false, [4]byte{0, 255, 0, 255}}, {"alpha4写Z", 4, true, false, [4]byte{24, 39, 79, 251}}, {"原NULL红alpha128单级clamp", 128, false, true, red}} {
		t.Run(tc.name, func(t *testing.T) {
			p := r7GPUDefaults()
			p.alpha, p.null = tc.alpha, tc.null
			p.hidden = tc.behind
			in := r7GPUInput(t, p)
			if tc.behind {
				r6GPUOccluder(&in, -16)
			}
			s.install(t, in)
			r7GPUSetView(t, s, 128, [2]float32{64, 64})
			c := r7GPUCapture(t, s, tc.name)
			r6GPUControl(t, c, h.view, tc.name, center, tc.want, r7GPUChannelTolerance)
		})
	}
	t.Run("真实反面BackCull", func(t *testing.T) {
		s.install(t, r7GPUInput(t, r7GPUDefaults()))
		r7GPUSetView(t, s, 128, [2]float32{64, 64})
		v := h.view
		v.Revision++
		v.View[0] = 1
		v.View[12] = 128.0/float32(v.Width) - 64
		if err := h.renderer.SetView(v); err != nil {
			t.Fatal(err)
		}
		h.view = v
		c := r7GPUCapture(t, s, "固定反面不关闭cull")
		r6GPUControl(t, c, h.view, "反面保清屏背景", center, bg, r7GPUChannelTolerance)
	})
	t.Run("实际零ordinary仍有独立荒芜", func(t *testing.T) {
		p := r7GPUDefaults()
		p.hidden = true
		in := r7GPUInput(t, p)
		if cell, err := in.Cliffs.State.GroundCell(36); err != nil || cell.Visible {
			t.Fatal("控例必须真实NoSurface", cell, err)
		}
		s.install(t, in)
		r7GPUSetView(t, s, 128, [2]float32{64, 64})
		c := r7GPUCapture(t, s, "普通全hidden独立bounds")
		r6GPUControl(t, c, h.view, "A全点几何仍绘荒芜", center, red, r7GPUChannelTolerance)
	})
	t.Run("prepared零quad仍有规范hash", func(t *testing.T) {
		p := r7GPUDefaults()
		p.empty = true
		in := r7GPUInput(t, p)
		if in.Blight.State.Cost().QuadCount != 0 {
			t.Fatal("零quad控例不是空批")
		}
		s.install(t, in)
		r7GPUSetView(t, s, 128, [2]float32{64, 64})
		c := r7GPUCapture(t, s, "实际prepared空荒芜")
		r6GPUControl(t, c, h.view, "空荒芜保普通层", center, bg, r7GPUChannelTolerance)
	})
	t.Run("逐chunk顺序像素反例", func(t *testing.T) {
		p := r7GPUDefaults()
		p.width, p.height, p.origin, p.order = 514, 2, [2]float32{-32768, -32768}, true
		s.install(t, r7GPUInput(t, p))
		r7GPUSetView(t, s, 128, [2]float32{-32704, -32704})
		c := r7GPUCapture(t, s, "9位X折返两chunk真实重叠")
		r6GPUControl(t, c, h.view, "后chunk ordinary蓝覆盖早chunk荒芜", [3]float64{-32704, -32704, 0}, [4]byte{0, 0, 255, 255}, r7GPUChannelTolerance)
	})
	t.Run("Show两态同作者env双门", func(t *testing.T) {
		s.install(t, r7GPUInput(t, r7GPUDefaults()))
		r7GPUSetView(t, s, 128, [2]float32{64, 64})
		on := r7GPUCapture(t, s, "显示开")
		old := h.renderer.Status()
		env := h.initial.Environment
		env.Revision = old.EnvironmentRevision + 1
		env.ShowBlight = false
		if err := h.renderer.SetEnvironment(env); err != nil {
			t.Fatal(err)
		}
		off := r7GPUCapture(t, s, "显示关")
		r6GPUControl(t, off, h.view, "关闭保普通层", center, bg, r7GPUChannelTolerance)
		if off.Receipt.Identity.Revision != on.Receipt.Identity.Revision || off.Receipt.Identity.EnvironmentRevision == on.Receipt.Identity.EnvironmentRevision || off.Receipt.BlightSampleHash == on.Receipt.BlightSampleHash || h.renderer.Status().Stats.GeometryCreated != old.Stats.GeometryCreated {
			t.Fatal("view切换改作者/重几何/冒旧hash")
		}
		env.Revision++
		env.ShowBlight = true
		if err := h.renderer.SetEnvironment(env); err != nil {
			t.Fatal(err)
		}
		again := r7GPUCapture(t, s, "再次显示开")
		r6GPUControl(t, again, h.view, "开关往返真实像素", center, red, r7GPUChannelTolerance)
	})
	for _, fog := range []bool{false, true} {
		t.Run(map[bool]string{false: "原terrain DNC半强度", true: "原terrain固定线性fog"}[fog], func(t *testing.T) {
			s.install(t, r7GPUInput(t, r7GPUDefaults()))
			r7GPUSetView(t, s, 128, [2]float32{64, 64})
			e := h.initial.Environment
			e.Revision = h.renderer.Status().EnvironmentRevision + 1
			want := [4]byte{69, 10, 20, 191}
			if fog {
				e.Fog = v3.EnvironmentFog{Mode: v3.FogLinear, Color: [3]float32{100.0 / 255, 150.0 / 255, 200.0 / 255}, Start: 0, End: 2000}
				want = [4]byte{119, 85, 120, 191}
			} else {
				e.Terrain = v3.LightingState{Ambient: [3]float32{.5, .5, .5}}
			}
			if err := h.renderer.SetEnvironment(e); err != nil {
				t.Fatal(err)
			}
			c := r7GPUCapture(t, s, "复用terrain vertex固定环境")
			r6GPUControl(t, c, h.view, "固定DNC/fog独立算术", center, want, r7GPUChannelTolerance)
		})
	}
	r7GPUHotAndOldPackets(t, s)
	// 固定新客户区与新target的无截图probe另列，不能充三flight图像覆盖。
	r6GPUResize(t, h, 192, 128)
	h.view.Width, h.view.Height = 192, 128
	r7GPUSetView(t, s, 192, [2]float32{64, 64})
	s.presentationReady(t, "R7 resize192×128无截图准备")
	_ = r7GPUCapture(t, s, "resize同身份真实截图")
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	s.record(t)
	for slot := uint32(0); slot < uint32(len(h.device.LogicalDevice.SwapChain.Images)); slot++ {
		if s.flights[slot] == 0 {
			t.Fatal("R7缺实际flight完成", slot, s.flights)
		}
	}
	noScene, err := v3.New(h.device, 99007)
	if err != nil {
		t.Fatal(err)
	}
	if err = noScene.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	if packets, err := noScene.CaptureSceneFrame(engine.RenderFrame{Width: int32(h.view.Width), Height: int32(h.view.Height)}); err != nil || len(packets) != 0 {
		t.Fatal("真实设备无scene不得造packet", err)
	}
	if err = noScene.Close(); err != nil {
		t.Fatal(err)
	}
	t.Logf("R7实际完成epoch=%d flights=%v；准备probe不计图像，原式期望不冒D3D8整帧oracle", s.epoch, s.flights)
}

type r7GPUFailTime struct {
	base gpuClassicTimes
	fail bool
}

func (s r7GPUFailTime) ResolveClassicTime(id v3.ObjectID, key v3.AssetKey) (mdx.ClassicTime, error) {
	if s.fail {
		return mdx.ClassicTime{}, fmt.Errorf("R7固定模型后段失败")
	}
	return s.base.ResolveClassicTime(id, key)
}

func r7GPUHotAndOldPackets(t *testing.T, s *r6GPUSide) {
	t.Helper()
	h := s.h
	p := r7GPUDefaults()
	p.atlas = true
	in := r7GPUInput(t, p)
	r6GPUOccluder(&in, 16)
	s.install(t, in)
	r7GPUSetView(t, s, 128, [2]float32{32, 32})
	cold := r7GPUCapture(t, s, "合法热派生前独立模型遮挡")
	r6GPUControl(t, cold, h.view, "低于16", [3]float64{32, 32, 16}, [4]byte{0, 255, 0, 255}, r7GPUChannelTolerance)
	shadow, err := v3.NewFixedShadowState(in)
	if err != nil {
		t.Fatal(err)
	}
	model, err := v3.NewModelRecoveryState(in)
	if err != nil {
		t.Fatal(err)
	}
	cp, err := v3.NewCliffRecoveryState(in)
	if err != nil {
		t.Fatal(err)
	}
	var points []v3.TerrainPointChange
	for _, at := range []uint32{4*9 + 4, 4*9 + 5, 5*9 + 4, 5*9 + 5} {
		before := h.initial.Terrain.Points[at]
		after := before
		binary.LittleEndian.PutUint16(after[:2], 8320)
		if at == 4*9+4 {
			after[5] = 1
		}
		points = append(points, v3.TerrainPointChange{Index: at, Before: before, After: after})
	}
	st := h.renderer.Status()
	delta := v3.ChangeSet{DocID: st.DocID, BaseRevision: st.AppliedRevision, Revision: st.AppliedRevision + 1, Terrain: points, TerrainChanges: v3.TerrainChangeHeightLow14 | v3.TerrainChangeGroundMaterial}
	if err = h.renderer.Apply(delta); err != nil {
		t.Fatal(err)
	}
	hot := r7GPUCapture(t, s, "高度材质同笔32高于16")
	r6GPUControl(t, hot, h.view, "热Point/variation原图格", [3]float64{32, 32, 32}, [4]byte{50, 100, 140, 191}, r7GPUChannelTolerance)
	undo := delta
	undo.BaseRevision, undo.Revision = 2, 3
	undo.Terrain = append([]v3.TerrainPointChange(nil), points...)
	for i := range undo.Terrain {
		undo.Terrain[i].Before, undo.Terrain[i].After = undo.Terrain[i].After, undo.Terrain[i].Before
	}
	if err = h.renderer.Apply(undo); err != nil {
		t.Fatal(err)
	}
	back := r7GPUCapture(t, s, "Undo独立遮挡")
	r6GPUControl(t, back, h.view, "Undo低于16", [3]float64{32, 32, 16}, [4]byte{0, 255, 0, 255}, r7GPUChannelTolerance)
	redo := delta
	redo.BaseRevision, redo.Revision = 3, 4
	if err = h.renderer.Apply(redo); err != nil {
		t.Fatal(err)
	}
	again := r7GPUCapture(t, s, "Redo同笔热32")
	r6GPUControl(t, again, h.view, "Redo高于16", [3]float64{32, 32, 32}, [4]byte{50, 100, 140, 191}, r7GPUChannelTolerance)
	// 后段Prepare失败只保原真实完成画面；不把CPU故障注入称Vulkan驱动分配失败。
	beforeFailure := h.renderer.Status()
	h.sample = max(h.sample, beforeFailure.ReadySampleSerial) + 1
	err = h.renderer.PrepareModelFrame(v3.ModelFrameInput{DocID: st.DocID, SimulationRevision: beforeFailure.DesiredSimulationRevision, SampleSerial: h.sample, Times: r7GPUFailTime{base: gpuClassicTimes{h.initial.Models, 0}, fail: true}})
	if err == nil || h.renderer.Status().ReadySampleSerial != beforeFailure.ReadySampleSerial || h.renderer.Status().Models != beforeFailure.Models || h.renderer.Status().LastPresented.BlightSampleHash != again.Receipt.BlightSampleHash {
		t.Fatal("模型后段失败污染联合ready/真实旧hash", err)
	}
	retry := r7GPUCapture(t, s, "后段失败完整重试")
	if retry.Receipt.BlightSampleHash != again.Receipt.BlightSampleHash || !bytes.Equal(retry.RGBA, again.RGBA) {
		t.Fatal("完整重试未回同draw正文")
	}
	// 保留真实Retain但未提交旧包；新版先完成后再提交旧包，检验旧Ref与完成hash。
	st = h.renderer.Status()
	id := "R7已Retain迟交旧包"
	if err = h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: st.DocID, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	s.prepare(t)
	packets, err := s.observer.CaptureSceneFrame(engine.RenderFrame{Width: int32(h.view.Width), Height: int32(h.view.Height)})
	if err != nil || len(packets) != 1 {
		t.Fatal("旧包真实冻结失败", err)
	}
	old := packets[0]
	defer old.Lease.Release()
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	oldUniform := append([]byte(nil), old.Uploads[0].Source...)
	post := redo
	post.BaseRevision, post.Revision = 4, 5
	post.Terrain = append([]v3.TerrainPointChange(nil), redo.Terrain...)
	for i := range post.Terrain {
		post.Terrain[i].Before = post.Terrain[i].After
		binary.LittleEndian.PutUint16(post.Terrain[i].After[:2], 8384)
	}
	post.TerrainChanges = v3.TerrainChangeHeightLow14
	if err = h.renderer.Apply(post); err != nil {
		t.Fatal(err)
	}
	newer := r7GPUCapture(t, s, "旧包后新版48先完成")
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	latest := *h.renderer.Status().LastPresented
	if !bytes.Equal(oldPush, old.Passes[0].Push) || !bytes.Equal(oldUniform, old.Uploads[0].Source) {
		t.Fatal("新Apply污染旧页")
	}
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: old})
	h.host.Render()
	if err = h.host.SceneFrameError(); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	late, ok := h.renderer.CaptureResult(id)
	if !ok || late.State != v3.CaptureCompleted || late.Receipt == nil || late.Receipt.BlightSampleHash != again.Receipt.BlightSampleHash || late.Receipt.Identity.Token != old.Identity.Token || late.Receipt.Submission <= newer.Receipt.Submission || !bytes.Equal(late.RGBA, again.RGBA) {
		t.Fatal("旧包Ref/几何/像素/完成hash未保", late.Receipt)
	}
	s.observer.verify(t, late)
	if got := h.renderer.Status().LastPresented; got == nil || *got != latest {
		t.Fatal("旧完成倒退新票据")
	}
	h.renderer.ReleaseCapture(id)
	fresh := in
	fresh.Revision = 5
	fresh.FixedShadowState = &shadow
	fresh.ModelRecovery = model
	fresh.CliffRecovery = cp
	fresh.PendingShadowChanges = []v3.ChangeSet{delta, undo, redo, post}
	fresh.PendingCliffChanges = fresh.PendingShadowChanges
	// R11坡道批前Open直接借输入7B切片，Apply写穿后h.initial随之到达rev5，本测试曾借此得到恢复终点。
	// R11起Open复制作者7B、不再写穿输入，终点改按同一tail的After在初始7B上独立重放。
	fresh.Terrain.Points = append([][7]byte(nil), h.initial.Terrain.Points...)
	for _, d := range fresh.PendingCliffChanges {
		for _, c := range d.Terrain {
			fresh.Terrain.Points[c.Index] = c.After
		}
	}
	s.install(t, fresh)
	restored := r7GPUCapture(t, s, "同三CP完整tail热恢复")
	if restored.Receipt.BlightSampleHash != newer.Receipt.BlightSampleHash || restored.Receipt.TerrainDerivedHash != newer.Receipt.TerrainDerivedHash || !bytes.Equal(restored.RGBA, newer.RGBA) {
		t.Fatal("恢复重cold seam或丢完整tail")
	}
}
