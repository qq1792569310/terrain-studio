package blp

import (
	"encoding/binary"
	"errors"
	"fmt"

	"terrainstudiokaijuv3/internal/jpegscan"
	"terrainstudiokaijuv3/internal/war3/dds"
)

var (
	// ErrMipLevel 表示等级超出文件头的 16 个 mip 槽。
	ErrMipLevel = errors.New("blp: mip 等级非法")
	// ErrMipMissing 表示所选等级没有同时声明非零偏移和长度。
	ErrMipMissing = errors.New("blp: 所选 mip 缺失")
	// ErrUnsupported 表示 DecodeMip 遇到本包未实现的格式或编码。
	ErrUnsupported = errors.New("blp: 不支持的贴图格式或编码")
)

// DecodeMip 读取文件中已存在的指定等级，不生成、重采样或自动回退到其它等级。
// 等级必须在 0..15；宽高按原始头部逐级减半，每边最小为 1。
// 存在性按所选偏移/长度表项判定，不依赖 HasMips 标志或连续 MipCount。
// 0 级直接使用 Decode，保留既有像素与错误合同；高级较大JPEG按声明尺寸裁取左上区域。
// 支持既有 BLP1 调色板/JPEG 和 BLP2 导入格式，不承诺客户端选级或过滤一致。
// 高等级缺失和未支持格式分别可用 errors.Is 检查 ErrMipMissing/ErrUnsupported。
func DecodeMip(data []byte, level int) (*Image, error) {
	if level == 0 {
		return Decode(data)
	}
	if level < 0 || level >= mipCount {
		return nil, fmt.Errorf("%w: %d（允许 0..%d）", ErrMipLevel, level, mipCount-1)
	}
	info, err := Probe(data)
	if err != nil {
		if unsupportedMipFormat(data) {
			return nil, fmt.Errorf("%w: %w", ErrUnsupported, err)
		}
		return nil, err
	}
	for i := 0; i < level; i++ {
		info.Width = max(1, info.Width/2)
		info.Height = max(1, info.Height/2)
	}
	if info.Version == 2 {
		offset := binary.LittleEndian.Uint32(data[20+4*level:])
		size := binary.LittleEndian.Uint32(data[84+4*level:])
		if offset == 0 || size == 0 {
			return nil, fmt.Errorf("%w: %d 级（偏移 %d，长度 %d）", ErrMipMissing, level, offset, size)
		}
		return decodeBLP2Mip(data, info, level)
	}
	switch info.Kind {
	case KindPaletted:
		return decodePalettedMip(data, info, level)
	default:
		image, err := decodeJPEGMip(data, info, level)
		if errors.Is(err, jpegscan.ErrUnsupported) {
			return nil, fmt.Errorf("%w: %w", ErrUnsupported, err)
		}
		return image, err
	}
}

// DecodeNativeMip 用于经典CTexture的完整来源链，首级也按头部DIB尺寸裁取JPEG。
// Decode/DecodeMip的旧0级仍保留JPEG自报尺寸；不改变旧软件预览的兼容入口。
func DecodeNativeMip(data []byte, level int) (*Image, error) {
	image, err := DecodeMip(data, level)
	if err != nil || image.Kind != KindJPEG || level != 0 {
		return image, err
	}
	info, err := Probe(data)
	if err != nil {
		return nil, err
	}
	return cropNativeJPEGMip(image, info.Width, info.Height)
}

