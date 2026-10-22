package mdx

// CompiledKeyCount返回原编译资格的键数，不能把当前动作空窗口与零编译轨道混为一谈。
func (track *Track) CompiledKeyCount() int {
	return nativeCompiledKeyCount(track)
}

// WindowKeyCount返回当前动作编译窗口的键数；已绑定源直接查询，不重新扫描作者键。
// 全局轨道返回已编译全局键数，不依赖local动作或周期；全局引用资格仍由调用方验证。
// 未绑定独立轨道沿兼容采样的单姿态窗口选择，不创建或替换Model的编译资格。
func (track *Track) WindowKeyCount(pose PreviewPose) int {
	if track == nil || len(track.Keys) == 0 {
		return 0
	}
	if track.nativeBound {
		if track.GlobalSequence >= 0 {
			return len(track.nativeKeys)
		}
		index := max(0, pose.Sequence)
		if index >= len(track.nativeWindows) {
			return 0
		}
		return track.nativeWindows[index].Count
	}
	if track.GlobalSequence >= 0 || pose.Sequence < 0 {
		return len(track.Keys)
	}
	return BuildTrackWindows(track, []Sequence{{Start: uint32(pose.Start), End: uint32(pose.End)}})[0].Count
}

// SampleTextureID沿原KMTF左键离散选择；缺轨道或当前窗口无键时保留调用方静态贴图。
func (track *Track) SampleTextureID(pose PreviewPose, globals []uint32, fallback int32) int32 {
	key, _, _ := track.keyPair(pose, globals)
	if key == nil {
		return fallback
	}
	return key.TextureID
}
