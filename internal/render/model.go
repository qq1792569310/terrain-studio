package render

import (
	"fmt"
	"strings"

	"terrainstudiokaijuv3/internal/war3/mdx"

	"kaijuengine.com/rendering"
)

type modelGPU struct {
	geometry    rendering.SceneResourceRef
	box         bounds
	definition  *mdx.ClassicDefinition
	pre2        *mdx.PRE2Definition
	ribbon      *mdx.RibbonDefinition
	attachments *mdx.AttachmentDefinition
	prem        *mdx.PREMDefinition
	data        mdx.ClassicGeometry
	geosets     []classicGeometryGPU
}
type objectGPU struct {
	object     Object
	box        bounds
	shade      [3]byte
	sampler    *mdx.ClassicSampler
	token      uint32
	geoTokens  []uint32
	descTokens []uint32
}

func validateModelNodeDomain(a ModelAsset) error {
	if a.NodeDomain != mdx.ClassicNodeLegacy && a.NodeDomain != mdx.ClassicNodeGameArithmetic {
		return fmt.Errorf("%w：未知模型节点算术域", ErrInvalidInput)
	}
	if a.Definition != nil && a.Definition.Info().NodeDomain != a.NodeDomain {
		return fmt.Errorf("%w：模型逻辑来源与节点定义域不同", ErrConflict)
	}
	return nil
}

// 附件仅接受共享节点根的Game定义；缺失路径的失败边无需伪造子绑定。
func validateAttachmentAsset(a ModelAsset) error {
	if a.Attachments == nil {
		if len(a.AttachmentModels) != 0 {
			return fmt.Errorf("%w：没有附件定义却带子模型绑定", ErrInvalidInput)
		}
		return nil
	}
	if a.NodeDomain != mdx.ClassicNodeGameArithmetic || a.NodePose == nil {
		return fmt.Errorf("%w：附件缺少Game共同节点姿态", ErrConflict)
	}
	info, pose := a.Attachments.Info(), a.NodePose.Info()
	if info.SlotCount == 0 || info.SourceSHA != pose.SourceSHA || info.Format != pose.Format || info.Target != pose.Target {
		return fmt.Errorf("%w：附件定义与节点源或目标不同", ErrConflict)
	}
	matchPose := func(node *mdx.NodePoseDefinition) bool {
		if node == nil {
			return false
		}
		v := node.Info()
		return v.Key == pose.Key && v.SourceSHA == pose.SourceSHA && v.Format == pose.Format && v.Target == pose.Target
	}
	if !matchPose(a.Attachments.NodePoseDefinition()) {
		return fmt.Errorf("%w：附件节点计划不同", ErrConflict)
	}
	if a.Definition != nil {
		v := a.Definition.Info()
		if v.SourceSHA != info.SourceSHA || v.Format != info.Format || v.Target != info.Target || !matchPose(a.Definition.NodePoseDefinition()) {
			return fmt.Errorf("%w：附件与主网格不是同源共同姿态", ErrConflict)
		}
	}
	if a.PRE2 != nil {
		v := a.PRE2.Info()
		if v.SourceSHA != info.SourceSHA || v.Format != info.Format || v.Target != info.Target || !matchPose(a.PRE2.NodePoseDefinition()) {
			return fmt.Errorf("%w：附件与PRE2不是同源共同姿态", ErrConflict)
		}
	}
	if a.Ribbon != nil {
		v := a.Ribbon.Info()
		if v.SourceSHA != info.SourceSHA || v.Format != info.Format || v.Target != info.Target || !matchPose(a.Ribbon.NodePoseDefinition()) {
			return fmt.Errorf("%w：附件与RIBB不是同源共同姿态", ErrConflict)
		}
	}
	slots := a.Attachments.Slots()
	if uint64(len(slots)) != uint64(info.SlotCount) {
		return fmt.Errorf("%w：附件源槽数量不同", ErrConflict)
	}
	for i, slot := range slots {
		if slot.Ordinal != uint32(i) {
			return fmt.Errorf("%w：附件源槽不按原序排列", ErrConflict)
		}
	}
	for i, binding := range a.AttachmentModels {
		if binding.Asset == (AssetKey{}) || binding.SourceKey == (LogicalSourceKey{}) || int(binding.SourceOrdinal) >= len(slots) || strings.TrimSpace(slots[binding.SourceOrdinal].Path) == "" || i > 0 && a.AttachmentModels[i-1].SourceOrdinal >= binding.SourceOrdinal {
			return fmt.Errorf("%w：附件子模型绑定为空、重复、错序或引用空槽", ErrInvalidInput)
		}
	}
	return nil
}

