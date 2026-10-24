package sceneimport

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

func r9RewriteAuthor(files resourceMap, p *Prepared) {
	p.Terrain.Points = bytes.Clone(p.GroundBytes)
	files["war3map.w3e"] = (&w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, Width: int32(p.Terrain.Width), Height: int32(p.Terrain.Height), CenterX: p.Terrain.CenterX, CenterY: p.Terrain.CenterY, GroundIDs: p.Terrain.GroundIDs, CliffIDs: p.Terrain.CliffIDs, Points: p.GroundBytes}).Build()
}
func r9HeightDoc(t *testing.T, files resourceMap, p *Prepared, check editdoc.TerrainPolicy) *editdoc.Document {
	t.Helper()
	doc := r9OpenColdDocument(t, files, p, check)
	if err := doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal("真实Doc必须绑定同一特殊派生", err)
	}
	return doc
}
func r9HeightApply(doc *editdoc.Document, id string) (editdoc.ChangeSet, error) {
	return doc.Apply(editdoc.Meta{CommandID: id, ExpectedRevision: doc.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{10, 10, 10, 10}, DeltaRaw: 256}}})
}

func TestR9SpecialHeightPolicyUsesActualFullHalo(t *testing.T) {
	files, p := r9ColdFiles(t, r9DefaultRaw())
	r9CompleteCold(t, files, p, nil)
	calls := 0
	var borrowed *editdoc.TerrainPolicyView
	doc := r9HeightDoc(t, files, p, func(in editdoc.TerrainIntent) error {
		if len(in.Points) != 0 {
			calls++
			borrowed = in.View
			if in.View == nil || len(in.Points) != 1 || in.Points[0].X != 10 || in.Points[0].Y != 10 {
				t.Fatal("未进入真实低14候选")
			}
		}
		return p.Manifest.CheckTerrain(in)
	})
	delta, err := r9HeightApply(doc, "height")
	if err != nil || len(delta.Points) != 1 || calls != 1 || doc.State().Revision != 2 {
		t.Fatal("有效完整特殊派生仍被全局资格拒绝", calls, err)
	}
	if delta.Points[0].Before != ([7]byte{0, 32, 0, 0, 0, 0, 0xf2}) || delta.Points[0].After != ([7]byte{0, 33, 0, 0, 0, 0, 0xf2}) {
		t.Fatal("真实低14净证偏离独立字节", delta.Points)
	}
	if borrowed == nil {
		t.Fatal("未获得真实View")
	}
	if _, _, err := borrowed.Point(8, 8); !errors.Is(err, editdoc.ErrPolicyView) {
		t.Fatal("调用期View在返回后未失效", err)
	}
	closure, err := p.Cliffs.State.HeightDependencies().Query([]cliff.PointID{180})
	if err != nil {
		t.Fatal(err)
	}
	if len(closure.Execution) == 0 || len(closure.QualificationPoints) < 1 || len(closure.QualificationChunks) == 0 {
		t.Fatal("没有特殊完整Ground/normal闭包", closure)
	}
	// 原低14点在footprint之外；真实模型反向读域内的8,8荒芜必须阻止这次写入。
	badFiles, bad := r9ColdFiles(t, r9DefaultRaw())
	id := 8*17 + 8
	bad.Scene.Terrain.Points[id][4] |= 0x20
	bad.GroundBytes[id*7+4] |= 0x20
	r9RewriteAuthor(badFiles, bad)
	r9CompleteCold(t, badFiles, bad, nil)
	blockedCalls := 0
	blocked := r9HeightDoc(t, badFiles, bad, func(in editdoc.TerrainIntent) error {
		if len(in.Points) > 0 {
			blockedCalls++
		}
		return bad.Manifest.CheckTerrain(in)
	})
	_, err = r9HeightApply(blocked, "full-halo-block")
	if !errors.Is(err, editdoc.ErrUnsupported) || !strings.Contains(err.Error(), "荒芜") || blockedCalls != 1 || blocked.State().Revision != 1 || blocked.State().HistoryBytes != 0 || blocked.State().PathingTouched {
		t.Fatal("远端真实halo未拒或失败部分提交", blockedCalls, blocked.State(), err)
	}
	view, err := blocked.ReadTerrain(1, [4]int{0, 0, 16, 16})
	if err != nil || !reflect.DeepEqual(view.Points, bad.Scene.Terrain.Points) {
		t.Fatal("政策失败改变作者", err)
	}
}

func TestR9SpecialPolicyKeepsUnclosedConsumersBlocked(t *testing.T) {
	for _, flag := range []byte{0x20, 0x40} {
		files, p := r9ColdFiles(t, r9DefaultRaw())
		id := 8*17 + 8
		p.Scene.Terrain.Points[id][4] |= flag
		p.GroundBytes[id*7+4] |= flag
		r9RewriteAuthor(files, p)
		r9CompleteCold(t, files, p, nil)
		doc := r9HeightDoc(t, files, p, p.Manifest.CheckTerrain)
		_, err := r9HeightApply(doc, "unclosed")
		word := "荒芜"
		if flag == 0x40 {
			word = "水"
		}
		if !errors.Is(err, editdoc.ErrUnsupported) || !strings.Contains(err.Error(), word) || doc.State().Revision != 1 {
			t.Fatal("未闭消费者被特殊显示绕过", flag, err)
		}
	}
	files, p := r9ColdFiles(t, r9DefaultRaw())
	i, _ := r9CompleteCold(t, files, p, nil)
	_, err := i.newCapabilityManifest(r9Seed(p), nil, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight})
	if !errors.Is(err, editdoc.ErrUnsupported) || !strings.Contains(err.Error(), "特殊地形") {
		t.Fatal("缺Prepared仅有renderer定义就放开作者", err)
	}
	seed := r9Seed(p)
	seed.Placements = []editdoc.Placement{{TypeID: [4]byte{'U', 'N', 'K', 'N'}}}
	m, err := i.newCapabilityManifest(seed, nil, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight, Special: p.Special})
	if err != nil {
		t.Fatal(err)
	}
	doc := r9HeightDoc(t, files, p, m.CheckTerrain)
	_, err = r9HeightApply(doc, "unknown-projection")
	if !errors.Is(err, editdoc.ErrUnsupported) || !strings.Contains(err.Error(), "投影") {
		t.Fatal("未知投影消费者未保留", err)
	}
	// 非法拓扑明确验证作者位保护早拒；不把净证错误冒同点混合作者验收。
	point := editdoc.TerrainPointChange{X: 10, Y: 10, Before: p.Scene.Terrain.Points[180], After: p.Scene.Terrain.Points[180]}
	point.After[6] ^= 1
	err = r8CheckTerrain(t, r9Seed(p), p.Manifest, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{point}}, "尚未支持的作者位")
	if !errors.Is(err, editdoc.ErrUnsupported) || !strings.Contains(err.Error(), "尚未支持的作者位") {
		t.Fatal("原作者位门放宽", err)
	}
}
