package render_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 仅构造独立作者输入；期望来自下方显式固定功能blend公式和原UV格号，不调用render内部helper。
func gpuR1Scene() v3.InitialScene {
	s := gpuScene()
	s.Terrain.GroundTiles = []uint32{0x4c647274, 0x59677273}
	s.Ground = []v3.GroundTexture{{TileID: 0x4c647274, Texture: v3.AssetKey{1}, Columns: 4}, {TileID: 0x59677273, Texture: v3.AssetKey{6}, Columns: 4}}
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			p := &s.Terrain.Points[y*9+x]
			p[4] = byte((x + y) & 1)
			if x >= 6 {
				p[5] = 1
			}
		}
	}
	base, overlay := make([]byte, 256*256*4), make([]byte, 256*256*4)
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			at := (y*256 + x) * 4
			cell := y/64*4 + x/64
			c := [4]byte{17, 203, 71, 255}
			if cell == 0 {
				c = [4]byte{128, 128, 128, 255}
			}
			if cell == 15 {
				c = [4]byte{0, 0, 0, 255}
			}
			copy(base[at:at+4], c[:])
			a := [4]byte{255, 0, 255, 255}
			if cell == 9 {
				a = [4]byte{255, 255, 255, 4}
			}
			if cell == 6 {
				a = [4]byte{255, 255, 255, 3}
			}
			copy(overlay[at:at+4], a[:])
		}
	}
	s.Textures[0].Levels = []rendering.TextureMipRGBA{{Width: 256, Height: 256, Pixels: base}}
	s.Textures = append(s.Textures, v3.TextureAsset{Key: v3.AssetKey{6}, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 256, Height: 256, Pixels: overlay}}})
	s.Shade = v3.ShadeSource{SavedPresent: true, SavedSHD: make([]byte, 1024), ShadowEnabled: true}
	for i := range s.Shade.SavedSHD {
		s.Shade.SavedSHD[i] = 255
	}
	for i := 0; i < 256; i++ {
		s.Shade.LUT[0][i] = [4]byte{0, 0, 0, 128}
		for row := 2; row < 4; row++ {
			s.Shade.LUT[row][i] = [4]byte{255, 255, 255, 255}
		}
	}
	for i := range s.Models {
		s.Models[i] = gpuClassicAsset(s.Models[i].Key, v3.AssetKey{2}, i == 1, i == 2, false, 0, 1)
	}
	return s
}

