package mdx

// bindNativeTrack 保留源keys；全局轨道的编译时间减首键，local窗口采用78A090一次源扫描。
func bindNativeTrack(track *Track, sequences []Sequence, modelBound ...bool) {
	if track == nil {
		return
	}
	explicitModel := len(modelBound) != 0 && modelBound[0]
	// 独立采样可升级为Model编译资格；Model已绑定后，独立入口不能恢复源键。
	if track.nativeBound && (!explicitModel || track.nativeModelBound) {
		return
	}
	track.nativeBound = true
	track.nativeModelBound = explicitModel
	track.nativeWindows = nil
	track.nativeKeys = nil
	if explicitModel {
		sequences = sequences[:len(sequences)&255]
		if len(sequences) == 0 {
			track.nativeWindows = []TrackWindow{}
			track.nativeKeys = []TrackKey{}
			return
		}
	}
	track.nativeWindows = BuildTrackWindows(track, sequences)
	if track.GlobalSequence >= 0 {
		track.nativeKeys = append([]TrackKey(nil), track.Keys...)
		if len(track.nativeKeys) != 0 {
			origin := track.nativeKeys[0].Frame
			for i := range track.nativeKeys {
				track.nativeKeys[i].Frame -= origin
			}
		}
	}
}

func (m *Model) bindNativeTrackWindows() {
	if m.nativeTracksBound {
		return
	}
	m.nativeTracksBound = true
	bind := func(track *Track) { bindNativeTrack(track, m.Sequences, true) }
	for _, node := range m.Nodes {
		bind(node.Translation)
		bind(node.Rotation)
		bind(node.Scaling)
	}
	for _, material := range m.Materials {
		for _, layer := range material.Layers {
			bind(layer.AlphaTrack)
			bind(layer.TextureTrack)
		}
	}
	for _, animation := range m.GeosetAnimations {
		bind(animation.AlphaTrack)
		bind(animation.ColorTrack)
	}
	for _, animation := range m.TextureAnimations {
		bind(animation.Translation)
		bind(animation.Rotation)
		bind(animation.Scaling)
	}
	for _, light := range m.Lights {
		for _, track := range light.Tracks() {
			bind(track)
		}
	}
	for _, emitter := range m.ParticleEmitters2 {
		for _, track := range emitter.tracks() {
			bind(track)
		}
	}
	for _, emitter := range m.ParticleEmitters {
		for _, track := range emitter.tracks() {
			bind(track)
		}
	}
	for _, emitter := range m.RibbonEmitters {
		for _, track := range emitter.tracks() {
			bind(track)
		}
	}
	for _, attachment := range m.Attachments {
		bind(attachment.VisibilityTrack)
	}
}

// 编译计数与当前窗口命中数分开；源键保留，Model零SEQS不把它们冒成已发布轨道。
func nativeCompiledKeyCount(track *Track) int {
	if track == nil {
		return 0
	}
	if track.nativeBound {
		if track.GlobalSequence >= 0 {
			return len(track.nativeKeys)
		}
		if len(track.nativeWindows) == 0 {
			return 0
		}
	}
	return len(track.Keys)
}

// nativeKeyPair 对齐789EB0/77A830：循环尾接首、全局周期外的下一键保留，比例不钳位。
// 未绑定的独立轨道仅按调用姿态建立一个窗口，供没有Model上下文的兼容API使用。
func (track *Track) nativeKeyPair(pose PreviewPose, globals []uint32) (a, b *TrackKey, ratio float64) {
	if track == nil || len(track.Keys) == 0 {
		return nil, nil, 0
	}
	keys := track.Keys
	window := TrackWindow{Count: len(keys)}
	frame, period := pose.Frame, pose.End-pose.Start
	if track.GlobalSequence >= 0 {
		if int64(track.GlobalSequence) >= int64(len(globals)) {
			return nil, nil, 0
		}
		if !track.nativeBound {
			bindNativeTrack(track, nil)
		}
		keys = track.nativeKeys
		window.Count = len(keys)
		period, frame = int64(globals[track.GlobalSequence]), 0
		if period > 0 {
			frame = int64(pose.Elapsed % uint32(period))
		}
	} else if track.nativeBound {
		index := max(0, pose.Sequence)
		if index >= len(track.nativeWindows) {
			return nil, nil, 0
		}
		window = track.nativeWindows[index]
	} else if pose.Sequence >= 0 {
		window = BuildTrackWindows(track, []Sequence{{Start: uint32(pose.Start), End: uint32(pose.End)}})[0]
	}
	if window.Count == 0 {
		return nil, nil, 0
	}
	first, end := window.First, window.First+window.Count
	if window.Count == 1 {
		return &keys[first], &keys[first], 0
	}
	low, high := first, end
	for low < high {
		mid := low + (high-low)/2
		if int64(keys[mid].Frame) <= frame {
			low = mid + 1
		} else {
			high = mid
		}
	}
	left := max(first, low-1)
	// 原实现先记录delta，再在首键之前改为尾键；不能改成frame-lastFrame。
	delta := frame - int64(keys[left].Frame)
	if left == first && int64(keys[left].Frame) > frame {
		left = end - 1
	}
	right := left + 1
	if right == end {
		right = first
	}
	denominator := int64(keys[right].Frame) - int64(keys[left].Frame)
	if denominator < 0 {
		denominator += period
	}
	if denominator != 0 {
		ratio = float64(delta) / float64(denominator)
	}
	return &keys[left], &keys[right], ratio
}
