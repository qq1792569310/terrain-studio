// Package texture 提供预览与地面复制共用的经典贴图解码入口。
package texture

import (
	"fmt"
	"strings"

	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/tga"
)

// Decode 只接受当前1.27产品合同中的BLP1/TGA，不扩大独立格式库的应用范围。
func Decode(name string, data []byte) (*blp.Image, error) {
	ext := ""
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		ext = strings.ToLower(name[i:])
	}
	switch ext {
	case ".tga":
		img, err := tga.Decode(data)
		if err != nil {
			return nil, err
		}
		return &blp.Image{Width: img.Width, Height: img.Height, Kind: blp.KindRGBA, Pix: img.Pix}, nil
	case "", ".blp":
		if len(data) >= 4 && (string(data[:4]) == "BLP2" || string(data[:4]) == "BLP0") {
			return nil, fmt.Errorf("1.27 兼容模式不接受 %s 贴图，仅支持 BLP1/TGA", data[:4])
		}
		return blp.Decode(data)
	default:
		return nil, fmt.Errorf("1.27 兼容模式不接受 %s 贴图，仅支持 BLP1/TGA", ext)
	}
}
