package gamedata

// BlightTexture 返回经典地图底图对应的静态腐地贴图。
// 映射与项目参考 mdx-m3-viewer map.ts 的 blights 表一致，所有路径已用
// 经典客户端 TerrainArt\Blight 目录验证。未知底图不猜测为洛丹伦。
func BlightTexture(tileset byte) string {
	files := map[byte]string{
		'A': "Ashen", 'B': "Barrens", 'C': "Felwood", 'D': "Cave",
		'F': "Lordf", 'G': "Dungeon", 'I': "Ice", 'J': "DRuins",
		'K': "Citadel", 'L': "Lords", 'N': "North", 'O': "Outland",
		'Q': "VillageFall", 'V': "Village", 'W': "Lordw",
		'X': "Village", 'Y': "Village", 'Z': "Ruins",
	}
	name := files[tileset]
	if name == "" {
		return ""
	}
	return `TerrainArt\Blight\` + name + "_Blight.blp"
}
