package render

// GroundJPEGBase 返回TakeGroundJPEGTexture冻结的原像素身份；不是地表JPEG描述符时返回false。
func (asset TextureAsset) GroundJPEGBase() (AssetKey, bool) {
	if asset.modelBLP1 == nil || !asset.modelBLP1.ground {
		return AssetKey{}, false
	}
	return asset.modelBLP1.groundBase, true
}

// TakeGroundJPEGTextureWithBase 与TakeGroundJPEGTexture相同，只是原像素身份由调用者给出，首级可不带像素。
// 只用于同一编码正文此前完整解码后经GroundJPEGBase取得的身份；同字节解码必得同像素，所以描述符相同。
func TakeGroundJPEGTextureWithBase(asset TextureAsset, encoded []byte, sourceMip uint32, decodeWorkspace uint64, base AssetKey) TextureAsset {
	level := asset.Levels[0]
	asset = TakeModelBLP1Texture(asset, encoded, decodeWorkspace)
	asset.modelBLP1.sourceMip = sourceMip
	asset.modelBLP1.groundBase = base
	asset.modelBLP1.groundWidth, asset.modelBLP1.groundHeight = level.Width, level.Height
	asset.modelBLP1.ground = true
	return asset
}
