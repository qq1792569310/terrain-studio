package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const attachmentResourceFeature = "附件资源未就绪"

// 只沿本次真实加载栈切循环边；成功兄弟仍进入同一个资源事务。
func (i *importer) attachmentModels(actual string, parent *Profile, definition *mdx.AttachmentDefinition, canonical *bytes.Buffer, unsupported *[]render.UnsupportedFeature) ([]render.AttachmentModelBinding, error) {
	name := normalizedResource(actual)
	for _, active := range i.attachmentLoadStack {
		if active == name {
			return nil, fmt.Errorf("附件循环：%s → %s", strings.Join(i.attachmentLoadStack, " → "), name)
		}
	}
	previous := i.attachmentLoadStack
	i.attachmentLoadStack = append(i.attachmentLoadStack, name)
	defer func() { i.attachmentLoadStack = previous }()
	n := uint64(definition.Info().SlotCount)
	workspace, err := modelMul(n, uint64(unsafe.Sizeof(mdx.AttachmentSlot{}))+uint64(unsafe.Sizeof(render.AttachmentModelBinding{})))
	if err != nil {
		return nil, err
	}
	if err = i.modelStage.add(workspace); err != nil {
		return nil, err
	}
	defer i.modelStage.release(workspace)
	var bindings []render.AttachmentModelBinding
	for _, slot := range definition.Slots() {
		if strings.TrimSpace(slot.Path) == "" {
			continue
		}
		profile := Profile{Path: slot.Path, DefinitionScale: 1, DefinitionRGB: [3]byte{255, 255, 255}, teamColorKnown: parent.teamColorKnown, teamColor: parent.teamColor}
		child, evidence, loadErr := i.modelRequestDomain(&profile, false, mdx.ClassicMaterialGameD3D9, true, modelDispatchSelectedExtension)
		if loadErr != nil {
			var budget *ModelPreparationBudgetError
			if errors.As(loadErr, &budget) || errors.Is(loadErr, context.Canceled) || errors.Is(loadErr, context.DeadlineExceeded) || errors.Is(loadErr, mdx.ErrPRE2Budget) || errors.Is(loadErr, mdx.ErrRibbonBudget) {
				return nil, loadErr
			}
			*unsupported = append(*unsupported, render.UnsupportedFeature{Feature: attachmentResourceFeature, Detail: fmt.Sprintf("%s 槽%d Path=%s：%v", actual, slot.Ordinal, slot.Path, loadErr)})
			if evidence.Source.Path != "" {
				if i.sources == nil {
					i.sources = map[string]ResourceSource{}
				}
				i.sources[normalizedResource(evidence.Source.Path)] = evidence.Source
			}
			continue
		}
		i.registerModel(child)
		bindings = append(bindings, render.AttachmentModelBinding{SourceOrdinal: slot.Ordinal, Asset: child.Key, SourceKey: child.SourceKey})
		binary.Write(canonical, binary.LittleEndian, slot.Ordinal)
		canonical.Write(child.Key[:])
		canonical.Write(child.SourceKey[:])
	}
	return bindings, nil
}

func attachmentOnlyUnsupported(asset render.ModelAsset) bool {
	for _, feature := range asset.Unsupported {
		// 事件资源与附件／PREM保原“只取消单项”政策；已处理诊断也不取消整槽资格。
		if feature.Feature != attachmentResourceFeature && feature.Feature != premResourceFeature && feature.Feature != eventResourceFeature && !modelHandledDiagnostic(feature.Feature) {
			return false
		}
	}
	return true
}
