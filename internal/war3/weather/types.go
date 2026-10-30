// Package weather消费显式原生天气调用和宿主秒差，不持有时钟或资源所有权。
package weather

import (
	"errors"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

var ErrInput = errors.New("原生天气输入无效")

type EffectID [4]byte
type RectNative [4]float32
type GridID uint32
type RegionHandle uint64
type EmitterID uint64
type Stamp struct {
	DocID                                        string
	Revision, TerrainOrder, Generation           uint64
	SimulationRevision, SampleSerial, InputOrder uint64
}
type HeightView interface {
	HeightAt(u, v uint32) (float32, error)
}
type Scope struct {
	Stamp        Stamp
	Bounds       RectNative
	NativeOrigin [2]float32
	MaxU, MaxV   uint32
	Heights      HeightView
}
type ProfileInfo struct {
	ProfileID                                uint64
	EffectID                                 EffectID
	Category                                 int32
	Definition                               gamedata.WeatherDefinition
	MaterialConfig, FilterMode, SamplerFlags uint32
	UseFog, Head, Tail                       bool
	Rows, Columns                            uint32
}
type Profile struct {
	info                ProfileInfo
	stages              [2]mdx.PRE2Stage
	angles              [2]float32
	latitude, longitude float32
}

func (p *Profile) Info() ProfileInfo {
	if p == nil {
		return ProfileInfo{}
	}
	return p.info
}

type CreationNeed struct {
	Grid   GridID
	Effect EffectID
}
type CreationBinding struct {
	Need        CreationNeed
	Profile     *Profile
	PrivateSeed uint32
}
type CallKind uint8

const (
	Add CallKind = iota + 1
	Enable
	Remove
)

type NativeCall struct {
	Kind    CallKind
	Rect    RectNative
	Effect  EffectID
	Handle  RegionHandle
	Enabled bool
}
type EmitterRef struct {
	Grid      GridID
	Emitter   EmitterID
	ProfileID uint64
}
type Diagnostic struct {
	Code   string
	Handle RegionHandle
	Grid   GridID
	Effect EffectID
}
type CallResult struct {
	Handle           RegionHandle
	Changed          bool
	Created, Retired []EmitterRef
	Diagnostics      []Diagnostic
}
type HostInput struct {
	ManagerGate     bool
	Presented       []GridID
	EmissionQuality float32
	Step            *float32
}
type HostResult struct {
	Stamp                    Stamp
	Changed, Stepped         bool
	EmitterCount, AliveCount uint64
}
type RebaseResult struct {
	Grids   []GridID
	Changed []EmitterRef
}
type SystemInfo struct {
	Stamp                                               Stamp
	ManagerCreated, ManagerGate                         bool
	Bounds                                              RectNative
	GridCount, GridQ0Count, GridQ1Count, PresentedCount uint32
	RegionCount, EmitterCount, AliveCount               uint64
	EmissionQuality                                     float32
}

// Particle保原32B字段顺序；Phase是寿命阶段，不是随机数或贴图帧。
type Particle struct {
	Position [3]float32
	Phase    uint32
	Velocity [3]float32
	Age      float32
}
type LiveParticle struct {
	Slot     uint32
	Particle Particle
}
type emitter struct {
	ref                                 EmitterRef
	profile                             *Profile
	references                          uint32
	flags                               uint32
	random                              randomState
	rate, carry, width, length, angular float32
	transform, published                [12]float32
	particles                           []Particle
	alive, free                         []uint32
}
type grid struct {
	rect           RectNative
	mean           float32
	u0, u1, v0, v1 uint32
	presented      bool
	emitters       []*emitter
}
type region struct {
	handle  RegionHandle
	effect  EffectID
	rect    RectNative
	grids   []GridID
	enabled bool
}

// System只由同Doc逻辑owner修改；Clone才是完整暖态，绘制快照不能反建本体。
type System struct {
	scope                 Scope
	stamp                 Stamp
	closed, manager, gate bool
	n0, n1                uint32
	grids                 []grid
	uColumns, vRows       [][]uint32
	regions               []region
	presented             []GridID
	quality               float32
	emptyRandom           randomState
	nextRegion            RegionHandle
	nextEmitter           EmitterID
}
type EmitterView struct {
	ref       EmitterRef
	profile   *Profile
	flags     uint32
	transform [12]float32
	angular   float32
	live      []LiveParticle
}

func (e EmitterView) Ref() EmitterRef         { return e.ref }
func (e EmitterView) Profile() *Profile       { return e.profile }
func (e EmitterView) Flags() uint32           { return e.flags }
func (e EmitterView) Transform() [12]float32  { return e.transform }
func (e EmitterView) Angular() float32        { return e.angular }
func (e EmitterView) LiveCount() int          { return len(e.live) }
func (e EmitterView) Live(i int) LiveParticle { return e.live[i] }

type RenderSnapshot struct {
	info      SystemInfo
	presented []GridID
	emitters  []EmitterView
}

func (s *RenderSnapshot) Info() SystemInfo {
	if s == nil {
		return SystemInfo{}
	}
	return s.info
}
func (s *RenderSnapshot) EmitterCount() int {
	if s == nil {
		return 0
	}
	return len(s.emitters)
}
func (s *RenderSnapshot) Emitter(i int) EmitterView { return s.emitters[i] }
func (s *RenderSnapshot) PresentedCount() int {
	if s == nil {
		return 0
	}
	return len(s.presented)
}
func (s *RenderSnapshot) Presented(i int) GridID { return s.presented[i] }

type GeometryInput struct {
	ViewRevision, ViewEpoch, CameraRevision uint64
	WorldToNativeView                       [12]float32
}
type Vertex struct {
	Position, Normal [3]float32
	PackedARGB       uint32
	UV               [2]float32
}
type Quad struct{ Vertices [4]Vertex }
type DrawRun struct {
	Ref                  EmitterRef
	FirstQuad, QuadCount uint64
}
type Geometry struct {
	Stamp Stamp
	Input GeometryInput
	Quads []Quad
	Runs  []DrawRun
}
