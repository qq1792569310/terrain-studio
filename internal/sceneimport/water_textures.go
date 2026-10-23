package sceneimport

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"path"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
)

// 构造NULL与非NULL后的像素失败是两层；仅前者有原逐槽NULL常量分支。
type WaterTextureAttempt struct {
	Path, Stage, Error string
	Source             ResourceSource
}
type WaterMipSource struct {
	Level                    uint32
	Kind, Path, SourceSHA256 string
	Width, Height            uint32
}

const waterColdBudget uint64 = 256 << 20

// WaterColdError将失败前已经取得的来源/尝试交给调用者，不依赖成功Prepared。
type WaterColdError struct {
	Stage             string
	Resource          ResourceSource
	RequestedRow, Row string
	Fields            []WaterFieldSource
	Frame             *WaterFrameSource
	Cause             error
}

func (e *WaterColdError) Error() string {
	return fmt.Sprintf("普通水冷准备阶段%s，路径%s 行%s，来源%s SHA256=%s：%v", e.Stage, e.Resource.Path, e.Row, e.Resource.Source, e.Resource.SHA256, e.Cause)
}
func (e *WaterColdError) Unwrap() error { return e.Cause }

func waterColdFailure(stage string, resource ResourceSource, frame *WaterFrameSource, cause error) error {
	var owned *WaterFrameSource
	if frame != nil {
		copy := *frame
		copy.Attempts = append([]WaterTextureAttempt(nil), frame.Attempts...)
		copy.Levels = append([]WaterMipSource(nil), frame.Levels...)
		owned = &copy
	}
	return &WaterColdError{Stage: stage, Resource: resource, Frame: owned, Cause: cause}
}

func waterFailedReadSource(name string, err error) ResourceSource {
	resource := ResourceSource{Path: name}
	var failure *ResourceReadError
	if errors.As(err, &failure) {
		resource.Path, resource.Source = failure.Path, failure.Source
	}
	return resource
}

// WaterBudgetError记录被阻止的实际步骤；预算只管声明目录及RGBA资源，不冒总heap上限。
type WaterBudgetError struct {
	Stage, Path         string
	Level               uint32
	Required, Remaining uint64
}

func (e *WaterBudgetError) Error() string {
	return fmt.Sprintf("普通水完整冷资源预算不足：%s %s mip%d需%d字节，剩余%d；未开始该步骤、未截帧", e.Stage, e.Path, e.Level, e.Required, e.Remaining)
}

type waterDecodeBudget struct{ remaining uint64 }

func (b *waterDecodeBudget) reserve(stage, path string, level uint32, bytes uint64) error {
	if bytes > b.remaining {
		return &WaterBudgetError{Stage: stage, Path: path, Level: level, Required: bytes, Remaining: b.remaining}
	}
	b.remaining -= bytes
	return nil
}

func waterRGBABytes(width, height uint64) (uint64, error) {
	if width == 0 || height == 0 || width > math.MaxUint64/height || width*height > math.MaxUint64/4 {
		return 0, errors.New("水RGBA尺寸为零或字节算术溢出")
	}
	bytes := width * height * 4
	if bytes > uint64(^uint(0)>>1) {
		return 0, errors.New("水RGBA正文不能由本机int索引")
	}
	return bytes, nil
}

func (b *waterDecodeBudget) reserveRGBA(stage, path string, level uint32, width, height uint64) (uint64, error) {
	bytes, err := waterRGBABytes(width, height)
	if err != nil {
		return 0, err
	}
	return bytes, b.reserve(stage, path, level, bytes)
}

// 构造头资格补充自V2 model_texture_policy.go:nativeModelTextureProbe；
// 不以完整decode结果决定是否改选格式，读取/后置解码错误也不冒缺失。
func waterTextureProbe(name string, data []byte) error {
	var width, height uint32
	switch strings.ToLower(path.Ext(name)) {
	case ".blp":
		if len(data) < 156 || string(data[:4]) != "BLP1" {
			return errors.New("原BLP1构造头缺失或魔数不符")
		}
		width, height = binary.LittleEndian.Uint32(data[12:]), binary.LittleEndian.Uint32(data[16:])
	case ".tga":
		if len(data) < 18 || data[1] > 1 {
			return errors.New("原TGA构造头不足或色表类型非法")
		}
		prefix := uint64(18) + uint64(data[0])
		if data[1] != 0 {
			prefix += uint64(binary.LittleEndian.Uint16(data[5:])) * uint64(3*min(8, int(data[7])/3)/8)
		}
		if prefix > uint64(len(data)) {
			return errors.New("原TGA构造ID/色表头截断")
		}
		width, height = uint32(binary.LittleEndian.Uint16(data[12:])), uint32(binary.LittleEndian.Uint16(data[14:]))
	default:
		return errors.New("普通水构造只接受TGA/BLP1")
	}
	if width == 0 || height == 0 {
		return errors.New("原水纹理构造尺寸为零")
	}
	return nil
}
func (i *importer) waterTexture(request string, index int) (render.WaterTextureSlot, WaterFrameSource, error) {
	return i.waterTextureBudget(request, index, &waterDecodeBudget{remaining: waterColdBudget})
}

