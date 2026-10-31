package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"path"
	"strings"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const premResourceFeature = "PREM粒子子模型未就绪"

// 每个PREM源槽的模型路径冷载一个粒子子模型；沿附件同一加载栈切循环边，成功兄弟保留。
// V3政策：只接.mdl/.mdx路径且子模型仅含主网格；TGA/贴图路径与带PRE2/RIBB的子模型具名不画。
func (i *importer) premModels(actual string, parent *Profile, definition *mdx.PREMDefinition, canonical *bytes.Buffer, unsupported *[]render.UnsupportedFeature) ([]render.PREMModelBinding, error) {
	name := normalizedResource(actual)
	for _, active := range i.attachmentLoadStack {
		if active == name {
			return nil, fmt.Errorf("PREM粒子子模型循环：%s → %s", strings.Join(i.attachmentLoadStack, " → "), name)
		}
	}
	previous := i.attachmentLoadStack
	i.attachmentLoadStack = append(i.attachmentLoadStack, name)
	defer func() { i.attachmentLoadStack = previous }()
	emitters := definition.Emitters()
	workspace, err := modelMul(uint64(len(emitters)), uint64(unsafe.Sizeof(mdx.PREMEmitter{}))+uint64(unsafe.Sizeof(render.PREMModelBinding{})))
	if err != nil {
		return nil, err
	}
	if err = i.modelStage.add(workspace); err != nil {
		return nil, err
	}
	defer i.modelStage.release(workspace)
	mark := func(e mdx.PREMEmitter, reason string) {
		*unsupported = append(*unsupported, render.UnsupportedFeature{Feature: premResourceFeature, Detail: fmt.Sprintf("%s PREM槽%d flags=%#x Path=%s：%s", actual, e.Ordinal, e.Flags, e.Path, reason)})
	}
	var bindings []render.PREMModelBinding
	for _, e := range emitters {
		// 真实1.27资源有EmitterUsesTGA位却引用.MDL的源；按实际路径扩展名分派，不按标志位丢粒子。
		ext := path.Ext(strings.ReplaceAll(strings.TrimSpace(e.Path), `\`, "/"))
		if !strings.EqualFold(ext, ".mdl") && !strings.EqualFold(ext, ".mdx") {
			mark(e, "非模型路径（EmitterUsesTGA或空路径）V3暂不绘制")
			continue
		}
		profile := Profile{Path: e.Path, DefinitionScale: 1, DefinitionRGB: [3]byte{255, 255, 255}, teamColorKnown: parent.teamColorKnown, teamColor: parent.teamColor}
		child, evidence, loadErr := i.modelRequestDomain(&profile, true, mdx.ClassicMaterialGameD3D9, true, modelDispatchSelectedExtension)
		if loadErr != nil {
			var budget *ModelPreparationBudgetError
			if errors.As(loadErr, &budget) || errors.Is(loadErr, context.Canceled) || errors.Is(loadErr, context.DeadlineExceeded) || errors.Is(loadErr, mdx.ErrPRE2Budget) || errors.Is(loadErr, mdx.ErrRibbonBudget) {
				return nil, loadErr
			}
			if evidence.Source.Path != "" {
				if i.sources == nil {
					i.sources = map[string]ResourceSource{}
				}
				i.sources[normalizedResource(evidence.Source.Path)] = evidence.Source
			}
			mark(e, loadErr.Error())
			continue
		}
		// 粒子子实例只经派生主网格提交；其自身PRE2/RIBB需另建FX实例，首版不画。
		if child.Definition == nil || child.PRE2 != nil || child.Ribbon != nil {
			mark(e, "粒子子模型不是纯主网格（缺GEOS或含PRE2/RIBB），V3首版不绘制")
			continue
		}
		i.registerModel(child)
		bindings = append(bindings, render.PREMModelBinding{SourceOrdinal: e.Ordinal, Asset: child.Key, SourceKey: child.SourceKey})
		binary.Write(canonical, binary.LittleEndian, e.Ordinal)
		canonical.Write(child.Key[:])
		canonical.Write(child.SourceKey[:])
	}
	return bindings, nil
}
