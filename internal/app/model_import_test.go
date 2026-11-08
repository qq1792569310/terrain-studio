package app

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func TestModelImportCommand(t *testing.T) {
	request := &sceneimport.ModelImportRequest{SourcePath: "F:/模型/a.mdx", Kind: "doodad"}
	cmd := Command{ID: "import", Action: "model.import", DocID: "doc", ExpectedRevision: 1, ModelImport: request}
	if err := cloneModelImportCommand(&cmd); err != nil {
		t.Fatal(err)
	}
	request.Name = "外部修改"
	if cmd.ModelImport.Name != "" {
		t.Fatal("导入请求没有冻结")
	}
	for _, kind := range []string{"unit", "item"} {
		bad := *cmd.ModelImport
		bad.Kind = kind
		other := cmd
		other.ModelImport = &bad
		if cloneModelImportCommand(&other) == nil {
			t.Fatal("导入接受单位物编", kind)
		}
	}
	other := cmd
	other.ProfilePrepare = &ProfilePrepareControl{TypeID: [4]byte{'A', '0', '0', '0'}}
	if cloneModelImportCommand(&other) == nil {
		t.Fatal("导入接受混合正文")
	}
	delta := editdoc.ChangeSet{ResourcesChanged: true, ResourceMembers: []string{"war3map.w3d"}, Noop: true}
	if !terrainNeedsRender(delta) || deltaSize(delta) == 0 {
		t.Fatal("资源作者被当作无坐标Noop")
	}
	copy := cloneDelta(delta)
	copy.ResourceMembers[0] = "changed"
	if delta.ResourceMembers[0] != "war3map.w3d" {
		t.Fatal("资源delta未冻结成员目录")
	}
}

