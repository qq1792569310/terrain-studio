package app

import (
	"bytes"
	"context"
	"path"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r41HostMemberExpectations(t *testing.T, member string, body, pixel []byte, model *mdx.Model) map[string][]byte {
	t.Helper()
	members := map[string][]byte{member: body}
	for _, texture := range model.Textures {
		name := strings.ReplaceAll(texture.Path, "\\", "/")
		if name == "" {
			t.Fatal("独立PRE2源缺明确纹理路径")
		}
		name = strings.ToLower(strings.ReplaceAll(strings.TrimSuffix(name, path.Ext(name))+".tga", "/", "\\"))
		members[name] = pixel
	}
	return members
}

func r41HostArchiveMembers(t *testing.T, filename, id string, members map[string][]byte) {
	t.Helper()
	archive, err := mpq.Open(filename)
	if err != nil {
		t.Fatal("PRE2输入只读重开失败", id, err)
	}
	sized, ok := archive.(interface{ Size(string) (uint32, error) })
	if !ok {
		_ = archive.Close()
		t.Fatal("PRE2输入归档缺独立大小查询", id)
	}
	for name, expected := range members {
		found, err := mpq.HasNamedMember(archive, name)
		if err != nil || !found {
			_ = archive.Close()
			t.Fatalf("PRE2输入MPQ真实名称缺失 id=%s name=%s found=%t err=%v", id, name, found, err)
		}
		size, err := sized.Size(name)
		if err != nil || uint64(size) != uint64(len(expected)) {
			_ = archive.Close()
			t.Fatalf("PRE2输入MPQ大小不同 id=%s name=%s got=%d want=%d err=%v", id, name, size, len(expected), err)
		}
		actual, err := archive.Read(name)
		if err != nil || !bytes.Equal(actual, expected) {
			_ = archive.Close()
			t.Fatalf("PRE2输入MPQ正文不同 id=%s name=%s gotBytes=%d wantBytes=%d err=%v", id, name, len(actual), len(expected), err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal("PRE2输入只读关闭失败", id, err)
	}
}

func r41HostDocumentMembers(t *testing.T, document *editdoc.Document, id string, members map[string][]byte) {
	t.Helper()
	for name, expected := range members {
		found, err := document.HasOriginalMember(name)
		if err != nil || !found {
			t.Fatalf("PRE2输入Document名称缺失 id=%s name=%s found=%t err=%v", id, name, found, err)
		}
		size, err := document.OriginalMemberSize(name)
		if err != nil || size != uint64(len(expected)) {
			t.Fatalf("PRE2输入Document大小不同 id=%s name=%s got=%d want=%d err=%v", id, name, size, len(expected), err)
		}
		actual, err := document.ReadOriginalMember(name)
		if err != nil || !bytes.Equal(actual, expected) {
			t.Fatalf("PRE2输入Document正文不同 id=%s name=%s gotBytes=%d wantBytes=%d err=%v", id, name, len(actual), len(expected), err)
		}
	}
}

// 包含真实全局Step清理/采样顺序；只重用r36 pose helper会遗漏70AEE0前的flags重置。
func r41HostStep(t *testing.T, owner *ProcessRuntime, tick *uint32, doc *effectDocument, clock *playbackClock, ms int64) render.ModelFrameInput {
	t.Helper()
	now := time.Unix(400, 0).Add(time.Duration(ms) * time.Millisecond)
	*tick = uint32(ms)
	if err := owner.beginHostRound(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if err := clock.advance(now, false); err != nil {
		t.Fatal(err)
	}
	stamp := mdx.PRE2ClockStamp{DocID: doc.docID, Revision: doc.revision, TerrainOrder: doc.terrainOrder, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial + 1, StepSerial: owner.stepSerial, PosePublishSerial: owner.poseSerial, CameraRevision: 1}
	if err := owner.globalStep(context.Background(), now, clock.paused || clock.suspended, stamp); err != nil {
		t.Fatal("正式全局FX步骤失败", err)
	}
	input, _, err := owner.publishEffects(context.Background(), doc, clock, r13EffectView(t), now)
	if err != nil {
		t.Fatal("PRE2实际发布未到完整冻结帧", err)
	}
	return input
}

func r41HostEmitter(t *testing.T, input render.ModelFrameInput, instance uint64) mdx.PRE2EmitterSnapshot {
	t.Helper()
	if input.PRE2 == nil {
		t.Fatal("实际帧缺PRE2冻结正文")
	}
	for n := 0; n < input.PRE2.EmitterCount(); n++ {
		emitter, err := input.PRE2.Emitter(n)
		if err != nil {
			t.Fatal(err)
		}
		if emitter.ModelInstanceID == instance {
			if emitter.VisibilityDomain != mdx.PRE2VisibilityGame || emitter.NodeDomain != mdx.ClassicNodeGameArithmetic {
				t.Fatal("实际snapshot不是同源独立Visibility/Node策略")
			}
			return emitter
		}
	}
	t.Fatal("实际模型实例没有PRE2 emitter")
	return mdx.PRE2EmitterSnapshot{}
}
