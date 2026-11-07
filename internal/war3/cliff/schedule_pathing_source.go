package cliff

import (
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 寻路来源只公开本次不可变作者读面，不携带调度目录或完整阶段身份。
type SchedulePathingSource interface {
	Layout() *GridLayout
	NativePoints() *water.NativePointView
	ProjectAuthorPoint(PointID, [7]byte) ([7]byte, error)
	RuntimeGroundCount() uint32
	RuntimeGround(uint32) (RuntimeGround, error)
	SpecialRuntime() *special.Definition
	AuthorKey() Key
	PaletteKey() Key
}

type SchedulePathingReadExecution struct {
	Chunk      ChunkID
	Deferrable bool
	Source     SchedulePathingSource
}

type SchedulePathingReadConsumer func(SchedulePathingReadExecution) (SchedulePathingResult, error)

// 批消费者以同一冻结来源同步完成全部块，按输入块序返回反馈，不得延期。
type SchedulePathingReadBatchConsumer func(SchedulePathingSource, []ChunkID) ([]SchedulePathingResult, error)

func PrepareScheduleMarkerReadConsumed(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits, consume ScheduleStageConsumer, readPathing SchedulePathingReadConsumer) (SchedulePatch, error) {
	return PrepareScheduleMarkerReadBatchConsumed(before, in, snapshot, limits, consume, readPathing, nil)
}

func PrepareScheduleMarkerReadBatchConsumed(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits, consume ScheduleStageConsumer, readPathing SchedulePathingReadConsumer, batch SchedulePathingReadBatchConsumer) (SchedulePatch, error) {
	return guardNativeRead(func() (SchedulePatch, error) {
		return prepareSchedule(before, in, snapshot, limits, consume, nil, readPathing, batch, consume == nil, true)
	})
}

// 值副本固定既有COW根；不保留仍在写入的调度页，也不借用活动State小头。
type schedulePathingSource struct {
	state State
}

func (s *schedulePathingSource) Layout() *GridLayout { return s.state.Layout() }

func (s *schedulePathingSource) NativePoints() *water.NativePointView {
	return s.state.NativePoints()
}

func (s *schedulePathingSource) ProjectAuthorPoint(id PointID, mask [7]byte) ([7]byte, error) {
	return s.state.ProjectAuthorPoint(id, mask)
}

func (s *schedulePathingSource) RuntimeGroundCount() uint32 { return s.state.RuntimeGroundCount() }

func (s *schedulePathingSource) RuntimeGround(index uint32) (RuntimeGround, error) {
	return s.state.RuntimeGround(index)
}

func (s *schedulePathingSource) SpecialRuntime() *special.Definition {
	return s.state.SpecialRuntime()
}

func (s *schedulePathingSource) AuthorKey() Key { return s.state.AuthorKey() }

func (s *schedulePathingSource) PaletteKey() Key { return s.state.PaletteKey() }
