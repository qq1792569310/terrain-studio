// Package blight 实现v11既有荒芜子批；不授予新的作者编辑权限。
package blight

import "terrainstudiokaijuv3/internal/war3/cliff"

type Key [32]byte
type Error = cliff.Error
type ErrorCode = cliff.ErrorCode

const (
	InvalidInput      = cliff.InvalidInput
	IdentityMismatch  = cliff.IdentityMismatch
	UnsupportedDomain = cliff.UnsupportedDomain
	MissingResource   = cliff.MissingResource
	MalformedResource = cliff.MalformedResource
	CapacityExceeded  = cliff.CapacityExceeded
)

type DefinitionInput struct {
	ResourceKey    Key
	Extended       bool
	UVQualityCache uint8
}
type DefinitionInfo struct {
	Key, ResourceKey Key
	Extended         bool
	UVQualityCache   uint8
}
type Limits struct {
	MaxPoints, MaxQuads           uint64
	MaxOwnedBytes, MaxExportBytes uint64
}

// State保存完整账；Patch仅把ExportBytes收窄为本笔实际导出。
type Cost struct {
	OwnedBytes, ExportBytes            uint64
	QuadCount, VertexCount, IndexCount uint64
}
type ColdInput struct {
	Definition *Definition
	Ground     cliff.GroundSnapshot
	Surface    *cliff.State
	Limits     Limits
}
type StateInfo struct {
	Key, DefinitionKey, DerivedKey Key
	SurfaceKey, LayoutKey          cliff.Key
	GroundStamp                    cliff.GroundStamp
	Cost                           Cost
	ChunkCount                     uint64
}
type CellRecord struct {
	Cell               cliff.CellID
	LocalTileIndex     uint32
	RawMask, Variation uint8
	PackedUV           uint32
}
type Bounds struct{ Min, Max cliff.Vec3 }
type ChunkGeometry struct {
	Chunk              cliff.ChunkID
	Key, DefinitionKey Key
	HasGeometry        bool
	NativeClass        uint8
	Records            []CellRecord
	Position, Normal   []cliff.Vec3
	UV                 []cliff.Vec2
	Indices            []uint16
	Bounds             Bounds
}

// Before只同步借用；Surface必须是调用者刚执行的同笔真实R6产物。
type UpdateInput struct {
	Before  cliff.GroundSnapshot
	Changes []cliff.PointChange
	Surface cliff.HeightPatch
	Limits  Limits
}
type Patch struct {
	Next                                          *State
	NativeVisits, ReverseVisits, ConsideredChunks []cliff.ChunkID
	ChangedChunks, RemovedChunks                  []cliff.ChunkID
	ChangedCells                                  []cliff.CellID
	CopiedBytes                                   uint64
	Cost                                          Cost
}
