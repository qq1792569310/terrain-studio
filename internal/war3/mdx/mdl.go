package mdx

import "fmt"

// MDLCompilation的Binary是共享渲染AST用的经典800表示，非源模型文件原字节。
// FormatVersion单独保留文本声明，不能用内部表示误称源版本为800。
type MDLCompilation struct {
	FormatVersion uint32
	Binary        []byte
	Warnings      []string
}

// compileTerrainMDL只复用严格文本桥；源SHA仍由调用方保原文本字节身份。
func compileTerrainMDL(data []byte) ([]byte, uint32, error) {
	c, err := CompileMDL(data)
	if err != nil {
		return nil, 0, err
	}
	return c.Binary, c.FormatVersion, nil
}

func ParseMDLSource(data []byte) (*Model, error) {
	compiled, err := CompileMDL(data)
	if err != nil {
		return nil, err
	}
	model, err := ParseSourceWithObjectIDs(compiled.Binary)
	if err != nil {
		return nil, fmt.Errorf("mdl: 共享经典结构校验：%w", err)
	}
	model.SourceVersion = compiled.FormatVersion
	if compiled.FormatVersion != 800 {
		model.Warnings = append(model.Warnings, fmt.Sprintf("文本声明版本%d，按已解析经典功能转为内部800布局；源文件与版本声明未修改", compiled.FormatVersion))
	}
	model.Warnings = append(model.Warnings, compiled.Warnings...)
	return model, nil
}
func CompileMDL(data []byte) (*MDLCompilation, error) {
	entries, err := parseMDLSyntax(data)
	if err != nil {
		return nil, err
	}
	root := &mdlEntry{children: entries}
	// 原121E30初始Version为0；每个Version块只影响它之后实际读取的块。
	var sourceVersion uint32
	var out mdlBinary
	out = append(out, "MDLX"...)
	var canonicalVersion mdlBinary
	canonicalVersion.u32(800)
	out.chunk("VERS", canonicalVersion)
	seen := map[string]bool{}
	geosetIndex := int32(0)
	geosetAnimationIndex := int32(0)
	nodeIndex := int32(0)
	objectTableCount := int32(0)
	objectIDs := map[int32]bool{}
	var pivots mdlBinary
	for _, e := range entries {
		if e.token.text == "Version" {
			if err := e.allowed("FormatVersion"); err != nil {
				return nil, err
			}
			field, err := e.unique("FormatVersion")
			if err != nil {
				return nil, err
			}
			if field == nil {
				return nil, e.errorf("原Version块需要FormatVersion属性")
			}
			value, err := e.intProp("FormatVersion", 0)
			if err != nil {
				return nil, err
			}
			sourceVersion = uint32(value)
			continue
		}
		var tag string
		var payload []byte
		var encodeErr error
		switch e.token.text {
		case "Model":
			tag = "MODL"
			payload, encodeErr = mdlEncodeModel(e)
		case "Sequences":
			tag = "SEQS"
			payload, encodeErr = mdlEncodeSequences(e)
		case "GlobalSequences":
			tag = "GLBS"
			payload, encodeErr = mdlEncodeGlobals(e)
		case "Textures":
			tag = "TEXS"
			payload, encodeErr = mdlEncodeTextures(e)
		case "Materials":
			tag = "MTLS"
			payload, encodeErr = mdlEncodeMaterials(e)
		case "TextureAnims":
			tag = "TXAN"
			payload, encodeErr = mdlEncodeTextureAnimations(e)
		case "Geoset":
			tag = "GEOS"
			geometry := e
			if sourceVersion < 600 {
				copyEntry := *e
				copyEntry.children = nil
				anim := &mdlEntry{token: e.token, block: true}
				for _, p := range e.children {
					switch p.token.text {
					case "Alpha", "Color", "DropShadow":
						anim.children = append(anim.children, p)
					default:
						copyEntry.children = append(copyEntry.children, p)
					}
				}
				anim.children = append(anim.children, &mdlEntry{token: mdlToken{kind: 'w', text: "GeosetId", line: e.token.line, column: e.token.column}, head: []mdlToken{{kind: 'n', text: fmt.Sprint(geosetIndex)}}})
				raw, err := mdlEncodeGeosetAnimation(anim)
				if err != nil {
					return nil, err
				}
				out.chunk("GEOA", raw)
				geosetAnimationIndex++
				geometry = &copyEntry
			}
			payload, encodeErr = mdlEncodeGeoset(geometry)
			geosetIndex++
		case "GeosetAnim":
			tag = "GEOA"
			// 原82E430省略GeosetId时使用当前GEOA记录序号，包含旧内建GEOA。
			id, err := e.unique("GeosetId")
			if err != nil {
				return nil, err
			}
			if id == nil {
				e.children = append(e.children, &mdlEntry{token: mdlToken{kind: 'w', text: "GeosetId", line: e.token.line, column: e.token.column}, head: []mdlToken{{kind: 'n', text: fmt.Sprint(geosetAnimationIndex)}}})
			}
			payload, encodeErr = mdlEncodeGeosetAnimation(e)
			geosetAnimationIndex++
		case "PivotPoints":
			var values []byte
			values, encodeErr = mdlEncodePivots(e)
			pivots = append(pivots, values...)
		case "Bone", "Helper", "Attachment", "Light", "ParticleEmitter", "ParticleEmitter2", "RibbonEmitter", "EventObject", "CollisionShape", "SoundEmitter":
			// 原旧Position与显式PivotPoints共用root+16900数组；保持原块遇见次序。
			// 仅原五个旧入口追加，不能向PREM/PRE2/RIBB/EVTS/CLID泛化。
			if sourceVersion < 500 && (e.token.text == "Bone" || e.token.text == "Helper" || e.token.text == "Attachment" || e.token.text == "Light" || e.token.text == "SoundEmitter") {
				position, err := e.unique("Position")
				if err != nil {
					return nil, err
				}
				value := []float32{0, 0, 0}
				if position != nil {
					value, err = mdlVec(position, 3)
					if err != nil {
						return nil, err
					}
				}
				pivots.vec(value)
				copyEntry := *e
				copyEntry.children = nil
				for _, property := range e.children {
					if property != position {
						copyEntry.children = append(copyEntry.children, property)
					}
				}
				e = &copyEntry
			}
			// 原文本81DC90省略ObjectId时用当前ID表长；显式乱序ID与遇见序号不同。
			id, err := e.unique("ObjectId")
			if err != nil {
				return nil, err
			}
			if id == nil {
				e.children = append(e.children, &mdlEntry{token: mdlToken{kind: 'w', text: "ObjectId", line: e.token.line, column: e.token.column}, head: []mdlToken{{kind: 'n', text: fmt.Sprint(objectTableCount)}}})
			}
			objectID, err := e.intProp("ObjectId", 0)
			if err != nil {
				return nil, err
			}
			if objectID < 0 || objectID >= MaxAnimationNodes {
				return nil, e.errorf("ObjectId%d无法由int32节点表长安全表示", objectID)
			}
			objectIDs[objectID] = true
			if objectID >= objectTableCount {
				objectTableCount = objectID + 1
			}
			nodeIndex++
			if nodeIndex > MaxAnimationNodes {
				return nil, e.errorf("节点数量超出int32索引表示")
			}
			switch e.token.text {
			case "Bone":
				tag = "BONE"
				payload, encodeErr = mdlEncodeBone(e)
			case "Helper":
				tag = "HELP"
				payload, encodeErr = mdlEncodeHelper(e)
			case "Attachment":
				tag = "ATCH"
				payload, encodeErr = mdlEncodeAttachment(e)
			case "Light":
				tag = "LITE"
				payload, encodeErr = mdlEncodeLight(e)
			case "ParticleEmitter":
				tag = "PREM"
				payload, encodeErr = mdlEncodeParticleEmitter(e)
			case "ParticleEmitter2":
				tag = "PRE2"
				payload, encodeErr = mdlEncodeParticleEmitter2(e)
			case "RibbonEmitter":
				tag = "RIBB"
				payload, encodeErr = mdlEncodeRibbon(e)
			case "EventObject":
				tag = "EVTS"
				payload, encodeErr = mdlEncodeEvent(e)
			case "CollisionShape":
				tag = "CLID"
				payload, encodeErr = mdlEncodeCollision(e)
			case "SoundEmitter":
				tag = "SNEM"
				payload, encodeErr = mdlEncodeSoundEmitter(e)
			}
		case "Camera":
			tag = "CAMS"
			payload, encodeErr = mdlEncodeCamera(e)
		case "Sounds":
			tag = "SNDS"
			payload, encodeErr = mdlEncodeSounds(e)
		default:
			return nil, e.errorf("原1.27顶层分派不接受该块")
		}
		if encodeErr != nil {
			return nil, encodeErr
		}
		switch e.token.text {
		case "Model", "Sequences", "GlobalSequences", "Textures", "Materials", "TextureAnims", "Sounds":
			seen[e.token.text] = true
			if e.token.text != "Model" {
				if err = mdlCount(e, len(e.children)); err != nil {
					return nil, err
				}
			}
		}
		if tag != "" {
			out.chunk(tag, payload)
		}
		if len(out) > mdlMaxSourceBytes {
			return nil, e.errorf("解码表示超过64 MiB预算")
		}
	}
	if !seen["Model"] {
		// 原根固定Model头已由Ctor初始化；无需为合法纯节点文本造必需Model限制。
		var implicit mdlBinary
		implicit = append(implicit, make([]byte, 368)...)
		implicit.u32(150)
		out.chunk("MODL", implicit)
	}
	if int32(len(objectIDs)) != objectTableCount {
		return nil, fmt.Errorf("mdl: 原文本finalizer拒绝ObjectId序列缺口：ID表长%d、已定义%d项", objectTableCount, len(objectIDs))
	}
	if len(pivots) > 0 {
		out.chunk("PIVT", pivots)
	}
	var warnings []string
	var collect func(*mdlEntry)
	collect = func(e *mdlEntry) {
		warnings = append(warnings, e.warnings...)
		for _, p := range e.children {
			collect(p)
		}
	}
	collect(root)
	return &MDLCompilation{FormatVersion: sourceVersion, Binary: out, Warnings: warnings}, nil
}
