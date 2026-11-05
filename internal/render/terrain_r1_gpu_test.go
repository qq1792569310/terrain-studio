package render_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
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
