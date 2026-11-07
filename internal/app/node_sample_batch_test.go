package app

import (
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestNodePoseBatchHostSharesSamplerHistory(t *testing.T) {
	prepared := r46HostPrepared(t, "plain_pre2")
	a, b := prepared.Scene.Objects[0], prepared.Scene.Objects[1]
	if a.Asset != b.Asset || a.ModelSourceKey != b.ModelSourceKey || a.World == b.World {
		t.Fatal("R46夹具需提供同源且世界矩阵不同的两个DOO")
	}
	owner, tick := r36HostOwner(t)
	doc, clock, _ := r36HostInstall(t, owner, tick, prepared)

	// effect_frame.go整帧成功后接纳普通状态表，scalar_runtime.go的nodeState就是各实例实际保留的hint根。
	coldRoot := doc.scalarObjects.get(a.ID).nodeState
	if coldRoot == nil || doc.scalarObjects.get(b.ID).nodeState != coldRoot {
		t.Fatal("首帧的两个同源实例未形成共享节点历史")
	}
	warm := r36HostStep(t, owner, tick, doc, clock, 150)
	warmRoot := doc.scalarObjects.get(a.ID).nodeState
	if warmRoot == nil || warmRoot == coldRoot || doc.scalarObjects.get(b.ID).nodeState != warmRoot {
		t.Fatal("同时间的两个实例未共同推进到新节点历史")
	}
	for _, object := range prepared.Scene.Objects {
		info := r46HostNode(t, doc, warm, object, 150, 64).Info()
		if info.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 150, GlobalElapsedMS: 150}) ||
			!info.PreF || !info.Published || info.Key.DocID != prepared.Scene.DocID ||
			info.InstanceWorld != war3ModelWorld(object.World) || info.SimulationRevision != warm.SimulationRevision {
			t.Fatal("共享取样后实例世界矩阵、时间或发布身份不符", info)
		}
	}

	// 源键沿0、128、32、160排列，回绕到50时暖历史仍从32取样，平移保持64。
	loop := r36HostStep(t, owner, tick, doc, clock, 250)
	old := r46HostNode(t, doc, loop, b, 50, 64)
	oldInfo := old.Info()
	frame := int32(80)
	if !r36HostControl(t, clock, PlaybackControl{Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: a.ID.Slot, Generation: a.ID.Generation}, Asset: a.Asset, FrameMS: &frame}}}) {
		t.Fatal("单对象跳帧未形成真实播放控制")
	}
	changed := r36HostStep(t, owner, tick, doc, clock, 250)
	fresh := r46HostNode(t, doc, changed, a, 80, 80)
	retained := r46HostNode(t, doc, changed, b, 50, 64)
	soughtRoot := doc.scalarObjects.get(a.ID).nodeState
	if soughtRoot == nil || soughtRoot == warmRoot || doc.scalarObjects.get(b.ID).nodeState != warmRoot {
		t.Fatal("单对象跳帧未分离历史或改写了另一实例的旧根")
	}
	if changed.PosePublishSerial <= loop.PosePublishSerial || fresh.Info().PreF || !retained.Info().PreF || old.Info() != oldInfo {
		t.Fatal("单对象跳帧后的新发布或旧冻结结果不符")
	}
}
