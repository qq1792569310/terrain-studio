package special

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 原字段先落float32；唯一数学复用water，外部_ftol的现场异常域不在本批冒已证。
func CompileHeight(in HeightInput) (*HeightDefinition, error) {
	if in.SourceKey == (Key{}) || math.IsNaN(float64(in.Value)) || math.IsInf(float64(in.Value), 0) {
		return nil, fail(InvalidInput, "height", 0, "缺真实MaxHeight来源或数值非有限")
	}
	g, err := water.CompileGround(water.GroundRules{MaxHeight: in.Value})
	if err != nil {
		return nil, &Error{Code: InvalidInput, Stage: "height", Cause: err}
	}
	layer, err := g.InitialMinLayer()
	if err != nil {
		return nil, &Error{Code: InvalidInput, Stage: "height", Cause: err}
	}
	i := HeightInfo{SourceKey: in.SourceKey, ValueBits: math.Float32bits(in.Value), MaxLayer: layer}
	h := sha256.New()
	h.Write([]byte("R9/Special/Height/1"))
	h.Write(in.SourceKey[:])
	h.Write(binary.LittleEndian.AppendUint32(nil, i.ValueBits))
	h.Write(binary.LittleEndian.AppendUint32(nil, uint32(layer)))
	copy(i.Key[:], h.Sum(nil))
	return &HeightDefinition{info: i, ground: g}, nil
}
func (d *HeightDefinition) Info() HeightInfo {
	if d == nil {
		return HeightInfo{}
	}
	return d.info
}

// Ground返回既有不可变编译规则；调用方不得替换成仅同名的另一套配置。
func (d *HeightDefinition) Ground() *water.GroundDefinition {
	if d == nil {
		return nil
	}
	return d.ground
}
