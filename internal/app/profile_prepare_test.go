package app

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/doo"
)

func TestProfilePrepareCommand(t *testing.T) {
	prepared, doc := r9AppPrepared(t, 1, false, func(files, _ map[string][]byte) {
		// 普通DOO行明确使用无footprint、无模型影子定义，保留原model0资源。
		table := bytes.Replace(files[`doodads\doodads.slk`], []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
		table = bytes.Replace(table, []byte("C;X4;K\"path.blp\"\n"), []byte("C;X4;K\"_\"\n"), 1)
		files[`doodads\doodads.slk`] = append(table, []byte("C;X5;Y2;K0\n")...)
		file, err := doo.Parse(files["war3map.doo"])
		if err != nil {
			t.Fatal(err)
		}
		file.Entries = append(file.Entries, doo.Entry{TypeID: [4]byte{'S', '0', '0', '0'}, X: 0, Y: 0, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1})
		files["war3map.doo"], err = file.Build()
		if err != nil {
			t.Fatal(err)
		}
	})
	if len(prepared.Profiles) != 1 {
		t.Fatal("队列夹具未到达已准备类型", len(prepared.Profiles))
	}
	ctx, cancel := context.WithCancel(context.Background())
	owner := &Controller{ctx: ctx, cancel: cancel, doc: doc, prepared: prepared, mirrorRevision: doc.State().Revision, generation: 7, queue: make(chan work, 8), events: make(chan event, 8), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}}
	go owner.worker()
	t.Cleanup(func() { cancel(); <-owner.done })
	profile := prepared.Profiles[0]
	control := &ProfilePrepareControl{TypeID: profile.TypeID, Variation: profile.Variation}
	command := Command{ID: "prepare-once", Action: "profile.prepare", DocID: doc.State().DocID, ExpectedRevision: doc.State().Revision, ProfilePrepare: control}
	before := doc.State()
	queued, err := owner.Submit(command)
	if err != nil {
		t.Fatal(err)
	}
	control.Variation++
	accept := func() (event, error) {
		t.Helper()
		select {
		case e := <-owner.events:
			err := owner.acceptProfilePrepare(e)
			if err != nil {
				owner.fail(e.job, err)
			}
			e.profilePrepare.close()
			e.reply <- err
			return e, err
		case <-time.After(5 * time.Second):
			t.Fatal("准备事件未到owner")
			return event{}, nil
		}
	}
	if _, err = accept(); err != nil {
		t.Fatal(err)
	}
	job, _ := owner.Job(queued.ID)
	if job.Status != "completed" || !job.Noop || job.Receipt != nil || !job.AuthorCommittedUTC.IsZero() || !job.PresentedUTC.IsZero() || job.Revision != before.Revision || doc.State() != before || owner.prepared != prepared {
		t.Fatal("准备Noop伪造作者或帧提交", job)
	}
	command.ProfilePrepare = &ProfilePrepareControl{TypeID: profile.TypeID, Variation: profile.Variation}
	retry, err := owner.Submit(command)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = accept(); err != nil {
		t.Fatal(err)
	}
	job, _ = owner.Job(retry.ID)
	if !job.Replayed || doc.State() != before {
		t.Fatal("同ID准备未沿重放语义返回", job)
	}
	command.ProfilePrepare.Variation++
	if _, err = owner.Submit(command); err != nil {
		t.Fatal(err)
	}
	if _, err = accept(); !errors.Is(err, editdoc.ErrCommandConflict) || doc.State() != before {
		t.Fatal("异体同ID未拒绝或污染作者", err)
	}
	bad := command
	bad.ID = "prepare-mixed"
	bad.Edit.Remove = []editdoc.Handle{{Slot: 1, Generation: 1}}
	if _, err = owner.Submit(bad); err == nil {
		t.Fatal("准备混入作者正文")
	}
}