func (i *importer) waterTextureBudget(request string, index int, budget *waterDecodeBudget) (render.WaterTextureSlot, WaterFrameSource, error) {
	if i.textures == nil {
		i.textures = map[render.AssetKey]render.TextureAsset{}
	}
	frame := WaterFrameSource{Index: index, Requested: request}
	base := strings.ReplaceAll(strings.TrimSpace(request), `\`, "/")
	if ext := path.Ext(base); ext != "" {
		base = base[:len(base)-len(ext)]
	}
	for _, name := range []string{base + ".tga", base + ".blp"} {
		raw, err := i.read(name)
		attempt := WaterTextureAttempt{Path: name, Source: i.source(name)}
		if attempt.Source.Path == "" {
			attempt.Source.Path = name
		}
		if err != nil {
			attempt.Source = waterFailedReadSource(name, err)
			attempt.Error = err.Error()
			if errors.Is(err, ErrMissing) {
				attempt.Stage = "missing"
				frame.Attempts = append(frame.Attempts, attempt)
				continue
			}
			attempt.Stage = "read-failed"
			frame.Attempts = append(frame.Attempts, attempt)
			return render.WaterTextureSlot{}, frame, waterColdFailure("frame-read", attempt.Source, &frame, fmt.Errorf("%s实际读取失败，未改选来源：%w", name, err))
		}
		if err = waterTextureProbe(name, raw); err != nil {
			attempt.Stage = "constructor-null"
			attempt.Error = err.Error()
			frame.Attempts = append(frame.Attempts, attempt)
			continue
		}
		attempt.Stage = "constructor-selected"
		frame.Attempts = append(frame.Attempts, attempt)
		frame.Selected = name
		levels, sources, err := i.waterTextureLevelsBudget(name, raw, budget)
		if err != nil {
			stage := "decode-failed"
			var capacity *WaterBudgetError
			if errors.As(err, &capacity) {
				stage = "budget-preflight"
			}
			resource := attempt.Source
			var detail *WaterColdError
			if errors.As(err, &detail) {
				resource = detail.Resource
				stage = detail.Stage
			}
			frame.Attempts = append(frame.Attempts, WaterTextureAttempt{Path: resource.Path, Stage: stage, Error: err.Error(), Source: resource})
			return render.WaterTextureSlot{}, frame, waterColdFailure(stage, resource, &frame, fmt.Errorf("已选水纹理%s后置解码失败，未回退：%w", name, err))
		}
		frame.Profile = "Ordinary0x0E"
		frame.Levels = sources
		key := waterTextureIdentity(levels, sources, 14, render.WaterSlotOrdinary)
		// 各级像素已在decode前计入同一余额；全部成功后才登记本槽。
		i.textures[key] = render.TextureAsset{Key: key, Levels: levels, RepeatU: true, RepeatV: true, Sampling: render.SamplingNativeWater, NativeSamplerFlags: 14}
		return render.WaterTextureSlot{Texture: key, Profile: render.WaterSlotOrdinary}, frame, nil
	}
	// 仅原构造NULL采用V2明确的常量兼容，来源不伪装成原文件成功。
	if _, err := budget.reserveRGBA("null-allocation", request, 0, 8, 8); err != nil {
		return render.WaterTextureSlot{}, frame, waterColdFailure("budget-preflight", ResourceSource{Path: request}, &frame, err)
	}
	pixels := make([]byte, 8*8*4)
	for n := 0; n < len(pixels); n += 4 {
		copy(pixels[n:n+4], []byte{0, 0, 192, 64})
	}
	levels := []rendering.TextureMipRGBA{{Width: 8, Height: 8, Pixels: pixels}}
	sources := []WaterMipSource{{Kind: "V2NullConstructorCompatibility", Path: "constant:0x400000C0", Width: 8, Height: 8}}
	key := waterTextureIdentity(levels, sources, 1, render.WaterSlotNullFallbackV2)
	i.textures[key] = render.TextureAsset{Key: key, Levels: levels, Sampling: render.SamplingNativeWater, NativeSamplerFlags: 1}
	frame.Profile = "NullFallbackV2Flags1"
	frame.Levels = sources
	return render.WaterTextureSlot{Texture: key, Profile: render.WaterSlotNullFallbackV2}, frame, nil
}
func waterTextureIdentity(levels []rendering.TextureMipRGBA, sources []WaterMipSource, flags uint32, profile render.WaterSlotProfile) render.AssetKey {
	h := sha256.New()
	h.Write([]byte("ordinary-water-texture/v1\x00"))
	binary.Write(h, binary.LittleEndian, uint32(render.SamplingNativeWater))
	binary.Write(h, binary.LittleEndian, flags)
	h.Write([]byte{byte(profile)})
	content := textureIdentity(levels, 0)
	h.Write(content[:])
	// 实际sourceMip与原级/生成域入身份，来源档案另在定义manifest，内容可独立共享。
	for _, source := range sources {
		binary.Write(h, binary.LittleEndian, source.Level)
		h.Write([]byte(source.Kind))
		h.Write([]byte{0})
	}
	var out render.AssetKey
	copy(out[:], h.Sum(nil))
	return out
}
