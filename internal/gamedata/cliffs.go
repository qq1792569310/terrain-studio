package gamedata

import "strings"

// CliffDefinition 是悬崖模型及材质所需的 SLK 字段。
type CliffDefinition struct {
	ModelDir, RampModelDir string
	TexturePath            string
	GroundTile, UpperTile  string
}

func (a *TerrainArt) CliffDefinition(id [4]byte) (CliffDefinition, bool) {
	if a == nil || a.Cliffs == nil {
		return CliffDefinition{}, false
	}
	row := a.Cliffs.RowFold(string(id[:]))
	if row == nil {
		return CliffDefinition{}, false
	}
	d := CliffDefinition{
		ModelDir:     strings.TrimSpace(row["cliffmodeldir"]),
		RampModelDir: strings.TrimSpace(row["rampmodeldir"]),
		TexturePath:  JoinPath(row["texdir"], row["texfile"], ".blp"),
		GroundTile:   strings.TrimSpace(row["groundtile"]),
		UpperTile:    strings.TrimSpace(row["uppertile"]),
	}
	return d, d.ModelDir != "" && d.TexturePath != ""
}
