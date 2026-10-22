package gamedata

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// WeatherDefinition 对齐经典Weather.slk配置，不将雨/雪/雾/光束写成固定效果列表。
type WeatherDefinition struct {
	ID               string      `json:"id"`
	TexturePath      string      `json:"texturePath"`
	AlphaMode        int         `json:"alphaMode"`
	FilterMode       uint32      `json:"filterMode"`
	UseFog           bool        `json:"useFog"`
	Height           float32     `json:"height"`
	Angles           [2]float32  `json:"angles"`
	EmissionRate     float32     `json:"emissionRate"`
	LifeSpan         float32     `json:"lifeSpan"`
	Velocity         float32     `json:"velocity"`
	Acceleration     float32     `json:"acceleration"`
	Variation        float32     `json:"variation"`
	NominalParticles int         `json:"nominalParticles"` // 原表声明；实际容量/消费者另行核验，不当作发射率。
	Rows             uint32      `json:"rows"`
	Columns          uint32      `json:"columns"`
	Head             bool        `json:"head"`
	Tail             bool        `json:"tail"`
	TailLength       float32     `json:"tailLength"`
	Latitude         float32     `json:"latitude"`
	Longitude        float32     `json:"longitude"`
	MidTime          float32     `json:"midTime"`
	Colors           [3][3]uint8 `json:"colors"`
	Alpha            [3]uint8    `json:"alpha"`
	Scale            [3]float32  `json:"scale"`
	HeadFrames       [3]uint32   `json:"headFrames"`
	TailFrames       [3]uint32   `json:"tailFrames"`
	AmbientSound     string      `json:"ambientSound"`
}

// WeatherFilterMode 对齐745760；自定义未知枚举使用原默认0，而非猜成透明模式。
func WeatherFilterMode(mode int) uint32 {
	switch mode {
	case 0:
		return 2
	case 1:
		return 3
	case 2:
		return 4
	case 3:
		return 5
	case 4:
		return 1
	default:
		return 0
	}
}

// ParseWeatherDefinition 完整读取视觉属性；选中行坏字段须可见拒绝，不能以零值伪装成功。
func ParseWeatherDefinition(row map[string]string) (*WeatherDefinition, error) {
	if row == nil {
		return nil, fmt.Errorf("weather: 缺少效果定义")
	}
	out := &WeatherDefinition{ID: strings.TrimSpace(row["effectid"]), AmbientSound: strings.TrimSpace(row["ambientsound"])}
	if len(out.ID) != 4 {
		return nil, fmt.Errorf("weather: 效果ID需要四字节")
	}
	var problem error
	number := func(name string) float32 {
		value, err := strconv.ParseFloat(strings.TrimSpace(row[name]), 32)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			if problem == nil {
				problem = fmt.Errorf("weather %s: 属性%s不是有限float32", out.ID, name)
			}
			return 0
		}
		return float32(value)
	}
	integer := func(name string, max int64) int64 {
		value, err := strconv.ParseInt(strings.TrimSpace(row[name]), 10, 32)
		if err != nil || value < 0 || value > max {
			if problem == nil {
				problem = fmt.Errorf("weather %s: 属性%s不是合法非负整数", out.ID, name)
			}
			return 0
		}
		return value
	}
	flag := func(name string) bool { return integer(name, 1) != 0 }
	out.AlphaMode = int(integer("alphamode", math.MaxInt32))
	out.FilterMode = WeatherFilterMode(out.AlphaMode)
	out.UseFog = flag("usefog")
	out.Height = number("height")
	out.Angles = [2]float32{number("angx"), number("angy")}
	out.EmissionRate = number("emrate")
	out.LifeSpan = number("lifespan")
	out.Velocity = number("veloc")
	out.Acceleration = number("accel")
	out.Variation = number("var")
	out.NominalParticles = int(integer("particles", math.MaxInt32))
	out.Rows = uint32(integer("texr", 65536))
	out.Columns = uint32(integer("texc", 65536))
	out.Head = flag("head")
	out.Tail = flag("tail")
	out.TailLength = number("taillen")
	out.Latitude = number("lati")
	out.Longitude = number("long")
	out.MidTime = number("midtime")
	for i, stage := range []string{"start", "mid", "end"} {
		out.Colors[i] = [3]uint8{uint8(integer("red"+stage, 255)), uint8(integer("green"+stage, 255)), uint8(integer("blue"+stage, 255))}
		out.Alpha[i] = uint8(integer("alpha"+stage, 255))
		out.Scale[i] = number("scale" + stage)
		out.HeadFrames[i] = uint32(integer("huv"+stage, math.MaxInt32))
		out.TailFrames[i] = uint32(integer("tuv"+stage, math.MaxInt32))
	}
	dir, file := strings.TrimSpace(row["texdir"]), strings.TrimSpace(row["texfile"])
	if file == "" || file == "_" || strings.ContainsAny(file, `\/:`) {
		if problem == nil {
			problem = fmt.Errorf("weather %s: 纹理名无效", out.ID)
		}
	}
	out.TexturePath = JoinPath(dir, file, "")
	if problem != nil {
		return nil, problem
	}
	if out.LifeSpan <= 0 || out.EmissionRate < 0 || out.Variation < 0 || out.MidTime < 0 || out.MidTime > 1 || out.TailLength < 0 || out.Rows == 0 || out.Columns == 0 || uint64(out.Rows)*uint64(out.Columns) > 65536 {
		return nil, fmt.Errorf("weather %s: 寿命/发射率/变化/阶段/纹理网格超出可预览范围", out.ID)
	}
	cells := out.Rows * out.Columns
	for i := 0; i < 3; i++ {
		if out.Scale[i] < 0 || out.HeadFrames[i] >= cells || out.TailFrames[i] >= cells {
			return nil, fmt.Errorf("weather %s: 阶段%d规模或UV帧越界", out.ID, i)
		}
	}
	return out, nil
}
