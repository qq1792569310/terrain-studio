package mdx

// RIBBTextureSlotDomain只选择KRTX调用者及既有单位矩形内的UV落点。
type RIBBTextureSlotDomain uint8

const (
	RIBBTextureSlotLegacy RIBBTextureSlotDomain = iota
	RIBBTextureSlotGame
)

const ribbTextureSlotTag = "ribb-texture-slot/1\x00"

func validRIBBTextureSlotDomain(domain RIBBTextureSlotDomain) bool {
	return domain == RIBBTextureSlotLegacy || domain == RIBBTextureSlotGame
}

// QuoteTextureSlotWork只报KRTX新增采样上界，由宿主与原发布工作共用同一wallet。
func (d *RibbonDefinition) QuoteTextureSlotWork(domain RIBBTextureSlotDomain) (uint64, error) {
	if d == nil || !validRIBBTextureSlotDomain(domain) {
		return 0, riberr("Ribbon纹理槽报价定义或执行域无效")
	}
	if domain == RIBBTextureSlotLegacy {
		return 0, nil
	}
	e, ok := ribAdd(uint64(len(d.emitters)), 1)
	if !ok {
		return 0, ErrRibbonBudget
	}
	work, ok := ribMul(e, 128)
	if !ok {
		return 0, ErrRibbonBudget
	}
	for _, emitter := range d.emitters {
		if t := emitter.tracks[3]; t != nil {
			k, valid := ribMul(uint64(t.compiledCount), 8)
			if !valid {
				return 0, ErrRibbonBudget
			}
			work, valid = ribAdd(work, k)
			if !valid {
				return 0, ErrRibbonBudget
			}
		}
	}
	return work, nil
}

// 780AF0把KRTX编译为effective0；77D290先lookup，再对空窗和单键作F门。
func ribbonGameTextureSlot(t *classicTrack, c ribbonController, seqs []ClassicSequenceInfo, periods []uint32, cache *int) (uint32, bool) {
	if t == nil || t.compiledCount == 0 {
		return 0, false
	}
	a, _, _, count, _ := ribbonGameScalarPair(t, c, seqs, periods, cache)
	if count == 0 {
		return 0, c.flags&1 == 0
	}
	return uint32(a.TextureID), count > 1 || c.flags&1 == 0
}
