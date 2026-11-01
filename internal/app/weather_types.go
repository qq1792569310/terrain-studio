package app

// WeatherControl是有序Native运行输入，不写地图作者天气字段。
type WeatherControl struct {
	ExpectedSimulationRevision uint64
	Initial                    *WeatherInitial     `json:",omitempty"`
	Add                        *WeatherAdd         `json:",omitempty"`
	Enable                     *WeatherEnable      `json:",omitempty"`
	Remove                     *WeatherRemove      `json:",omitempty"`
	Host                       *WeatherHostControl `json:",omitempty"`
}

type WeatherInitial struct {
	EmptyPoolSeed          uint32
	TextureRelativeQuality uint32
}

type WeatherAdd struct {
	RectNative      [4]float32
	EffectID        string
	NewEmitterSeeds []uint32
}

type WeatherEnable struct {
	Handle  uint64
	Enabled bool
}

type WeatherRemove struct{ Handle uint64 }

type WeatherHostControl struct {
	ManagerGate      bool
	PresentedGridIDs []uint32
	EmissionQuality  float32
	UseOwnerStep     bool
	Step             *float32 `json:",omitempty"`
}

type WeatherReceipt struct {
	DocID                                      string
	BaseSimulationRevision, SimulationRevision uint64
	SampleSerial, InputOrder, Handle           uint64
	Changed, Stepped                           bool
	Diagnostics                                []string
}

// WeatherSnapshot只读当前接纳状态；实际draw和呈现由Render的同sample票据证明。
type WeatherSnapshot struct {
	Initialized, ManagerCreated, ManagerGate, UseOwnerStep bool
	EmissionQuality                                        float32
	Bounds                                                 [4]float32
	GridCount, GridQ0Count, GridQ1Count                    uint32
	RegionCount, EmitterCount, AliveCount                  uint64
	InputOrder, SampleSerial                               uint64
	MapWeatherShown                                        bool // R85d：terrain.view ShowMapWeather预览打开
}
