package render

import (
	"testing"
	"unsafe"
)

// R86f：上一帧PRE2目录在新帧发布前仍保回退，但不再占64MiB负载池；负载满仍前置拒绝。
// 夹具沿r13（pre2_fixture_test.go）；改写r.modelFrame.pre2的stats.OwnedBytes与directory两个私有字段，
// 模拟211D8012（n=23641，目录37826960B、负载0）那样的大目录旧帧，避免真造两万多发射器。
func TestR86fPRE2DirectoryOutsidePayloadPool(t *testing.T) {
	s, rt := r13Fixture(t, false)
	r, _ := r13Open(t, s)
	r13Prepare(t, r, rt)
	first := r.modelFrame.pre2
	n := uint64(first.stats.Emitters)
	want := uint64(unsafe.Sizeof(pre2Frame{})) + 1024 + n*(uint64(unsafe.Sizeof(pre2Draw{}))+1024)
	if n == 0 || first.directory != want || first.stats.OwnedBytes < want || first.stats.LiveParticles == 0 {
		t.Fatal("目录报价不是按本帧发射器数", n, first.directory, want, first.stats.OwnedBytes)
	}
	payload := first.stats.OwnedBytes - first.directory
	if r.pre2HeldBytes() != payload {
		t.Fatal("旧帧目录仍计入负载池", r.pre2HeldBytes(), payload)
	}

	// 旧帧目录大到与新帧目录合计超过64MiB：原门在这里拒绝。
	big := pre2RenderByteLimit/2 + 1
	first.stats.OwnedBytes, first.directory = big+payload, big
	before := r.modelFrame
	if err := r.PrepareModelFrame(rt.Input(t, r)); err != nil || r.modelFrame == before || r.modelFrame.pre2 == nil {
		t.Fatal("同布局两份目录同时存在被拒", err)
	}
	if next := r.modelFrame.pre2; next.directory != want || r.Status().PRE2.OwnedBytes != next.stats.OwnedBytes || next.stats.LiveParticles == 0 || next.stats.OwnedBytes <= next.directory || r.pre2HeldBytes() != next.stats.OwnedBytes-next.directory+r.pre2Spare.bytes() {
		t.Fatal("状态OwnedBytes不再是目录＋负载", r.Status().PRE2.OwnedBytes, next.directory)
	}

	// 负载池本身仍有上限：旧flight页占满64MiB时新帧前置拒绝并保原帧。
	r.modelPages = append(r.modelPages, &modelPacketPage{busy: true, pre2Bytes: pre2PayloadByteLimit})
	before = r.modelFrame
	if err := r.PrepareModelFrame(rt.Input(t, r)); err == nil || r.modelFrame != before {
		t.Fatal("负载池满未前置拒绝或换了原帧", err)
	}
	r.modelPages = r.modelPages[:len(r.modelPages)-1]
}

func TestR86jPRE2PayloadBeyond512MiB(t *testing.T) {
	s, rt := r13Fixture(t, false)
	r, _ := r13Open(t, s)
	r13Prepare(t, r, rt)
	// 沿R86f私有字段夹具模拟旧flight拥有量，不真分配512MiB。
	r.modelPages = append(r.modelPages, &modelPacketPage{busy: true, pre2Bytes: (512 << 20) + 1})
	before := r.modelFrame
	err := r.PrepareModelFrame(rt.Input(t, r))
	r.modelPages = r.modelPages[:len(r.modelPages)-1]
	if err != nil || r.modelFrame == before || r.modelFrame.pre2.stats.LiveParticles == 0 {
		t.Fatal("PRE2旧flight超过512MiB仍拒绝正常新帧", err)
	}
}
