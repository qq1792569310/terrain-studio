package blight

import (
	"crypto/sha256"
	"fmt"
)

// definition不保留任何可写资源正文；真实纹理身份由C/B共同核对。
type Definition struct {
	info     DefinitionInfo
	compiled bool
}

func CompileDefinition(in DefinitionInput) (*Definition, error) {
	if in.ResourceKey == (Key{}) {
		return nil, fault(MissingResource, "definition", "荒芜纹理身份为空")
	}
	if in.UVQualityCache > 1 {
		return nil, fault(UnsupportedDomain, "definition", "UV质量超出已闭合0/1参考域")
	}
	h := sha256.New()
	h.Write([]byte("R7/BlightDefinition/1"))
	h.Write(in.ResourceKey[:])
	mode := byte(0)
	if in.Extended {
		mode = 1
	}
	h.Write([]byte{mode, in.UVQualityCache})
	d := &Definition{compiled: true, info: DefinitionInfo{ResourceKey: in.ResourceKey, Extended: in.Extended, UVQualityCache: in.UVQualityCache}}
	copy(d.info.Key[:], h.Sum(nil))
	return d, nil
}
func (d *Definition) Info() DefinitionInfo {
	if d == nil {
		return DefinitionInfo{}
	}
	return d.info
}
func validDefinition(d *Definition) bool {
	return d != nil && d.compiled && d.info.Key != (Key{}) && d.info.ResourceKey != (Key{}) && d.info.UVQualityCache <= 1
}
func fault(code ErrorCode, stage, message string) error {
	return &Error{Code: code, Stage: "blight." + stage, Cause: fmt.Errorf("%s", message)}
}
