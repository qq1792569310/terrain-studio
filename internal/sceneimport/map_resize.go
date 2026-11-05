package sceneimport

import (
	"context"
	"errors"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
)

type memberReadFunc func(string) ([]byte, error)

func (f memberReadFunc) ReadOriginalMember(name string) ([]byte, error) { return f(name) }

// ResizeRulesWithProfile 按整图重排后的成员重算工具规则（同ReadOpenRulesWithProfile，读口换成新成员）。
func ResizeRulesWithProfile(ctx context.Context, gameDir string, profile EditorProfile) editdoc.ResizeRules {
	return func(read func(string) ([]byte, error)) (editdoc.BrushRules, error) {
		if !profile.valid() {
			return editdoc.BrushRules{}, errors.New("重排缺少登记的编辑器profile")
		}
		g, err := gamedata.Open(gameDir)
		if err != nil {
			return editdoc.BrushRules{}, err
		}
		defer g.Close()
		i := &importer{ctx: ctx, doc: memberReadFunc(read), game: g, editorProfile: profile}
		return i.brushRules()
	}
}
