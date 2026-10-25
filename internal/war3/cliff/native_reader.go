package cliff

import "terrainstudiokaijuv3/internal/war3/water"

type nativeReadFault struct{ cause error }

func guardNativeRead[T any](run func() (T, error)) (value T, err error) {
	defer func() {
		if p := recover(); p != nil {
			if f, ok := p.(nativeReadFault); ok {
				var zero T
				value = zero
				err = f.cause
			} else {
				panic(p)
			}
		}
	}()
	return run()
}
func snapshotPoint(s GroundSnapshot, id PointID) [7]byte {
	p, e := s.View.Point(uint32(id))
	if e != nil {
		panic(nativeReadFault{e})
	}
	return p
}
func snapshotFields(s GroundSnapshot, id PointID, mask [7]byte) [7]byte {
	p, e := s.View.Project(uint32(id), mask)
	if e != nil {
		panic(nativeReadFault{e})
	}
	return p
}
func (s *State) NativePoints() *water.NativePointView {
	if s == nil {
		return nil
	}
	return s.native
}
func snapshotBefore(s *State, in UpdateInput, id PointID) ([7]byte, error) {
	if s.native != nil {
		return s.native.AuthorPoint(uint32(id))
	}
	return in.Before.View.Points[id], nil
}
func snapshotAfter(in UpdateInput, id PointID) ([7]byte, error) {
	return in.Before.View.Point(uint32(id))
}
func snapshotOverlayCount(in UpdateInput) bool {
	return in.Before.View.Native != nil && len(in.Before.View.Patch) == 0 || len(in.Before.View.Patch) == len(in.Changes)
}

func PlanSelection(in SelectionInput) (*SelectionPlan, error) {
	return guardNativeRead(func() (*SelectionPlan, error) { return planSelectionNative(in) })
}

func PlanLogicalSelection(in SelectionInput) (*SelectionPlan, error) {
	return guardNativeRead(func() (*SelectionPlan, error) { return planLogicalSelectionNative(in) })
}

func BindTopology(before *State, in TopologyBindInput) (*State, error) {
	return guardNativeRead(func() (*State, error) { return bindTopologyNative(before, in) })
}

func PrepareTopology(before *State, in TopologyInput) (*TopologyPlan, error) {
	return guardNativeRead(func() (*TopologyPlan, error) { return prepareTopologyNative(before, in) })
}

func PointNormal(l *GridLayout, s GroundSnapshot, id PointID) (Vec3, error) {
	return guardNativeRead(func() (Vec3, error) { return pointNormalNative(l, s, id) })
}

func CompileSurface(in SurfaceInput) (*State, error) {
	return guardNativeRead(func() (*State, error) { return compileSurfaceNative(in) })
}

func CompileCold(in ColdInput) (*State, error) {
	return guardNativeRead(func() (*State, error) { return compileColdNative(in) })
}

func CompileLogicalCold(in ColdInput) (*State, error) {
	return guardNativeRead(func() (*State, error) { return compileLogicalColdNative(in) })
}

func HeightUpdate(old *State, in UpdateInput) (HeightPatch, error) {
	return guardNativeRead(func() (HeightPatch, error) { return heightUpdateNative(old, in) })
}

func PrepareSchedule(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits) (SchedulePatch, error) {
	return guardNativeRead(func() (SchedulePatch, error) { return prepareScheduleNative(before, in, snapshot, limits) })
}

func PlanTopologyCatalog(in TopologyCatalogInput) (*TopologyCatalogPlan, error) {
	return guardNativeRead(func() (*TopologyCatalogPlan, error) { return planTopologyCatalogNative(in) })
}
