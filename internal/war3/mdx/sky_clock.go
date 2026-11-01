package mdx

// DNCStandFrame按DNC同一日时节律求序列帧：Sky槽与DNC两槽注册同一标量回调6F36EA90
// （work37 docs/334 §3），故天空沿dncPhaseMS＋77BA30同一写帧式，不另造时钟。
// 不发通知，也不改任何DNC状态；sequence应为模型的Stand默认序列。
func DNCStandFrame(sequence ClassicSequenceInfo, hour float32, config DNCCompileConfig) int32 {
	slot := dncClockSlot{frame: sequence.Start, state: 0x3f800000}
	dncSetClock(&slot, sequence, 1, dncPhaseMS(hour, config), nil, nil)
	return slot.frame
}
