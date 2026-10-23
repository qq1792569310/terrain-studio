package render

import (
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/blight"
)

type BlightTextureOutcome uint8

const (
	BlightOrdinary           BlightTextureOutcome = 1
	BlightNativeNullFallback BlightTextureOutcome = 2
)

type BlightSamplingImplementation uint8

const BlightFragmentImplicitBiasV1 BlightSamplingImplementation = 1

type BlightProfile struct {
	Ground            GroundProfile
	LODBiasBits       uint32
	Implementation    BlightSamplingImplementation
	FragmentShaderSHA AssetKey
}

type BlightTextureBinding struct {
	Texture            AssetKey
	SourceKey          LogicalSourceKey
	NativeSamplerFlags uint32
}

type BlightSource struct {
	Definition *blight.Definition
	State      *blight.State
	Texture    BlightTextureBinding
	Outcome    BlightTextureOutcome
	Extended   bool
	Profile    BlightProfile
}

// 统计是本次逻辑声明与局部工作，不代表heap、显存或旧flight峰值。
type BlightUpdateStats struct {
	ChangedChunks, RemovedChunks, GeometryCreated, GeometryReused, GeometryRetired uint64
	CopiedBytes, ExportBytes, InstanceBytes                                        uint64
}

type BlightFrameStats struct {
	Prepared, ShowBlight        bool
	Draws, Quads, InstanceBytes uint64
}

type blightChunkGPU struct {
	index    int
	key      AssetKey
	geometry rendering.SceneResourceRef
	count    uint32
	box      bounds
}

type blightData struct {
	source        BlightSource
	chunks        []*blightChunkGPU
	instanceBytes uint64
	lastUpdate    BlightUpdateStats
}

type blightPatch struct {
	next   *blight.State
	chunks map[int]*blightChunkGPU
	retire []rendering.SceneResourceRef
	stats  BlightUpdateStats
}
