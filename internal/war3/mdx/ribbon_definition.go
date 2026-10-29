package mdx

// 定义只持冻结的源与编译目录；动态环及发布缓存属于模型实例。
type RibbonDefinition struct {
	info                     RibbonDefinitionInfo
	emitters                 []ribbonEmitterDefinition
	layers                   [][]RibbonLayerDefinition
	textures                 []RibbonTextureRequirement
	sequences                []ClassicSequenceInfo
	globals, sourceGlobals   []uint32
	nodes                    []classicNode
	order, postorder         []int
	ribbonByNode, pre2ByNode []int32
	nodePose                 *NodePoseDefinition
}
type ribbonEmitterDefinition struct {
	public RibbonEmitterDefinition
	tracks [6]*classicTrack
}

func (d *RibbonDefinition) Info() RibbonDefinitionInfo {
	if d == nil {
		return RibbonDefinitionInfo{}
	}
	return d.info
}
func (d *RibbonDefinition) Emitters() []RibbonEmitterDefinition {
	if d == nil {
		return nil
	}
	out := make([]RibbonEmitterDefinition, len(d.emitters))
	for i := range out {
		out[i] = d.emitters[i].public
	}
	return out
}
func (d *RibbonDefinition) Sequences() []ClassicSequenceInfo {
	if d == nil {
		return nil
	}
	return ribbonCopy(d.sequences)
}
func (d *RibbonDefinition) GlobalSequences() []uint32 {
	if d == nil {
		return nil
	}
	return ribbonCopy(d.sourceGlobals)
}
func (d *RibbonDefinition) TextureRequirements() []RibbonTextureRequirement {
	if d == nil {
		return nil
	}
	return ribbonCopy(d.textures)
}
func (d *RibbonDefinition) MaterialLayers(ordinal uint32) ([]RibbonLayerDefinition, error) {
	if d == nil || uint64(ordinal) >= uint64(len(d.layers)) {
		return nil, riberr("材质源序越界")
	}
	return ribbonCopy(d.layers[ordinal]), nil
}
