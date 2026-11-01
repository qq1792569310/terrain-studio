package sceneimport

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/w3i"
)

// R85d：w3i勾地形雾取w3i五值（颜色B、G、R字节÷255），否则TerrainZFog链；都取不到时开图照常，只记MapFog诊断。
func TestR85dMapFogSource(t *testing.T) {
	// 真实图3A281DE1：w3i bgra=[255 255 0 255]，main里SetTerrainFogEx(0, 5000.0, 10000.0, 100.000, 0.000, 1.000, 1.000)。
	env := &w3i.Environment{Flags: w3i.HasTerrainFog, FogStyle: 0, FogStart: 5000, FogEnd: 10000, FogDensity: 100, FogBGRA: [4]byte{255, 255, 0, 255}}
	i, _ := r3Importer(resourceMap{"war3mapmisc.txt": []byte(r68FogProfile)})
	p := &Prepared{}
	i.mapFog(p, env)
	want := render.EnvironmentFog{Mode: render.FogLinear, Evaluation: render.FogEvaluationTable, Start: 5000, End: 10000, Density: 100, Color: [3]float32{0, 1, 1}}
	if p.MapFogOrigin != MapFogW3I || p.MapFog != want || len(p.Unsupported) != 0 {
		t.Fatal("w3i地形雾未优先或颜色字节序不对", p.MapFogOrigin, p.MapFog)
	}
	env.Flags = 0
	p = &Prepared{}
	i.mapFog(p, env)
	if p.MapFogOrigin != MapFogTerrainZFog || p.MapFog.Start != 3000 || p.MapFog.End != 5000 || p.MapFog.Mode != render.FogLinear {
		t.Fatal("未勾地形雾时未回TerrainZFog链", p.MapFogOrigin, p.MapFog)
	}
	// R41等夹具：TerrainZFog Style为空。原来阻断开图，现在只记诊断。
	broken, _ := r3Importer(resourceMap{"war3mapmisc.txt": []byte("[TerrainZFog]\nStyle=\nStart=0\nEnd=1000\nDensity=0\nColor=255,0,0,0\n")})
	p = &Prepared{}
	broken.mapFog(p, env)
	if p.MapFogOrigin != "" || p.MapFog != (render.EnvironmentFog{}) || len(p.Unsupported) != 1 || p.Unsupported[0].TypeID != "MapFog" || !strings.Contains(p.Unsupported[0].Reason, "Style") {
		t.Fatal("坏地图雾未降为诊断", p.MapFogOrigin, p.Unsupported)
	}
	env.Flags, env.FogStyle = w3i.HasTerrainFog, -1
	p = &Prepared{}
	i.mapFog(p, env)
	if p.MapFogOrigin != "" || len(p.Unsupported) != 1 {
		t.Fatal("w3i雾样式未声明时未记诊断")
	}
}

// R85d：全图天气取w3e整图矩形排在前，区域天气按w3r文件序；没有w3r时只有全图天气。
func TestR85dMapWeatherEntries(t *testing.T) {
	var regions bytes.Buffer
	_ = binary.Write(&regions, binary.LittleEndian, [2]uint32{5, 2})
	for _, g := range []struct {
		rect    [4]float32
		name    string
		weather string
	}{{[4]float32{-512, -512, 512, 512}, "无天气", "\x00\x00\x00\x00"}, {[4]float32{0, 0, 1024, 2048}, "雪区", "SNbs"}} {
		_ = binary.Write(&regions, binary.LittleEndian, g.rect)
		regions.WriteString(g.name + "\x00")
		_ = binary.Write(&regions, binary.LittleEndian, int32(0))
		regions.WriteString(g.weather + "\x00")
		regions.Write([]byte{0, 0, 0, 0xff})
	}
	i, _ := r3Importer(resourceMap{"war3map.w3r": regions.Bytes()})
	i.sources = map[string]ResourceSource{}
	p := &Prepared{Terrain: editdoc.TerrainSeed{Width: 97, Height: 193, CenterX: -4096, CenterY: -12288}}
	i.mapWeather(p, &w3i.Environment{WeatherID: [4]byte{'R', 'A', 'h', 'r'}})
	if len(p.MapWeather) != 2 || p.MapWeather[0] != (MapWeather{Rect: [4]float32{-4096, -12288, 8192, 12288}, Effect: [4]byte{'R', 'A', 'h', 'r'}, Region: -1}) || p.MapWeather[1] != (MapWeather{Rect: [4]float32{0, 0, 1024, 2048}, Effect: [4]byte{'S', 'N', 'b', 's'}, Region: 1}) || len(p.Unsupported) != 0 {
		t.Fatal("地图天气条目或顺序不对", p.MapWeather, p.Unsupported)
	}
	none, _ := r3Importer(resourceMap{})
	p = &Prepared{}
	none.mapWeather(p, &w3i.Environment{})
	if len(p.MapWeather) != 0 || len(p.Unsupported) != 0 {
		t.Fatal("无天气地图出现条目或诊断")
	}
}
