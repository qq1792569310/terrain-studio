package sceneimport

import (
	"maps"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

type countedMap struct {
	resourceMap
	reads map[string]int
}

func (m countedMap) ReadOriginalMember(name string) ([]byte, error) {
	m.reads[strings.ToLower(strings.ReplaceAll(name, "/", `\`))]++
	return m.resourceMap.ReadOriginalMember(name)
}

// 两个顶层模型共用事件表与图集：接纳后第二个请求不再重读，来源、纹理与绑定同各自重读。
func TestEventTablesSharedAcrossAcceptedRequests(t *testing.T) {
	files := r84SceneFiles()
	files[`r84\parent2.mdl`] = files[`r84\parent.mdl`]
	load := func(fresh bool) (*importer, countedMap, []render.ModelAsset) {
		doc := countedMap{files, map[string]int{}}
		i, _ := r3Importer(files)
		i.doc = doc
		var out []render.ModelAsset
		for _, name := range []string{`R84\Parent.mdl`, `R84\Parent2.mdl`} {
			if fresh {
				i.events = nil
			}
			model, err := i.model(&Profile{Path: name})
			if err != nil || len(model.EventResources) != 3 {
				t.Fatal(name, err, model.EventResources)
			}
			out = append(out, model)
		}
		return i, doc, out
	}
	shared, sharedReads, sharedModels := load(false)
	fresh, freshReads, freshModels := load(true)
	for _, name := range []string{`splats\splatdata.slk`, `replaceabletextures\splats\splat01mature.tga`} {
		if sharedReads.reads[name] != 1 || freshReads.reads[name] != 2 {
			t.Fatal("事件表或图集未在接纳后共享", name, sharedReads.reads[name], freshReads.reads[name])
		}
	}
	if !maps.Equal(shared.sources, fresh.sources) || !reflect.DeepEqual(shared.textures, fresh.textures) {
		t.Fatal("共享后来源或纹理登记与逐次重读不同")
	}
	for n := range sharedModels {
		if !reflect.DeepEqual(sharedModels[n].EventResources, freshModels[n].EventResources) || sharedModels[n].Key != freshModels[n].Key {
			t.Fatal("共享后事件绑定或模型Key不同", n)
		}
	}
	// 命中时补登首次读取的来源（如该来源随失败分叉丢弃），不靠重读。
	want := maps.Clone(shared.sources)
	shared.sources = map[string]ResourceSource{}
	if _, err := shared.eventTable(1); err != nil {
		t.Fatal(err)
	}
	for name := range shared.events.levels {
		if _, err := shared.eventTexture(name); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{`splats\splatdata.slk`, `replaceabletextures\splats\splat01mature.tga`} {
		if shared.sources[name] != want[name] || sharedReads.reads[name] != 1 {
			t.Fatal("命中未补登原来源或发生重读", name, shared.sources[name], want[name])
		}
	}
}
