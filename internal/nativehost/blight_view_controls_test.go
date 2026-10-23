package nativehost

import (
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/app"
)

func TestR7NativeBlightViewCommandKeepsAuthorState(t *testing.T) {
	state := app.TerrainViewSnapshot{EnvironmentRevision: 8, ShowBlight: true, Pending: true}
	before := state
	p, ok := blightViewControlForMenu(menuShowBlight, state)
	if !ok || p.ShowBlight == nil || *p.ShowBlight || p.ExpectedEnvironmentRevision != 8 || !reflect.DeepEqual(state, before) {
		t.Fatal("菜单改作者/显示前态或丢显式false", p)
	}
	*p.ShowBlight = true
	if !state.ShowBlight {
		t.Fatal("菜单指针别名")
	}
	if _, ok = blightViewControlForMenu(menuShowBlight, app.TerrainViewSnapshot{}); ok {
		t.Fatal("未准备域开放菜单")
	}
	if _, ok = blightViewControlForMenu(menuShowBlight+1, state); ok {
		t.Fatal("抢走其它菜单动作")
	}
}
