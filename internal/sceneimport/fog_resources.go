package sceneimport

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/render"
)

func (i *importer) terrainFog() (render.EnvironmentFog, error) {
	values := map[string][]string{}
	// 基础四文件同PROFILE按顺序追加；其后各层逐键选整条链。
	for n, name := range []string{`Units\MiscData.txt`, `UI\MiscData.txt`, `UI\MiscUI.txt`, `UI\SoundInfo\MiscData.txt`, `Units\MiscGame.txt`, `war3campaignMisc.txt`, `war3mapMisc.txt`} {
		body, err := i.read(name)
		if errors.Is(err, ErrMissing) {
			continue
		}
		if err != nil {
			return render.EnvironmentFog{}, err
		}
		_, profile, err := parseINIWithFog(body)
		if err != nil {
			return render.EnvironmentFog{}, fmt.Errorf("%s：%w", name, err)
		}
		for key, chain := range profile {
			if n < 4 {
				values[key] = append(values[key], chain...)
			} else {
				values[key] = chain
			}
		}
	}
	fields := map[string]string{}
	for key, chain := range values {
		if len(chain) != 0 {
			fields[key] = chain[0]
		}
	}
	first := ini{"terrainzfog": fields}
	style, err := strconv.ParseInt(strings.TrimSpace(fields["style"]), 10, 32)
	if err != nil {
		return render.EnvironmentFog{}, fmt.Errorf("TerrainZFog Style不是int32：%w", err)
	}
	fog := render.EnvironmentFog{Evaluation: render.FogEvaluationTable}
	switch style % 3 {
	case 0:
		fog.Mode = render.FogLinear
	case 1:
		fog.Mode = render.FogExp
	case 2:
		fog.Mode = render.FogExp2
	default:
		return render.EnvironmentFog{}, fmt.Errorf("TerrainZFog Style余数无法映射：%d", style%3)
	}
	if fog.Start, err = iniFloat(first, "TerrainZFog", "Start"); err != nil {
		return render.EnvironmentFog{}, err
	}
	if fog.End, err = iniFloat(first, "TerrainZFog", "End"); err != nil {
		return render.EnvironmentFog{}, err
	}
	if fog.Density, err = iniFloat(first, "TerrainZFog", "Density"); err != nil {
		return render.EnvironmentFog{}, err
	}
	parts := values["color"]
	if len(parts) < 4 {
		return render.EnvironmentFog{}, errors.New("TerrainZFog Color需要四个ARGB int32")
	}
	var color [4]byte
	for n, part := range parts[:4] {
		value, err := strconv.ParseInt(strings.TrimSpace(part), 10, 32)
		if err != nil {
			return render.EnvironmentFog{}, fmt.Errorf("TerrainZFog Color第%d项不是int32：%w", n+1, err)
		}
		color[n] = byte(value)
	}
	// 原ARGB的A保留在资源正文，雾混合只消费RGB且不改变片元alpha。
	fog.Color = [3]float32{float32(color[1]) / 255, float32(color[2]) / 255, float32(color[3]) / 255}
	return fog, nil
}