func validateModel(m ModelAsset, textures map[AssetKey]rendering.SceneResourceRef) (bounds, error) {
	var b bounds
	if err := validateModelNodeDomain(m); err != nil {
		return b, err
	}
	if err := validateAttachmentAsset(m); err != nil {
		return b, err
	}
	// 局部灯只借同源共同节点根采样，不能挂到别的姿态计划上。
	if m.Lights != nil && (m.NodePose == nil || m.Lights.NodePoseDefinition() == nil || m.Lights.NodePoseDefinition().Info().Key != m.NodePose.Info().Key) {
		return b, fmt.Errorf("%w：局部灯与模型共同节点计划不同", ErrConflict)
	}
	if err := validatePREMAsset(m); err != nil {
		return b, err
	}
	if m.Key == (AssetKey{}) || m.SourceKey == (LogicalSourceKey{}) || (m.Definition == nil || m.Definition.Info().GeosetCount == 0) && (m.PRE2 == nil || m.PRE2.Info().EmitterCount == 0) && (m.Ribbon == nil || m.Ribbon.Info().EmitterCount == 0) && (m.Attachments == nil || m.Attachments.Info().SlotCount == 0) && (m.PREM == nil || m.PREM.Info().EmitterCount == 0) && (m.NodeDomain != mdx.ClassicNodeGameArithmetic || (m.Events == nil || m.Events.Info().VisualCount == 0) && (m.Lights == nil || m.Lights.Info().LightCount == 0)) {
		return b, fmt.Errorf("%w：模型没有主网格、PRE2、RIBB、附件、PREM、可视EVTS或局部灯消费者", ErrInvalidInput)
	}
	if err := validateRibbonAsset(m); err != nil {
		return b, err
	}
	if m.Definition != nil && m.PRE2 != nil && (m.Definition.Info().SourceSHA != m.PRE2.Info().SourceSHA || m.Definition.Info().Target != m.PRE2.Info().Target) {
		return b, fmt.Errorf("%w：主网格与PRE2不是同源同目标定义", ErrConflict)
	}
	if m.PRE2 != nil && m.RuntimeSourceKey == (LogicalSourceKey{}) {
		return b, fmt.Errorf("%w：PRE2缺少受信runtime来源身份", ErrInvalidInput)
	}
	for _, binding := range m.Textures {
		if binding.SourceKey == (LogicalSourceKey{}) || binding.NativeSamplerFlags > 63 {
			return b, fmt.Errorf("%w：模型纹理来源或采样标志", ErrInvalidInput)
		}
		if _, ok := textures[binding.Texture]; !ok {
			return b, fmt.Errorf("%w：模型纹理未登记", ErrInvalidInput)
		}
	}
	if m.Definition == nil {
		b.add([3]float32{})
		return b, nil
	}
	for _, g := range modelGeometry(m).Geosets {
		for i := 0; i+2 < len(g.Vertices); i += 3 {
			b.add([3]float32{g.Vertices[i], g.Vertices[i+2], g.Vertices[i+1]})
		}
	}
	return b, nil
}

