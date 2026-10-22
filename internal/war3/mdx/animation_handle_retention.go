package mdx

import "fmt"

// NativeAnimationHandleRetained 对成功读取/视觉注册的源模型派生原778500资格。
// 句柄保留不等于可绘制、播放序列可用或依赖资源已加载；这些由各真实消费者判断。
func NativeAnimationHandleRetained(model *Model) (bool, error) {
	if model == nil {
		return false, fmt.Errorf("原HANIM资格：模型为空")
	}
	for _, source := range []struct {
		name string
		err  error
	}{{"视觉节点", model.nodeParseError}, {"PRE2", model.particleError}, {"LITE", model.lightError}, {"TXAN", model.textureAnimationError}, {"PREM", model.LegacyEffectError("PREM")}, {"RIBB", model.LegacyEffectError("RIBB")}, {"ATCH", model.LegacyEffectError("ATCH")}} {
		if source.err != nil {
			return false, fmt.Errorf("原HANIM资格：%s来源不可编译：%w", source.name, source.err)
		}
	}
	for index, node := range model.Nodes {
		if !visualNodeKind(node.Kind) || node.ObjectID != int32(index) || node.ParentID < -1 || int64(node.ParentID) >= int64(len(model.Nodes)) {
			return false, fmt.Errorf("原HANIM资格：视觉槽%d未按原类别/ID/父引用发布", index)
		}
	}
	checkTypedNode := func(kind string, index int) error {
		if index < 0 || index >= len(model.Nodes) || model.Nodes[index].Kind != kind {
			return fmt.Errorf("原HANIM资格：%s来源的节点%d未成功发布", kind, index)
		}
		return nil
	}
	for _, light := range model.Lights {
		if err := checkTypedNode("LITE", light.NodeIndex); err != nil {
			return false, err
		}
	}
	for _, attachment := range model.Attachments {
		if err := checkTypedNode("ATCH", attachment.NodeIndex); err != nil {
			return false, err
		}
	}
	for _, emitter := range model.ParticleEmitters {
		if err := checkTypedNode("PREM", emitter.NodeIndex); err != nil {
			return false, err
		}
	}
	for _, emitter := range model.ParticleEmitters2 {
		if err := checkTypedNode("PRE2", emitter.NodeIndex); err != nil {
			return false, err
		}
	}
	for _, ribbon := range model.RibbonEmitters {
		if err := checkTypedNode("RIBB", ribbon.NodeIndex); err != nil {
			return false, err
		}
	}
	retained := len(model.Lights)+len(model.Attachments)+len(model.ParticleEmitters)+len(model.ParticleEmitters2)+len(model.RibbonEmitters) != 0
	compiledSequences := len(model.Sequences) & 255
	compiledGlobals := len(model.GlobalSequences) & 255
	checkTrack := func(label string, track *Track, dimensions int, integer bool) error {
		if track == nil || len(track.Keys) == 0 {
			return nil
		}
		if track.Dimensions != dimensions || track.Integer != integer || track.Interpolation > 3 || track.GlobalSequence < -1 {
			return fmt.Errorf("原HANIM资格：%s轨道布局无效", label)
		}
		// 原producer没有编译SEQS时不发布键；有键却当前窗口无命中仍保compiled count。
		if compiledSequences == 0 {
			return nil
		}
		if track.GlobalSequence >= int32(compiledGlobals) {
			return fmt.Errorf("原HANIM资格：%s全局序列%d超出原编译数量%d", label, track.GlobalSequence, compiledGlobals)
		}
		retained = true
		return nil
	}
	for _, animation := range model.GeosetAnimations {
		if err := checkTrack("KGAO", animation.AlphaTrack, 1, false); err != nil {
			return false, err
		}
		if err := checkTrack("KGAC", animation.ColorTrack, 3, false); err != nil {
			return false, err
		}
	}
	for _, animation := range model.TextureAnimations {
		if animation.err != nil {
			return false, fmt.Errorf("原HANIM资格：TXAN来源不可编译：%w", animation.err)
		}
		for _, property := range []struct {
			name       string
			track      *Track
			dimensions int
		}{{"KTAT", animation.Translation, 3}, {"KTAR", animation.Rotation, 4}, {"KTAS", animation.Scaling, 3}} {
			if err := checkTrack(property.name, property.track, property.dimensions, false); err != nil {
				return false, err
			}
		}
	}
	for _, node := range model.Nodes {
		if node.Kind != "BONE" && node.Kind != "HELP" && node.Kind != "CLID" {
			continue
		}
		// 原775D10把DNI/公告板低7bit映入compiled byte177低6bit；CameraAnchored单独不保留。
		if node.Flags&0x7f != 0 {
			retained = true
		}
		for _, property := range []struct {
			name       string
			track      *Track
			dimensions int
		}{{"KGTR", node.Translation, 3}, {"KGRT", node.Rotation, 4}, {"KGSC", node.Scaling, 3}} {
			if err := checkTrack(property.name, property.track, property.dimensions, false); err != nil {
				return false, err
			}
		}
	}
	for _, camera := range model.Cameras {
		for _, property := range []struct {
			name       string
			track      *Track
			dimensions int
		}{{"KCTR", camera.Translation, 3}, {"KCRL", camera.Rotation, 1}, {"KTTR", camera.TargetTranslation, 3}, {"KCVS", camera.Visibility, 1}} {
			if err := checkTrack(property.name, property.track, property.dimensions, false); err != nil {
				return false, err
			}
		}
	}
	for _, material := range model.Materials {
		for _, layer := range material.Layers {
			if err := checkTrack("KMTA", layer.AlphaTrack, 1, false); err != nil {
				return false, err
			}
			if err := checkTrack("KMTF", layer.TextureTrack, 1, true); err != nil {
				return false, err
			}
		}
	}
	return retained, nil
}
