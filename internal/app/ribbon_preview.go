package app

import (
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const ordinaryPreviewIntervalMS = 250

// 来源构建时只读一次发射器目录，节拍上限取最短正寿命的一半。
func ribbonPreviewInterval(definition *mdx.RibbonDefinition) uint32 {
	interval := float64(ordinaryPreviewIntervalMS)
	for _, emitter := range definition.Emitters() {
		if emitter.LifeSpan > 0 {
			interval = min(interval, float64(emitter.LifeSpan)*500)
		}
	}
	return max(1, uint32(interval))
}

func previewBucketChanged(id render.ObjectID, currentMS, previousMS, intervalMS uint32) bool {
	interval := uint64(intervalMS)
	phase := uint64(id.Slot%16) * interval / 16
	return (uint64(currentMS)+phase)/interval != (uint64(previousMS)+phase)/interval
}
