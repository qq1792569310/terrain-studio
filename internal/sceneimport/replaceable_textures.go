package sceneimport

// 仅最终纹理名为空时使用的非队色默认路径；31选夏树是V3兼容政策。
func modelReplaceablePath(id uint32) string {
	switch id {
	case 11:
		return "ReplaceableTextures/Cliff/Cliff0"
	case 31:
		return "ReplaceableTextures/LordaeronTree/LordaeronSummerTree"
	case 32:
		return "ReplaceableTextures/AshenvaleTree/AshenTree"
	case 33:
		return "ReplaceableTextures/BarrensTree/BarrensTree"
	case 34:
		return "ReplaceableTextures/NorthrendTree/NorthTree"
	case 35:
		return "ReplaceableTextures/Mushroom/MushroomTree"
	case 36:
		return "ReplaceableTextures/RuinsTree/RuinsTree"
	case 37:
		return "ReplaceableTextures/OutlandMushroomTree/MushroomTree"
	}
	return ""
}