// CPU只接纳公开作者和冻结资源目录；真实GPU与Present交实际地图验收。
func TestModelImportWorkerHistoryAndReplay(t *testing.T) {
	var external []byte
	p, doc := r9AppPrepared(t, 1, false, func(files, _ map[string][]byte) {
		table := bytes.Replace(files[`doodads\doodads.slk`], []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
		table = bytes.Replace(table, []byte("C;X4;K\"path.blp\"\n"), []byte("C;X4;K\"_\"\n"), 1)
		files[`doodads\doodads.slk`] = append(table, []byte("C;X5;Y2;K0\n")...)
		external = bytes.Clone(files["model0.mdl"])
	})
	path := filepath.Join(t.TempDir(), "外部模型.mdl")
	if err := os.WriteFile(path, external, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	policy := new(sceneimport.PolicyHolder)
	if err := policy.Publish(p.Manifest); err != nil {
		t.Fatal(err)
	}
	c := &Controller{ctx: ctx, cancel: cancel, doc: doc, prepared: p, authorPolicy: policy, mirrorRevision: doc.State().Revision, generation: 1, queue: make(chan work, 8), events: make(chan event, 8), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}}
	go c.worker()
	t.Cleanup(func() { cancel(); <-c.done })
	command := Command{ID: "model-once", Action: "model.import", DocID: doc.State().DocID, ExpectedRevision: doc.State().Revision, ModelImport: &sceneimport.ModelImportRequest{SourcePath: path, BaseTypeID: [4]byte{'S', '0', '0', '0'}}}
	queued, err := c.Submit(command)
	if err != nil {
		t.Fatal(err)
	}
	nextEvent := func() event {
		t.Helper()
		select {
		case e := <-c.events:
			return e
		case <-time.After(5 * time.Second):
			job, _ := c.Job(c.lastJob)
			t.Fatal("资源事件未到owner", job)
			return event{}
		}
	}
	importEvent := nextEvent()
	if importEvent.err != nil || importEvent.resourceProfiles == nil || importEvent.delta == nil || !importEvent.delta.ResourcesChanged || importEvent.reply == nil {
		t.Fatal("导入没有资源候选或owner回执", importEvent.err)
	}
	job, _ := c.Job(queued.ID)
	if job.ModelImport == nil || job.Status != "author_committed" || job.Receipt != nil || !job.PresentedUTC.IsZero() {
		t.Fatal("导入丢失结果或伪造新帧", job)
	}
	if err = c.acceptResourceProfiles(importEvent); err == nil || c.prepared != p || c.resourceRecovery == nil {
		t.Fatal("资源owner缺失未保作者与冻结恢复候选", err)
	}
	warm, err := sceneimport.PrepareRecovery(ctx, doc, c.resourceRecovery)
	if err != nil || !sceneimport.SameResources(c.resourceRecovery, warm) {
		t.Fatal("owner接纳失败后的冻结来源不能准备合法恢复候选", err)
	}
	typeID := job.ModelImport.TypeID
	if typeID == ([4]byte{}) || len(doc.QueryPlacements([4]float32{-1000, -1000, 1000, 1000})) != 0 {
		t.Fatal("导入未分配类型或自动放置了对象")
	}
	place := editdoc.Edit{Add: []editdoc.PlacementSpec{{TypeID: typeID, Position: [3]float32{0, 0, 0}, Scale: [3]float32{1, 1, 1}, Flags: 2, Life: 255}}}
	if resolvePlacementAdds(&place, p) == nil {
		t.Fatal("owner接纳前类型已经可放置")
	}
	undo := Command{ID: "undo-import", Action: "undo", DocID: doc.State().DocID, ExpectedRevision: doc.State().Revision}
	if _, err = c.Submit(undo); err != nil {
		t.Fatal(err)
	}
	select {
	case e := <-c.events:
		t.Fatal("等待owner前执行了后继作者", e.job)
	case <-time.After(20 * time.Millisecond):
	}
	acceptCPU := func(e event) {
		t.Helper()
		w := e.resourceProfiles
		if w == nil || e.err != nil {
			t.Fatal("资源历史缺少候选", e.err)
		}
		c.mu.Lock()
		previous := c.prepared
		candidate := rebaseProfileCandidate(w.candidate, previous, e.delta.BaseRevision)
		err := doc.AppendPathingProfiles(e.delta.DocID, e.delta.Revision, additionalPathingProfiles(previous, candidate), func() error { return policy.ReplaceProfiles(previous.Manifest, candidate.Manifest) })
		if err == nil {
			updatePreparedMirror(candidate, *e.delta)
			c.prepared, c.mirrorRevision = candidate, e.delta.Revision
			c.resourceRecovery = nil
			c.renderAppliedLocked(*e.delta)
		}
		c.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
	}
	acceptCPU(importEvent)
	if err = resolvePlacementAdds(&place, c.prepared); err != nil {
		t.Fatal("资源接纳后类型不可放置", err)
	}
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	importEvent.reply <- nil
	undone := nextEvent()
	acceptCPU(undone)
	if err = resolvePlacementAdds(&place, c.prepared); err == nil {
		t.Fatal("撤销导入后仍允许放置")
	}
	undone.reply <- nil
	redo := Command{ID: "redo-import", Action: "redo", DocID: doc.State().DocID, ExpectedRevision: doc.State().Revision}
	if _, err = c.Submit(redo); err != nil {
		t.Fatal(err)
	}
	redone := nextEvent()
	acceptCPU(redone)
	if err = resolvePlacementAdds(&place, c.prepared); err != nil {
		t.Fatal("原文件删除后Redo未恢复资格", err)
	}
	redone.reply <- nil
	before := doc.State()
	replay, err := c.Submit(command)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		job, _ = c.Job(replay.ID)
		if job.Replayed || job.Status == "failed" || time.Now().After(deadline) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !job.Replayed || job.ModelImport == nil || job.ModelImport.TypeID != typeID || doc.State() != before {
		t.Fatal("重放重新读盘/分配或丢失原结果", job)
	}
	command.ModelImport.Name = "不同正文"
	_, fingerprintErr := c.replayModelImport(work{command: command}, [32]byte{})
	if !errors.Is(fingerprintErr, editdoc.ErrCommandConflict) {
		t.Fatal("异体同ID未拒绝", fingerprintErr)
	}
}
