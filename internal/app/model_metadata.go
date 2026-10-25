package app

import (
	"errors"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func modelPlaybackDefinition(model render.ModelAsset) (playbackDefinition, uint32, error) {
	if model.Definition != nil {
		info := model.Definition.Info()
		return playbackDefinition{model.Definition.Sequences(), info.DefaultSequence}, info.SequenceCount, nil
	}
	if model.PRE2 != nil {
		info := model.PRE2.Info()
		return playbackDefinition{model.PRE2.Sequences(), info.DefaultSequence}, info.SequenceCount, nil
	}
	return playbackDefinition{}, 0, errors.New("模型没有完整主网格或PRE2定义")
}

func modelSequences(model render.ModelAsset) []mdx.ClassicSequenceInfo {
	d, _, _ := modelPlaybackDefinition(model)
	return d.sequences
}
