package cliff

// ScheduleIdle 判定以 camera/policy 做下一笔维护时是否只剩 tick/Order 与矩形内 LastUse 记账：
// 无 build/destroy/cache/驻留变化、无待消费的作者高度来源、寻路或 tile 查询位、scope 未变。
// 条件逐项对应 prepareSchedule 的分支；为真时调用方可不发起这笔维护。
// V3 政策：空闲时不推进 tick，非活动淘汰的 200 帧计时只随真实维护前进。
func (s *State) ScheduleIdle(camera ScheduleCamera, policy SchedulePolicy) bool {
	if !s.Scheduled() {
		return false
	}
	r := s.schedule
	scope, e := ScheduleScopeKey(camera, policy)
	if e != nil || scope != r.scope || policy.BootstrapKey != r.bootstrap {
		return false
	}
	if len(r.heightSources) != 0 || r.visible != r.required || r.tileQuery.LastConsumedCount != 0 {
		return false
	}
	for _, id := range s.layout.ColdChunkOrder() {
		v := pageGet(r.chunks, uint32(id))
		inside := scheduleRect(v.StoredBounds, camera.Rect)
		resident := inside && scheduleFrustum(v.StoredBounds, camera)
		if inside && v.Flags&2 == 0 || resident != (v.Flags&1 != 0) || v.CachePresent != resident {
			return false
		}
		if !inside && policy.EvictInactiveEnabled && uint32(r.tick-v.LastUse) > 200 && v.Flags&2 != 0 {
			return false
		}
		if v.Dirty&8 != 0 || policy.EditorPathingEnabled && v.Dirty&0x0100 != 0 {
			return false
		}
		if resident && (v.Dirty&0x80f7 != 0 || v.CacheKey != scheduleCacheKey(s, id)) {
			return false
		}
	}
	return true
}

// PathingPending 报告是否还有物理寻路块（0x0100）待真实维护消费。
// 分笔维护按信用把余块留到下一笔，期间Doc寻路仍是旧派生；保存序列化wpm前须做到为假。
func (s *State) PathingPending() bool {
	if !s.Scheduled() {
		return false
	}
	for _, id := range s.layout.ColdChunkOrder() {
		if pageGet(s.schedule.chunks, uint32(id)).Dirty&0x0100 != 0 {
			return true
		}
	}
	return false
}
