package mdx

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"
)

func TestRewriteVisualPaths(t *testing.T) {
	const source = `Version { FormatVersion 800, }
// Image "Textures\new\main.blp" 与 Path "FX\child.mdl" 是注释。
Model "Textures\new\main.blp" { AnimationFile "FX\child.mdl", }
Textures 2 {
	Bitmap { Image "Textures\new\main.blp", WrapHeight, }
	Bitmap { Image "Textures\new\main.blp", ReplaceableId 1, }
}
Attachment "FX\child.mdl" { ObjectId 0, Path "FX\child.mdl", AttachmentID 7, }
ParticleEmitter "发射" { ObjectId 1, EmitterUsesTGA, Particle { Path "FX\particle.mdx", } }
ParticleEmitter "非模型" { ObjectId 2, EmitterUsesTGA, Particle { Path "FX\particle.tga", } }
PivotPoints 3 { {0,0,0}, {0,0,0}, {0,0,0}, }
`
	const expected = `Version { FormatVersion 800, }
// Image "Textures\new\main.blp" 与 Path "FX\child.mdl" 是注释。
Model "Textures\new\main.blp" { AnimationFile "FX\child.mdl", }
Textures 2 {
	Bitmap { Image "import\asset0.blp", WrapHeight, }
	Bitmap { Image "Textures\new\main.blp", ReplaceableId 1, }
}
Attachment "FX\child.mdl" { ObjectId 0, Path "import\asset1.mdl", AttachmentID 7, }
ParticleEmitter "发射" { ObjectId 1, EmitterUsesTGA, Particle { Path "import\asset2.mdx", } }
ParticleEmitter "非模型" { ObjectId 2, EmitterUsesTGA, Particle { Path "FX\particle.tga", } }
PivotPoints 3 { {0,0,0}, {0,0,0}, {0,0,0}, }
`
	binarySource, err := CompileMDL([]byte(source))
	if err != nil {
		t.Fatal("路径测试源语法无效", err)
	}
	binaryExpected, err := CompileMDL([]byte(expected))
	if err != nil {
		t.Fatal("路径测试预期语法无效", err)
	}
	var unknown mdlBinary
	unknown.chunk("XTRA", []byte(`Textures\new\main.blp FX\child.mdl FX\particle.mdx`))
	for _, tc := range []struct {
		name          string
		format        ClassicFormat
		input, expect []byte
	}{
		{"保留MDL注释和其它同名字符串", ClassicTextMDL, []byte("\xef\xbb\xbf" + source), []byte("\xef\xbb\xbf" + expected)},
		{"保留MDX非路径字节", ClassicBinaryMDX, append(binarySource.Binary, unknown...), append(binaryExpected.Binary, unknown...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := bytes.Clone(tc.input)
			var kinds []VisualPathKind
			got, err := RewriteVisualPaths(tc.input, tc.format, func(kind VisualPathKind, from string) (string, error) {
				kinds = append(kinds, kind)
				switch from {
				case `Textures\new\main.blp`:
					return `import\asset0.blp`, nil
				case `FX\child.mdl`:
					return `import\asset1.mdl`, nil
				case `FX\particle.mdx`:
					return `import\asset2.mdx`, nil
				default:
					return "", fmt.Errorf("意外路径%s", from)
				}
			})
			if err != nil || !bytes.Equal(got, tc.expect) || !bytes.Equal(tc.input, before) || !reflect.DeepEqual(kinds, []VisualPathKind{VisualTexturePath, VisualAttachmentPath, VisualParticleModelPath}) {
				t.Fatal("路径范围、格式保全或原输入改变", kinds, err)
			}
		})
	}
}
