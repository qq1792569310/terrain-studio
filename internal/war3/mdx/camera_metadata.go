package mdx

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

// MaxModelCameraMetadata 是查看器读取预算，不是原CAMS格式数量限制。
const MaxModelCameraMetadata = 4096

// ModelCameraMetadata 保留CAMS读入事实；相机不进入视觉节点/PIVT表。
// 固定浮点字段不按视口参数钳制，完整原字节仍由模型资源/地图文档持有。
type ModelCameraMetadata struct {
	Name              string
	NameBytes         [80]byte
	Position          [3]float32
	FieldOfView       float32
	FarClip           float32
	NearClip          float32
	TargetPosition    [3]float32
	Translation       *Track
	Rotation          *Track
	TargetTranslation *Track
	Visibility        *Track
}

// ParseCameraMetadata 读取CAMS的chunk body，不含顶层tag/size。
// inclusiveSize包含本记录4B头；未知/损坏轨道返回错误，不借部分记录判断hasHANIM。
func ParseCameraMetadata(data []byte) ([]ModelCameraMetadata, error) {
	var cameras []ModelCameraMetadata
	keys := 0
	for off := 0; off < len(data); {
		index := len(cameras)
		if index >= MaxModelCameraMetadata {
			return nil, fmt.Errorf("CAMS记录超过查看器预算%d", MaxModelCameraMetadata)
		}
		if len(data)-off < 4 {
			return nil, fmt.Errorf("CAMS记录%d的inclusiveSize头不完整", index)
		}
		size := uint64(binary.LittleEndian.Uint32(data[off:]))
		if size < 120 || size > uint64(len(data)-off) {
			return nil, fmt.Errorf("CAMS记录%d的inclusiveSize=%d无效或越界", index, size)
		}
		end := off + int(size)
		body := data[off:end]
		var camera ModelCameraMetadata
		copy(camera.NameBytes[:], body[4:84])
		name := camera.NameBytes[:]
		if zero := bytes.IndexByte(name, 0); zero >= 0 {
			name = name[:zero]
		}
		camera.Name = string(name)
		readFloat := func(at int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(body[at:])) }
		for i := range 3 {
			camera.Position[i] = readFloat(84 + 4*i)
			camera.TargetPosition[i] = readFloat(108 + 4*i)
		}
		camera.FieldOfView = readFloat(96)
		camera.FarClip = readFloat(100)
		camera.NearClip = readFloat(104)
		tracks, err := parseTracksWithBudget(body[120:], map[string]int{"KCTR": 3, "KCRL": 1, "KTTR": 3, "KCVS": 1}, MaxAnimationKeys-keys)
		if err != nil {
			return nil, fmt.Errorf("CAMS记录%d：%w", index, err)
		}
		camera.Translation = tracks["KCTR"]
		camera.Rotation = tracks["KCRL"]
		camera.TargetTranslation = tracks["KTTR"]
		camera.Visibility = tracks["KCVS"]
		for _, track := range tracks {
			keys += len(track.Keys)
		}
		cameras = append(cameras, camera)
		off = end
	}
	return cameras, nil
}