func validateObject(o Object, models map[AssetKey]*modelGPU) (*objectGPU, error) {
	if o.ID.Generation == 0 {
		return nil, fmt.Errorf("%w：对象代为零", ErrInvalidInput)
	}
	for _, v := range o.World {
		if !finite(v) {
			return nil, fmt.Errorf("%w：对象矩阵非有限", ErrInvalidInput)
		}
	}
	if o.World[3] != 0 || o.World[7] != 0 || o.World[11] != 0 || o.World[15] != 1 {
		return nil, fmt.Errorf("%w：对象矩阵必须仿射", ErrInvalidInput)
	}
	for _, v := range o.Appearance.EffectiveScale {
		if !finite(v) {
			return nil, fmt.Errorf("%w：对象有效缩放", ErrInvalidInput)
		}
	}
	var b bounds
	if o.ShadowOnly {
		if o.ShadowMask == (AssetKey{}) {
			return nil, fmt.Errorf("%w：仅影子对象缺少固定贡献", ErrInvalidInput)
		}
		b.add([3]float32{o.World[12], o.World[13], o.World[14]})
	} else {
		if o.ModelSourceKey == (LogicalSourceKey{}) {
			return nil, fmt.Errorf("%w：可画对象没有逻辑模型来源", ErrInvalidInput)
		}
		m, ok := models[o.Asset]
		if !ok {
			return nil, fmt.Errorf("%w：对象引用未驻留模型", ErrUnsupported)
		}
		b = m.box.world(o.World)
	}
	for i := 0; i < 3; i++ {
		if !finite(b.min[i]) || !finite(b.max[i]) {
			return nil, fmt.Errorf("%w：对象包围越界", ErrInvalidInput)
		}
	}
	return &objectGPU{object: o, box: b}, nil
}

func planObjects(delta ChangeSet, current map[ObjectID]*objectGPU, slots map[uint32]ObjectID, models map[AssetKey]*modelGPU) (map[ObjectID]*objectGPU, error) {
	changes := make(map[ObjectID]*objectGPU, len(delta.Upsert)+len(delta.Remove))
	for _, id := range delta.Remove {
		if _, ok := changes[id]; ok {
			return nil, fmt.Errorf("%w：重复移除ID", ErrInvalidInput)
		}
		if _, ok := current[id]; !ok {
			return nil, fmt.Errorf("%w：移除对象不存在或代已改变", ErrConflict)
		}
		changes[id] = nil
	}
	newSlots := make(map[uint32]bool, len(delta.Upsert))
	for _, o := range delta.Upsert {
		if _, ok := changes[o.ID]; ok || newSlots[o.ID.Slot] {
			return nil, fmt.Errorf("%w：重复或交叉对象ID", ErrInvalidInput)
		}
		newSlots[o.ID.Slot] = true
		if id, ok := slots[o.ID.Slot]; ok && id != o.ID {
			if v, removed := changes[id]; !removed || v != nil {
				return nil, fmt.Errorf("%w：对象slot仍被另一代占用", ErrConflict)
			}
		}
		v, err := validateObject(o, models)
		if err != nil {
			return nil, err
		}
		changes[o.ID] = v
	}
	for _, u := range delta.Updated {
		if u.Before.ID != u.After.ID {
			return nil, fmt.Errorf("%w：Updated不能改变稳定身份", ErrUnsupported)
		}
		const known = ObjectChangePosition | ObjectChangeRotation | ObjectChangeScale | ObjectChangeDefinition
		if u.ChangeMask&^known != 0 {
			return nil, fmt.Errorf("%w：未知对象变更位", ErrInvalidInput)
		}
		definition := u.Before.Asset != u.After.Asset || u.Before.ModelSourceKey != u.After.ModelSourceKey || u.Before.ShadowOnly != u.After.ShadowOnly || u.Before.ShadowMask != u.After.ShadowMask
		if definition && u.ChangeMask&ObjectChangeDefinition == 0 {
			return nil, fmt.Errorf("%w：Updated定义变化缺少作者事件位", ErrUnsupported)
		}
		shadow := u.Before.ShadowMask != (AssetKey{}) || u.After.ShadowMask != (AssetKey{})
		position := u.Before.World[12] != u.After.World[12] || u.Before.World[13] != u.After.World[13] || u.Before.World[14] != u.After.World[14]
		if shadow && position && u.ChangeMask&ObjectChangePosition == 0 {
			return nil, fmt.Errorf("%w：固定影子位置变化缺少作者事件位", ErrInvalidInput)
		}
		if _, ok := changes[u.Before.ID]; ok || newSlots[u.Before.ID.Slot] {
			return nil, fmt.Errorf("%w：Updated与增删冲突或重复", ErrInvalidInput)
		}
		old, ok := current[u.Before.ID]
		if !ok || old.object != u.Before {
			return nil, fmt.Errorf("%w：Updated旧正文或代不匹配", ErrConflict)
		}
		v, err := validateObject(u.After, models)
		if err != nil {
			return nil, err
		}
		changes[u.After.ID] = v
		newSlots[u.After.ID.Slot] = true
	}
	return changes, nil
}
