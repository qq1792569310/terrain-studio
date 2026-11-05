package app

import (
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r44HostRibbon(t *testing.T, input render.ModelFrameInput, instance uint64) (mdx.RibbonModelSnapshot, mdx.RibbonEmitterSnapshot) {
	t.Helper()
	if input.Ribbon == nil {
		t.Fatal("R44真实帧缺Ribbon冻结正文")
	}
	for n := 0; n < input.Ribbon.ModelCount(); n++ {
		model, err := input.Ribbon.Model(n)
		if err != nil {
			t.Fatal(err)
		}
		if model.Key.ModelInstanceID != instance {
			continue
		}
		if model.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || model.RibbonScalarDomain != mdx.RIBBScalarGame || model.RibbonTextureSlotDomain != mdx.RIBBTextureSlotGame || model.NodeDomain != mdx.ClassicNodeGameArithmetic || model.EmitterCount != 1 {
			t.Fatal("R44真实冻结模型独立域/目录不同")
		}
		emitter, err := input.Ribbon.Emitter(int(model.EmitterFirst))
		if err != nil {
			t.Fatal(err)
		}
		return model, emitter
	}
	t.Fatal("R44真实模型未进入冻结目录", instance)
	return mdx.RibbonModelSnapshot{}, mdx.RibbonEmitterSnapshot{}
}