// ValidateNativeJPEGMip 按既有解码边界验证 BLP1 JPEG 原级，返回裁取后的逻辑尺寸。
// 顺序单扫描不生成像素；渐进及多扫描沿原 JPEG 解码路径验证。
func ValidateNativeJPEGMip(data []byte, level int) (width, height int, err error) {
	if level < 0 || level >= mipCount {
		return 0, 0, fmt.Errorf("%w: %d（允许 0..%d）", ErrMipLevel, level, mipCount-1)
	}
	info, err := Probe(data)
	if err != nil {
		if level > 0 && unsupportedMipFormat(data) {
			return 0, 0, fmt.Errorf("%w: %w", ErrUnsupported, err)
		}
		return 0, 0, err
	}
	if info.Version != 1 || info.Kind != KindJPEG {
		return 0, 0, fmt.Errorf("%w: 仅支持 BLP1 JPEG", ErrUnsupported)
	}
	for i := 0; i < level; i++ {
		info.Width = max(1, info.Width/2)
		info.Height = max(1, info.Height/2)
	}
	header, scan, err := jpegPartsMip(data, level)
	if err != nil {
		return 0, 0, err
	}
	frame, err := jpegscan.Validate(append(append([]byte(nil), header...), scan...))
	if err != nil {
		if alt, altErr := jpegscan.Validate(scan); altErr == nil {
			frame = alt
		} else {
			err = fmt.Errorf("blp: JPEG 解码失败（共享头 %d 字节，%d 级数据 %d 字节）: %w", len(header), level, len(scan), err)
			if level > 0 && errors.Is(err, jpegscan.ErrUnsupported) {
				err = fmt.Errorf("%w: %w", ErrUnsupported, err)
			}
			return 0, 0, err
		}
	}
	if level > 0 && frame.Components != 1 && frame.Components != 3 && frame.Components != 4 {
		return 0, 0, fmt.Errorf("%w: %d 分量 JPEG", ErrUnsupported, frame.Components)
	}
	if frame.Width <= 0 || frame.Height <= 0 || frame.Components == 0 {
		return 0, 0, fmt.Errorf("blp: JPEG 解出空图像")
	}
	if frame.Components != 1 && frame.Components != 3 && frame.Components != 4 {
		return 0, 0, fmt.Errorf("blp: 不支持 %d 分量 JPEG", frame.Components)
	}
	if info.Width <= 0 || info.Height <= 0 || frame.Width < info.Width || frame.Height < info.Height {
		return 0, 0, fmt.Errorf("blp: JPEG 尺寸 %dx%d 无法覆盖头部选级尺寸 %dx%d", frame.Width, frame.Height, info.Width, info.Height)
	}
	return info.Width, info.Height, nil
}

func selectedMip(data []byte, level int) (offset, size uint32, err error) {
	if level == 0 {
		return mip0(data)
	}
	offset = binary.LittleEndian.Uint32(data[offsetTable+4*level:])
	size = binary.LittleEndian.Uint32(data[sizeTable+4*level:])
	if offset == 0 || size == 0 {
		return 0, 0, fmt.Errorf("%w: %d 级（偏移 %d，长度 %d）", ErrMipMissing, level, offset, size)
	}
	if uint64(offset)+uint64(size) > uint64(len(data)) {
		return 0, 0, fmt.Errorf("blp: %d 级 mip 越过文件末尾（偏移 %d，长度 %d，文件 %d 字节）", level, offset, size, len(data))
	}
	return offset, size, nil
}

func unsupportedMipFormat(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	switch string(data[:4]) {
	case "BLP1":
		return false
	case "BLP2":
		if len(data) < 148 {
			return false
		}
		if binary.LittleEndian.Uint32(data[4:]) != 1 {
			return true
		}
		// Probe 先校验尺寸，不能把已有尺寸错误误标为后续编码不支持。
		if dds.ValidateSize(int(binary.LittleEndian.Uint32(data[12:])), int(binary.LittleEndian.Uint32(data[16:]))) != nil {
			return false
		}
		if !alphaSupported(uint32(data[9])) {
			return true
		}
		switch data[8] {
		case 1, 3:
			return false
		case 2:
			return !((data[10] == 0 && (data[9] == 0 || data[9] == 1)) ||
				(data[10] == 1 && (data[9] == 4 || data[9] == 8)) ||
				(data[10] == 7 && data[9] == 8))
		default:
			return true
		}
	default:
		return true
	}
}
