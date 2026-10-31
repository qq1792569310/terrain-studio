package cliff

// 内段共享一次作者Next，许可只能从已验证前驱构造，普通作者/维护入口仍保严格门。
type authorBatchPermit struct {
	before Key
	next   GroundStamp
}
type AuthorBatch struct {
	current *State
	next    GroundStamp
	used    uint32
	limit   uint32
}

func BeginAuthorBatch(before *State, next GroundStamp) (*AuthorBatch, error) {
	if before == nil || !before.Scheduled() || next.DocumentID != before.stamp.DocumentID || next.SourceSHA != before.stamp.SourceSHA || next.Revision < before.stamp.Revision || next.Revision-before.stamp.Revision > 1 {
		return nil, fault(IdentityMismatch, "author-batch", "外层一次作者身份无效")
	}
	return &AuthorBatch{current: before, next: next, limit: 3}, nil
}

// 组合作者的五个真实叶共享一次Next，不改变旧Water三段许可。
func BeginCompositeAuthorBatch(before *State, next GroundStamp) (*AuthorBatch, error) {
	b, e := BeginAuthorBatch(before, next)
	if e == nil {
		b.limit = 5
	}
	return b, e
}
func validAuthorBatch(s *State, in UpdateInput) bool {
	return s != nil && in.batch != nil && in.batch.before == s.key && in.batch.next == in.Next
}
func (b *AuthorBatch) Prepare(in TopologyInput, order uint64) (*TopologyPlan, SchedulePatch, error) {
	return b.PrepareWithWorkspace(in, order, nil)
}

func (b *AuthorBatch) PrepareWithWorkspace(in TopologyInput, order uint64, check func(addedUpper, workspace uint64) error) (*TopologyPlan, SchedulePatch, error) {
	if b == nil || b.used >= b.limit || in.Next != b.next || in.Before.Stamp != b.current.stamp {
		return nil, SchedulePatch{}, fault(IdentityMismatch, "author-batch", "内段顺序或版本无效")
	}
	in.batch = &authorBatchPermit{b.current.key, b.next}
	p, sp, e := PrepareAuthorWithWorkspace(b.current, in, order, check)
	if e != nil {
		return nil, SchedulePatch{}, e
	}
	b.current = p.after
	b.used++
	return p, sp, nil
}
func (b *AuthorBatch) Current() *State {
	if b == nil {
		return nil
	}
	return b.current
}
func (b *AuthorBatch) RebindCurrent(s *State) error {
	if b == nil || s == nil || s.stamp != b.next || s.ScheduleInfo().Order != b.current.ScheduleInfo().Order {
		return fault(IdentityMismatch, "author-batch", "即时WPM后继不符")
	}
	b.current = s
	return nil
}
