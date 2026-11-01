package sceneimport

import (
	"context"
	"errors"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

// R86f：加密壳包缺war3map.w3e时，open报错写明成员名并提示受保护地图；哨兵错误链不变。
// 其它读错误不套受保护提示。
func TestR86fMissingW3EReportsProtectedMap(t *testing.T) {
	i := &importer{ctx: context.Background(), doc: fakeMap{err: editdoc.ErrMemberNotFound}}
	_, _, err := i.originalBlightBrushRules(ini{}, [5]ResourceSource{})
	if !errors.Is(err, editdoc.ErrMemberNotFound) || !strings.Contains(err.Error(), "war3map.w3e") || !strings.Contains(err.Error(), "受保护") {
		t.Fatal("缺W3E报错未写明成员或受保护提示", err)
	}
	bad := errors.New("原包坏读")
	i = &importer{ctx: context.Background(), doc: fakeMap{err: bad}}
	_, _, err = i.originalBlightBrushRules(ini{}, [5]ResourceSource{})
	if !errors.Is(err, bad) || strings.Contains(err.Error(), "受保护") {
		t.Fatal("坏读被误报为受保护地图", err)
	}
}
