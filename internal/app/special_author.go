package app

import (
	"errors"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 只做入队语法和自有复制；资源/句柄资格留给Document在memo/CAS之后核验。
func cloneSpecialCommand(cmd *Command) error {
	if cmd.Action != "special.edit" {
		if cmd.Special != nil {
			return errors.New("非特殊作者命令携带Special正文")
		}
		return nil
	}
	if cmd.Special == nil || len(cmd.Special.Steps) == 0 || len(cmd.Special.Steps) > editdoc.MaxSpecialSteps {
		return errors.New("特殊作者需要1至256个有序Step")
	}
	if len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil {
		return errors.New("特殊作者不能混入普通Edit、笔刷或播放正文")
	}
	value := *cmd.Special
	value.Steps = make([]editdoc.SpecialStep, len(cmd.Special.Steps))
	for i, step := range cmd.Special.Steps {
		count := 0
		if step.Place != nil {
			copyValue := *step.Place
			step.Place = &copyValue
			count++
		}
		if step.Remove != nil {
			copyValue := *step.Remove
			step.Remove = &copyValue
			count++
		}
		if step.Reset != nil {
			copyValue := *step.Reset
			step.Reset = &copyValue
			count++
		}
		if count != 1 {
			return errors.New("特殊Step必须恰有Place、Remove或Reset之一")
		}
		value.Steps[i] = step
	}
	cmd.Special = &value
	return nil
}

func bindPreparedSpecial(doc *editdoc.Document, p *sceneimport.Prepared) error {
	if p == nil || p.SpecialUniverse == nil || p.SpecialUniverse.Universe == nil {
		return nil
	}
	if !p.TopologyReady() {
		return nil
	}
	return doc.BindSpecialUniverse(p.Scene.DocID, p.Scene.Revision, p.SpecialUniverse.Universe, p.SpecialUniverse)
}

func trustedSpecialPlan(plan *editdoc.TerrainPlan, p *sceneimport.Prepared) (bool, error) {
	if plan == nil || plan.SpecialTransition() == nil {
		return false, nil
	}
	if p == nil || p.Cliffs == nil || p.Cliffs.State == nil || p.Scene.Cliffs == nil {
		return false, editdoc.ErrUnsupported
	}
	if err := plan.SpecialTransition().Validate(p.Cliffs.State, cliff.Key(p.Scene.Cliffs.ResourceUniverseKey)); err != nil {
		return false, err
	}
	return true, nil
}

// 此处只在实际Apply接纳或既有完整tail顺序重放后更新当前小目录，冷摘要保持原义。
func publishSpecialCatalog(p *sceneimport.Prepared, accepted *cliff.State) {
	if p == nil || p.Cliffs == nil || p.Cliffs.Topology == nil || accepted == nil || accepted.TopologyCatalog() == nil {
		return
	}
	t := *p.Cliffs.Topology
	t.Catalog = accepted.TopologyCatalog()
	p.Cliffs.Topology = &t
}