// A-1独立字面源：非零tag首组与tag0对照不共享chunk；绿见证在地面之后画且更远。
func gpuA1Scene(t *testing.T) v3.InitialScene {
	t.Helper()
	s := v3.InitialScene{
		DocID: "A1地表tag独立文档", Revision: 1,
		Terrain:       v3.TerrainSource{Width: 9, Height: 9, Center: [2]float32{-512, -512}, GroundTiles: []uint32{0x4c647274, 0x59677273}},
		GroundProfile: v3.DefaultGroundProfile(),
		Environment: v3.EnvironmentState{Revision: 1, TimeOfDayHours: 12, LightingEnabled: true,
			Terrain: v3.LightingState{Ambient: [3]float32{1, 1, 1}}, Unit: v3.LightingState{Ambient: [3]float32{1, 1, 1}}},
	}
	s.ModelState = v3.ModelState{DocID: s.DocID, SimulationRevision: 1}
	s.Terrain.Points = make([][7]byte, 81)
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			p := &s.Terrain.Points[y*9+x]
			binary.LittleEndian.PutUint16(p[:2], 8192)
			p[4], p[6] = 1, 2
			if x >= 5 && y >= 5 {
				p[4] = 0
			}
			if y == 0 && x < 4 {
				p[5] = byte(x)
			}
		}
	}
	for row := 2; row < 4; row++ {
		for i := 0; i < 256; i++ {
			s.Shade.LUT[row][i] = [4]byte{255, 255, 255, 255}
		}
	}
	zero, nonzero := make([]byte, 256*256*4), make([]byte, 512*256*4)
	for i := 0; i < len(zero); i += 4 {
		copy(zero[i:], []byte{192, 96, 48, 3})
	}
	alphas := [4]byte{3, 4, 128, 255}
	for y := 0; y < 256; y++ {
		for x := 0; x < 512; x++ {
			a := byte(3)
			if y < 64 && x >= 256 {
				a = alphas[x/64-4]
			}
			copy(nonzero[(y*512+x)*4:], []byte{192, 96, 48, a})
		}
	}
	s.Ground = []v3.GroundTexture{{TileID: 0x4c647274, Texture: v3.AssetKey{1}, Columns: 4}, {TileID: 0x59677273, Texture: v3.AssetKey{6}, Columns: 8}}
	s.Textures = []v3.TextureAsset{
		{Key: v3.AssetKey{1}, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 256, Height: 256, Pixels: zero}}},
		{Key: v3.AssetKey{6}, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 512, Height: 256, Pixels: nonzero}}},
		{Key: v3.AssetKey{2}, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 255, 0, 255}}}},
	}
	const witness = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, NonLooping, } }
Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
PivotPoints 1 { {0,0,0}, }
Textures 1 { Bitmap { Image "a1-green.blp", } }
Materials 1 { Material { Layer { FilterMode None, TwoSided, static TextureID 0, static Alpha 1, } } }
Geoset {
 Vertices 4 { {-512,-512,-128}, {512,-512,-128}, {-512,512,-128}, {512,512,-128}, }
 Normals 4 { {0,0,1}, {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 4 { {0,0}, {1,0}, {0,1}, {1,1}, }
 VertexGroup {0,0,0,0,}
 Faces 1 6 { Triangles { {0,1,2,2,1,3}, } }
 Groups 1 1 { Matrices {0}, }
 MaterialID 0,
 MinimumExtent {-512,-512,-128}, MaximumExtent {512,512,-128},
}`
	definition, err := mdx.CompileClassic([]byte(witness), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	s.Models = []v3.ModelAsset{{Key: v3.AssetKey{3}, SourceKey: v3.LogicalSourceKey{3}, Definition: definition,
		Textures: []v3.ModelTextureBinding{{TextureID: 0, Texture: v3.AssetKey{2}, NativeSamplerFlags: 2, SourceKey: v3.LogicalSourceKey{2}}}}}
	s.Objects = []v3.Object{{ID: v3.ObjectID{Slot: 1, Generation: 1}, Asset: v3.AssetKey{3}, ModelSourceKey: v3.LogicalSourceKey{3}, World: gpuIdentity(), Appearance: gpuAppearance()}}
	return s
}

type gpuA1Control struct {
	ID           string
	XY           [2]int
	Tag, Alpha   byte
	ExpectedRGBA [4]byte
}

func gpuA1VersionPath(t *testing.T, path string) string {
	t.Helper()
	if !filepath.IsAbs(path) {
		t.Fatal("A1冻结输入/输出必须为绝对路径")
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", "..", "bin", "0.17.1"))
	path = filepath.Clean(path)
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || filepath.IsAbs(relative) {
		t.Fatal("A1输入/输出越出本项目新版本bin", path, err)
	}
	return path
}

func TestR17GroundTagActualVulkanAlphaDepth(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需由A1精确入口显式执行真实Vulkan门")
	}
	contractPath := gpuA1VersionPath(t, os.Getenv("TERRAIN_V3_R17_A1_EXPECTED_CONTRACT_PATH"))
	contractBytes, err := strconv.ParseInt(os.Getenv("TERRAIN_V3_R17_A1_EXPECTED_CONTRACT_BYTES"), 10, 64)
	if err != nil || contractBytes <= 0 || contractBytes > 1<<20 {
		t.Fatal("A1独立contract缺冻结长度", err)
	}
	contractTicks, err := strconv.ParseInt(os.Getenv("TERRAIN_V3_R17_A1_EXPECTED_CONTRACT_MTIME_UTC_TICKS"), 10, 64)
	if err != nil || contractTicks <= 0 {
		t.Fatal("A1独立contract缺冻结UTC ticks", err)
	}
	checkContract := func() {
		info, e := os.Lstat(contractPath)
		if e != nil || !info.Mode().IsRegular() || info.Size() != contractBytes || info.ModTime().UTC().UnixNano()/100+621355968000000000 != contractTicks {
			t.Fatal("A1独立contract路径/大小/mtime不匹配", e)
		}
	}
	checkContract()
	body, err := os.ReadFile(contractPath)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(body)) != contractBytes {
		t.Fatal("A1独立contract读取长度漂移")
	}
	var independent struct {
		Schema        int
		Version, Kind string
		GPU           struct {
			Width, Height uint32
			Controls      []gpuA1Control
		}
	}
	if err := json.Unmarshal(body, &independent); err != nil || independent.Schema != 1 || independent.Version != "0.17.1" || independent.Kind != "r17-a1-ground-tag" || independent.GPU.Width != 120 || independent.GPU.Height != 64 || len(independent.GPU.Controls) != 5 {
		t.Fatal("A1独立contract格式或GPU分域不符", err)
	}
	ids := [5]string{"NZ-A3", "NZ-A4", "NZ-A128", "NZ-A255", "Z-A3"}
	tags, alphas := [5]byte{1, 1, 1, 1, 0}, [5]byte{3, 4, 128, 255, 3}
	points := [5][2]int{{117, 2}, {102, 2}, {87, 2}, {72, 2}, {27, 50}}
	seen := make(map[[2]int]bool)
	for i, c := range independent.GPU.Controls {
		if c.ID != ids[i] || c.Tag != tags[i] || c.Alpha != alphas[i] || c.XY != points[i] || seen[c.XY] {
			t.Fatal("A1事前五种tag/alpha控制不完整", c)
		}
		seen[c.XY] = true
	}
	output := gpuA1VersionPath(t, os.Getenv("TERRAIN_V3_R17_A1_GPU_OUTPUT_DIRECTORY"))
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("A1输出目录必须由根CreateNew冻结", err)
	}
	h := startGPUScene(t, gpuA1Scene(t))
	if h.view.Width != 120 || h.view.Height != 64 {
		t.Fatal("实际drawable不是事前120x64", h.view.Width, h.view.Height)
	}
	h.view.Revision++
	h.view.Clear = [4]float32{0, 0, 0, 1}
	if err := h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	capture := h.capture(t, "A1唯一实际颜色与深度读回")
	if capture.Width != 120 || capture.Height != 64 || len(capture.RGBA) != 120*64*4 {
		t.Fatal("A1实际读回尺寸不符", capture.Width, capture.Height, len(capture.RGBA))
	}
	type observedControl struct {
		gpuA1Control
		ActualRGBA [4]byte
		Passed     bool
	}
	observed := make([]observedControl, len(independent.GPU.Controls))
	for i, c := range independent.GPU.Controls {
		at := (c.XY[1]*int(capture.Width) + c.XY[0]) * 4
		got := [4]byte(capture.RGBA[at : at+4])
		pass := true
		for channel, want := range c.ExpectedRGBA {
			difference := int(got[channel]) - int(want)
			if difference < -1 || difference > 1 {
				pass = false
				t.Errorf("A1独立RGBA/深度不符：%s at=%v got=%v want=%v channel=%d", c.ID, c.XY, got, c.ExpectedRGBA, channel)
			}
		}
		observed[i] = observedControl{gpuA1Control: c, ActualRGBA: got, Passed: pass}
	}
	checkContract()
	writeNew := func(name string, write func(*os.File) error) {
		file, e := os.OpenFile(filepath.Join(output, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			t.Fatal("A1禁止覆盖旧产物", e)
		}
		if e = write(file); e == nil {
			e = file.Sync()
		}
		closeError := file.Close()
		if e != nil || closeError != nil {
			t.Fatal("A1产物写入失败", e, closeError)
		}
	}
	writeNew("a1.png", func(file *os.File) error {
		// NRGBA保留原未预乘的RGB和低alpha，不按PNG可见性重写数值。
		picture := image.NewNRGBA(image.Rect(0, 0, int(capture.Width), int(capture.Height)))
		copy(picture.Pix, capture.RGBA)
		return png.Encode(file, picture)
	})
	writeNew("a1-receipt.json", func(file *os.File) error {
		return json.NewEncoder(file).Encode(struct {
			Version                    string
			SceneCount, CopyCount      int
			Width, Height              uint32
			ExpectedContractPath       string
			ExpectedContractBytes      int64
			ExpectedContractMTimeTicks int64
			Receipt                    *v3.Receipt
			Controls                   []observedControl
			Passed                     bool
			NativeGameOracleEquivalent bool
		}{"0.17.1", 1, 1, capture.Width, capture.Height, contractPath, contractBytes, contractTicks, capture.Receipt, observed, !t.Failed(), false})
	})
	if !t.Failed() {
		t.Log("actualGPUExecuted=true；A1单scene单copy，五类独立RGBA及远绿深度见证通过")
	}
}

func gpuTilePixel(c v3.CaptureResult, x, y int) [4]byte {
	// 使用独立解析的控例PV：clipX=-worldX/512，clipY=worldWar3Y/512。
	wx, wy := -512+float64(x)*128+64, -512+float64(y)*128+64
	px, py := int(float64(c.Width)*(.5-wx/1024)), int(float64(c.Height)*(.5+wy/1024))
	at := (py*int(c.Width) + px) * 4
	return [4]byte(c.RGBA[at : at+4])
}

func gpuAssertR1GroundNumbers(t *testing.T, c v3.CaptureResult, halfDNC bool) {
	t.Helper()
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			// 中央固定模型覆盖这些tile，不能拿模型像素检验地表颜色。
			if x >= 3 && x <= 4 && y >= 3 && y <= 4 {
				continue
			}
			base := 128.0
			if x >= 6 {
				base = 0
			}
			if halfDNC {
				base *= 128.0 / 255.0
			}
			accepted := (x+y)&1 == 0
			if accepted {
				overlay := 255.0
				if halfDNC {
					overlay = 128
				}
				base = overlay*(4.0/255.0) + base*(251.0/255.0)
			}
			want := base * (127.0 / 255.0)
			got := gpuTilePixel(c, x, y)
			for channel := 0; channel < 3; channel++ {
				// 两次UNORM blend各允许最后一位量化；中灰若被额外sRGB编码将远超此范围。
				difference := float64(got[channel]) - want
				if difference < -1.01 || difference > 1.01 {
					t.Fatalf("原数值颜色/DNC/UV/独立shade不符：tile=%d,%d halfDNC=%t got=%v wantRGB=%.6f", x, y, halfDNC, got, want)
				}
			}
			// 黑base排除中灰量化误差，明确区分GEQUAL4保留与alpha3丢弃。
			if x >= 6 && !halfDNC {
				wantByte := byte(0)
				if accepted {
					wantByte = 2
				}
				if got[0] != wantByte || got[1] != wantByte || got[2] != wantByte {
					t.Fatalf("alpha=4边界或shade顺序不符：tile=%d,%d got=%v want=%d", x, y, got, wantByte)
				}
			}
		}
	}
}

func gpuTintedPixels(p []byte) int {
	n := 0
	for i := 0; i < len(p); i += 4 {
		if p[i] > 20 && int(p[i]) > int(p[i+1])*2 && int(p[i]) > int(p[i+2])*2 {
			n++
		}
	}
	return n
}

// 单点抬高后tile(4,4)的两对角边顶点为45度法线，另两点仍朝上。
// 独立按原核几何和实际像素中心求插值，不调用生产normal或读取其GPU上传作期望。
func gpuAssertR1HeightNormal(t *testing.T, c v3.CaptureResult) {
	t.Helper()
	px, py := int(float64(c.Width)*(.5-64.0/1024)), int(float64(c.Height)*(.5+64.0/1024))
	u := (.5 - (float64(px)+.5)/float64(c.Width)) * 8
	v := ((float64(py)+.5)/float64(c.Height) - .5) * 8
	n45 := float64(float32(1 / math.Sqrt(2)))
	up := 1 - (u+v)*(1-n45)
	if u+v > 1 {
		up = n45*(2-u-v) + u + v - 1
	}
	light := .125 + .75*up
	// 原alpha4层覆盖中灰，再经独立黑alpha128的shade；两次目标量化限一位。
	want := light * (4 + 128.0*251/255) * (127.0 / 255)
	got := gpuTilePixel(c, 4, 4)
	for channel := 0; channel < 3; channel++ {
		difference := float64(got[channel]) - want
		if difference < -1.1 || difference > 1.1 {
			t.Fatalf("实际normal→顶点DNC→地表/SHD链不符：got=%v want=%.6f up=%.9f", got, want, up)
		}
	}
}

func TestRendererActualVulkanR1GroundMaterialShadeAndEdits(t *testing.T) {
	h := startGPUScene(t, gpuR1Scene())
	initial := h.capture(t, "R1原层原数值")
	gpuAssertR1GroundNumbers(t, initial, false)
	if gpuTintedPixels(initial.RGBA) < 8 {
		t.Fatal("shade后未消费真实固定Stand主网格")
	}
	stats := h.renderer.Status().Stats
	e := h.initial.Environment
	e.Revision = 2
	e.Terrain.Ambient = [3]float32{128.0 / 255, 128.0 / 255, 128.0 / 255}
	e.Unit.Ambient = [3]float32{.25, .25, .25}
	if err := h.renderer.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	lit := h.capture(t, "R1独立TerrainUnitDNC")
	gpuAssertR1GroundNumbers(t, lit, true)
	at := (int(lit.Height)/2*int(lit.Width) + int(lit.Width)/2) * 4
	for channel, want := range []int{55, 5, 8} {
		difference := int(lit.RGBA[at+channel]) - want
		if difference < -1 || difference > 1 {
			t.Fatal("UnitDNC未独立作用于实际模型，或错误复乘SavedSHD", lit.RGBA[at:at+4])
		}
	}
	e.Revision = 3
	e.Terrain.Ambient = [3]float32{.125, .125, .125}
	e.Terrain.Directional = []v3.DirectionalLight{{Direction: [3]float32{0, -1, 0}, Diffuse: [3]float32{.75, .75, .75}}}
	if err := h.renderer.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	lit = h.capture(t, "R1方向光平面基线")
	before := h.initial.Terrain.Points[40]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 9216)
	for i, pair := range [][2][7]byte{{before, after}, {after, before}, {before, after}, {after, before}} {
		s := h.renderer.Status()
		d := v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Terrain: []v3.TerrainPointChange{{Index: 40, Before: pair[0], After: pair[1]}}, Dirty: []v3.DirtyChunk{{X: 0, Y: 0, Mask: v3.DirtyGeometry | v3.DirtyNormals | v3.DirtyBounds | v3.DirtyShoreline}}}
		if err := h.renderer.Apply(d); err != nil {
			t.Fatal(err)
		}
		c := h.capture(t, fmt.Sprintf("R1高度撤销重做%d", i))
		if i%2 == 0 && bytes.Equal(c.RGBA, lit.RGBA) {
			t.Fatal("局部高度/法线/接收几何未进入真实图像")
		}
		if i%2 == 0 {
			gpuAssertR1HeightNormal(t, c)
		}
		if i%2 == 1 && !bytes.Equal(c.RGBA, lit.RGBA) {
			t.Fatal("高度Undo没有恢复同一完整地表/模型图像")
		}
		if h.renderer.Status().Stats.ChangedChunks != 4 {
			t.Fatal("高度闭包未局限于实际四chunk")
		}
	}
	afterHeight := h.renderer.Status().Stats
	if afterHeight.TextureAssets != stats.TextureAssets || afterHeight.GeometryCreated != stats.GeometryCreated+48 {
		t.Fatal("四笔高度应各更新四块的两地表层和一个shade几何；不得重登记原纹理", stats, afterHeight)
	}
	o := h.initial.Objects[0]
	moved := o
	moved.World[12] = 256
	moved.World[0] = -1
	for i, pair := range [][2]v3.Object{{o, moved}, {moved, o}, {o, moved}} {
		s := h.renderer.Status()
		if err := h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Updated: []v3.ObjectUpdate{{Before: pair[0], After: pair[1]}}}); err != nil {
			t.Fatal(err)
		}
		c := h.capture(t, fmt.Sprintf("R1暖World%d", i))
		// R3（计划08e38e0，实现1d67957）起负World det不再自动翻frontFace，保原固定cull：单面Stand镜像后绕序反转、整体剔除。
		// 偶数步移位加镜像，应无模型像素且不同于lit；奇数步撤销回原World，须与lit逐字节相同。
		if i%2 == 0 && (gpuTintedPixels(c.RGBA) != 0 || bytes.Equal(c.RGBA, lit.RGBA)) || i%2 == 1 && (gpuTintedPixels(c.RGBA) < 8 || !bytes.Equal(c.RGBA, lit.RGBA)) {
			t.Fatal("实际暖World/镜像/UndoRedo图像不符", i, gpuTintedPixels(c.RGBA))
		}
		if s := h.renderer.Status().Stats; s.GeometryCreated != afterHeight.GeometryCreated || s.TextureAssets != afterHeight.TextureAssets {
			t.Fatal("暖World更新重登记了持久资源")
		}
	}
	last := h.capture(t, "R1旧flight基线")
	assertDelayedOldPacket(t, h, last)
	if err := h.renderer.SetSuspended(true); err != nil {
		t.Fatal(err)
	}
	if p, err := h.renderer.CaptureSceneFrame(engine.RenderFrame{}); err != nil || len(p) != 0 {
		t.Fatal("实际renderer暂停仍录制零drawable", err)
	}
	if err := h.renderer.SetSuspended(false); err != nil {
		t.Fatal(err)
	}
	resumed := h.capture(t, "R1恢复新真实呈现")
	if resumed.Receipt.Identity.Token <= last.Receipt.Identity.Token || resumed.Receipt.Identity.EnvironmentRevision != h.renderer.Status().EnvironmentRevision {
		t.Fatal("恢复错认旧flight或环境身份")
	}
}
