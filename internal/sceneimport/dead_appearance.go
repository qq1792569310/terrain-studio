package sceneimport

import (
	"strings"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// DeadAppearanceMissingReason是Life0且模型无Death类序列时的具名诊断；
// 不能凭Life0推出原生会画别的样子（如LOSBlocker只有stand），保持不绘制。
const DeadAppearanceMissingReason = "预置Life0对象的模型没有Death类序列：保持不绘制（V3政策，待原生证）"

var sequenceNameSeparators = strings.NewReplacer("-", " ", "\t", " ")

// DeathSequence按原按名播放的两级匹配选预置死亡外观：先整名"death"，
// 再取首词（空格/连字符截断）为"death"的首个序列；只认已编译序列，均不区分大小写。
// 返回-1表示没有Death类序列。选中的是源序列Index，与时钟sequenceByID同口径。
func DeathSequence(sequences []mdx.ClassicSequenceInfo) int32 {
	first := int32(-1)
	for _, s := range sequences {
		if !s.Compiled {
			continue
		}
		name := strings.TrimSpace(s.Name)
		if strings.EqualFold(name, "death") {
			return int32(s.Index)
		}
		token, _, _ := strings.Cut(sequenceNameSeparators.Replace(name), " ")
		if first == -1 && strings.EqualFold(token, "death") {
			first = int32(s.Index)
		}
	}
	return first
}

// 保原主网格/Ribbon/PRE2/附件优先级，再补无网格可视提供者的实际序列。
func modelHasDeath(model render.ModelAsset) bool {
	var sequences []mdx.ClassicSequenceInfo
	switch {
	case model.Definition != nil:
		sequences = model.Definition.Sequences()
	case model.Ribbon != nil:
		sequences = model.Ribbon.Sequences()
	case model.PRE2 != nil:
		sequences = model.PRE2.Sequences()
	case model.Attachments != nil:
		sequences = model.Attachments.Sequences()
	case model.Events != nil:
		sequences = model.Events.Sequences()
	case model.Lights != nil:
		sequences = model.Lights.Sequences()
	}
	return DeathSequence(sequences) >= 0
}
