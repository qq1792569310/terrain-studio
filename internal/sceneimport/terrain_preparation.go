package sceneimport

// terrainPreparation保冷准备阶段与固定来源身份，不承担字节准入。
type terrainPreparation struct {
	fixedInputs bool
	started     func(string)
	// 单模型候选借父来源表核同名漂移，发布前断开。
	sourceBase map[string]ResourceSource
}

func (p *terrainPreparation) step(stage string) {
	if p != nil && p.started != nil {
		p.started(stage)
	}
}
