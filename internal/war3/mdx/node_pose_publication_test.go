package mdx

import "testing"

func TestNodePosePublicationReadout(t *testing.T) {
	var missing *NodePoseResult
	var unpublished NodePoseResult
	if missing.PublishedAt(0, 0) || unpublished.PublishedAt(0, 0) {
		t.Fatal("空结果或未发布结果通过了发布序号判断")
	}

	d := r37Compile(t, r46BankSource(r46Translation, "")).NodePoseDefinition()
	cold, err := d.NewState()
	if err != nil {
		t.Fatal(err)
	}
	_, original := r46Prepare(t, d, cold, 50, false, 1)
	stamp := r16Stamp(2)
	stamp.PosePublishSerial = 4
	reframed, err := original.Reframe(stamp)
	if err != nil {
		t.Fatal(err)
	}
	if !original.PublishedAt(1, 1) || original.PublishedAt(2, 4) || !reframed.PublishedAt(2, 4) || reframed.PublishedAt(1, 4) || reframed.PublishedAt(2, 1) {
		t.Fatal("发布头没有独立匹配两个序号，或重封改写了旧头")
	}

	// Prepare 创建的正文仍由 Reframe 共享，直接查看缓存可避免测试自己触发摘要。
	if reframed.body != original.body || original.body.bodyKey.Load() != nil {
		t.Fatal("重封没有共享原正文，或读取发布头提前计算了摘要")
	}
	before, err := original.NodeWorld(0)
	if err != nil || before[9] != 50 {
		t.Fatal("旧结果未保留实际采样矩阵", before, err)
	}
	after, err := reframed.NodeWorld(0)
	if err != nil || after != before {
		t.Fatal("重封结果的采样矩阵发生变化", after, err)
	}
}
