package render_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR102LocalLightSourceTypeGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根入口显式执行R102唯一实际GPU父")
	}
	output := os.Getenv("TERRAIN_V3_R102_GPU_OUTPUT_DIRECTORY")
	wantOutput, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.52", "acceptance", "r102-lite-type-gate-r1"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), wantOutput) {
		t.Fatal("R102缺根预建的唯一版本化GPU槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R102输出槽须由根预建", err)
	}
	// 沿R97内存／嵌入AssetDatabase入口，只保白色平地，不调用app配置或资源扫描。
	scene := gpuScene()
	scene.DocID, scene.ModelState.DocID = "R102灯源类型实际GPU", "R102灯源类型实际GPU"
	scene.Models, scene.Objects = nil, nil
	scene.Environment.Terrain = v3.LightingState{Ambient: [3]float32{.125, .125, .125}}
	for i := range scene.Textures {
		if scene.Textures[i].Key != (v3.AssetKey{1}) {
			continue
		}
		for j := range scene.Textures[i].Levels {
			pixels := scene.Textures[i].Levels[j].Pixels
			for at := 0; at < len(pixels); at += 4 {
				copy(pixels[at:], []byte{255, 255, 255, 255})
			}
		}
	}
	h := startGPUScene(t, v3.TakeSceneModelTextures(scene))
	world := [16]float32{0: 3, 5: 4, 10: 2, 12: 20000, 13: 30000, 14: 40000, 15: 1}
	var first *v3.Receipt
	previousSubmission := uint64(0)
	var actual []struct {
		Name         string
		Source       string
		Definition   mdx.LocalLightDefinitionInfo
		Pose         mdx.NodePoseResultInfo
		Sample       mdx.LocalLightSample
		Mapped       v3.LocalLight
		Want, Center [4]byte
		Receipt      *v3.Receipt
	}
	for i, control := range []struct {
		name, kind, color, ambient  string
		intensity, ambientIntensity float32
		point                       bool
		vector, diffuse, ambientRGB [3]float32
		want                        [4]byte
	}{
		{"type0-point", "Omnidirectional", "1,0,0", "0,0,0", .5, 0, true, [3]float32{20048, 30080, 40056}, [3]float32{0, 0, .5}, [3]float32{}, [4]byte{32, 32, 32, 255}},
		{"type1-directional", "Directional", "1,0,0", "0,0,0", .5, 0, false, [3]float32{0, 0, -2}, [3]float32{0, 0, .5}, [3]float32{}, [4]byte{32, 32, 159, 255}},
		{"type2-ambient", "Ambient", "0,0,0", "0,1,0", 0, .5, false, [3]float32{0, 0, -2}, [3]float32{}, [3]float32{0, .5, 0}, [4]byte{32, 159, 32, 255}},
	} {
		// MDL静态Color沿已有BGR桥；节点Translation必须使用合法单键轨，不能写static Translation。
		source := fmt.Sprintf(`Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
Light "R102" { ObjectId 0, %s,
 static AttenuationStart 0, static AttenuationEnd 200,
 static Color {%s}, static Intensity %g, static AmbColor {%s}, static AmbIntensity %g,
 Visibility 1 { DontInterp, 0:1, }
 Translation 1 { DontInterp, 0:{11,13,17}, }
}
PivotPoints 1 { {5,7,11}, }
`, control.kind, control.color, control.intensity, control.ambient, control.ambientIntensity)
		options := mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}
		quote, err := mdx.QuoteGameNativeKRTX8Compile([]byte(source), options, 1<<30)
		if err != nil {
			t.Fatal("R102完整LIGHT源预扫失败", control.name, err)
		}
		compiled, err := mdx.CompileGameModelNativeKRTX8([]byte(source), options, mdx.RibbonCompileBudget{MaxRetainedBytes: quote.RetainedUpper, MaxWorkspaceBytes: quote.WorkspacePeakUpper, MaxWorkSteps: quote.WorkStepsUpper})
		if err != nil {
			t.Fatal("R102完整LIGHT源编译失败", control.name, err)
		}
		if compiled.Lights == nil || compiled.NodePose == nil || compiled.Lights.NodePoseDefinition() != compiled.NodePose || compiled.Classic != nil || compiled.PRE2 != nil || compiled.Ribbon != nil {
			t.Fatal("R102不是纯LIGHT与同源共同节点根", control.name)
		}
		definition := compiled.Lights.Info()
		if definition.CompilerABI != 3 || definition.LightCount != 1 || definition.DefaultSequence != 0 {
			t.Fatal("R102源类型ABI或有效SEQS不符", control.name, definition)
		}
		state, err := compiled.NodePose.NewState()
		if err != nil {
			t.Fatal(err)
		}
		_, pose, err := compiled.NodePose.Prepare(state, mdx.NodePosePrepareInput{
			Stamp: mdx.RibbonFrameStamp{DocID: scene.DocID, Revision: 1, SimulationRevision: 1, SampleSerial: uint64(i + 1), PosePublishSerial: 1, CameraRevision: h.view.Revision},
			Key:   mdx.RibbonModelKey{DocID: scene.DocID, ModelInstanceID: uint64(i + 1), Generation: 1}, Ordinary: true, NodeDomain: mdx.ClassicNodeGameArithmetic,
			Time: mdx.ClassicTime{Sequence: 0, FrameMS: 0}, InstanceWorld: world, Camera: h.view.NativeCamera,
		})
		if err != nil {
			t.Fatal("R102合法共同pose未到采样", control.name, err)
		}
		samples, err := compiled.Lights.Sample(pose)
		if err != nil || len(samples) != 1 {
			t.Fatal("R102真实LIGHT采样失败", control.name, samples, err)
		}
		sample := samples[0]
		// 独立公式：点=T+S·(Translation+pivot)；非0取负第三基轴原长2，不含T/pivot。
		if sample.Ordinal != 0 || sample.Point != control.point || sample.Vector != control.vector || sample.Diffuse != control.diffuse || sample.Ambient != control.ambientRGB || sample.Intensity != control.intensity || sample.AmbientIntensity != control.ambientIntensity {
			t.Fatal("R102真实源采样不等事前向量/颜色", control.name, sample)
		}
		// 与app现桥同式，所有字段来自真实Sample，不手填Pointfalse或方向。
		light := v3.LocalLight{Point: sample.Point, Vector: [3]float32{sample.Vector[0], sample.Vector[2], sample.Vector[1]}, Diffuse: sample.Diffuse, Ambient: sample.Ambient, Intensity: sample.Intensity, AmbientIntensity: sample.AmbientIntensity}
		capture := r97GPUCapture(t, h, control.name, []v3.LocalLight{light}, previousSubmission)
		previousSubmission = capture.Receipt.Submission
		if first == nil {
			first = capture.Receipt
		} else {
			a, b := capture.Receipt.Identity, first.Identity
			if a.DocID != b.DocID || a.Scene != b.Scene || a.Revision != b.Revision || a.CameraRevision != b.CameraRevision || a.EnvironmentRevision != b.EnvironmentRevision || a.SimulationRevision != b.SimulationRevision || a.SampleSerial <= b.SampleSerial || a.Token <= b.Token {
				t.Fatal("R102三图未保持同场景状态与严格新帧", a, b)
			}
		}
		r97GPUWritePNG(t, filepath.Join(output, control.name+".png"), capture)
		cx, cy := int(capture.Width)/2, int(capture.Height)/2
		// Type0超Range灰32；D3D9设备方向归一后Type1 dot=1，(.125+.5)*255→蓝159；Type2绿159不变。
		// 归一仅在GPU表副本，前面的真实Sample仍断原长2；旧r0蓝255不冒原生设备视觉。
		for y := cy - 2; y <= cy+2; y++ {
			for x := cx - 2; x <= cx+2; x++ {
				r5GPUAssertPixel(t, control.name, capture, x, y, control.want, 2)
			}
		}
		at := (cy*int(capture.Width) + cx) * 4
		actual = append(actual, struct {
			Name         string
			Source       string
			Definition   mdx.LocalLightDefinitionInfo
			Pose         mdx.NodePoseResultInfo
			Sample       mdx.LocalLightSample
			Mapped       v3.LocalLight
			Want, Center [4]byte
			Receipt      *v3.Receipt
		}{control.name, source, definition, pose.Info(), sample, light, control.want, [4]byte(capture.RGBA[at : at+4]), capture.Receipt})
	}
	file, err := os.OpenFile(filepath.Join(output, "actual-r1.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewEncoder(file).Encode(actual)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal("R102真实三图来源/采样/回执记录失败", err, closeErr)
	}
}
