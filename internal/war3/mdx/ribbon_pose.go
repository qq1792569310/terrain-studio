package mdx

func (c *RibbonModelCandidate) Publish(input ModelPoseInput, hooks ModelPublishHooks) error {
	if err := c.valid(); err != nil {
		return err
	}
	if c.calls >= c.quote.MaxPoseCalls {
		return c.reject(ErrRibbonBudget)
	}
	d := c.next.definition
	if input.NodeDomain != ClassicNodeGameArithmetic && (d.info.Dependencies.Attachments || d.info.Dependencies.PREM || d.info.Dependencies.LocalLights || d.info.Dependencies.Events || d.info.Dependencies.Sounds) {
		return c.reject(ErrRibbonUnsupported)
	}
	if d.info.CameraDependent && !input.Camera.Present {
		return c.reject(riberr("发布缺原相机"))
	}
	if input.Camera.Present && (!classicFinite(input.Camera.Eye[:]...) || !classicFinite(input.Camera.Target[:]...) || !classicFinite(input.Camera.Direction[:]...)) {
		return c.reject(riberr("相机非有限"))
	}
	root, err := nativeNodePrepareRoot(nativeNodeExport(nativeNodeMatrix(input.InstanceWorld)))
	if err != nil {
		return c.reject(err)
	}
	if !validClassicNodeDomain(input.NodeDomain) || c.next.nodeDomainBound && c.next.nodeDomain != input.NodeDomain {
		return c.reject(riberr("节点执行域无效或实例已绑定另一域"))
	}
	if !validPRE2VisibilityDomain(input.VisibilityDomain) || c.next.visibilityDomainBound && c.next.visibilityDomain != input.VisibilityDomain {
		return c.reject(riberr("显隐执行域无效或实例已绑定另一域"))
	}
	if !validRIBBVisibilityDomain(input.RibbonVisibilityDomain) || c.next.ribbonVisibilityDomainBound && c.next.ribbonVisibilityDomain != input.RibbonVisibilityDomain {
		return c.reject(riberr("Ribbon显隐执行域无效或实例已绑定另一域"))
	}
	if !validRIBBScalarDomain(input.RibbonScalarDomain) || c.next.ribbonScalarDomainBound && c.next.ribbonScalarDomain != input.RibbonScalarDomain {
		return c.reject(riberr("Ribbon标量执行域无效或实例已绑定另一域"))
	}
	if !validRIBBTextureSlotDomain(input.RibbonTextureSlotDomain) || c.next.ribbonTextureSlotDomainBound && c.next.ribbonTextureSlotDomain != input.RibbonTextureSlotDomain {
		return c.reject(riberr("Ribbon纹理槽执行域无效或实例已绑定另一域"))
	}
	c.next.nodeDomain, c.next.nodeDomainBound = input.NodeDomain, true
	c.next.visibilityDomain, c.next.visibilityDomainBound = input.VisibilityDomain, true
	c.next.ribbonVisibilityDomain, c.next.ribbonVisibilityDomainBound = input.RibbonVisibilityDomain, true
	c.next.ribbonScalarDomain, c.next.ribbonScalarDomainBound = input.RibbonScalarDomain, true
	c.next.ribbonTextureSlotDomain, c.next.ribbonTextureSlotDomainBound = input.RibbonTextureSlotDomain, true
	c.busy = true
	defer func() { c.busy = false }()
	c.calls++
	p := &ModelPublication{world: input.InstanceWorld, camera: input.Camera, scalarPreF: c.next.controller.flags&1 != 0}
	p.info.NodeDomain = input.NodeDomain
	p.info.VisibilityDomain = input.VisibilityDomain
	p.info.RibbonVisibilityDomain = input.RibbonVisibilityDomain
	p.info.RibbonScalarDomain = input.RibbonScalarDomain
	p.info.RibbonTextureSlotDomain = input.RibbonTextureSlotDomain
	p.info.VisualSequence = c.next.controller.sequence
	p.info.VisualFrameMS = c.next.controller.frame
	p.info.LastPoseStamp = c.next.stamp
	p.info.PosePublished = true
	context := NativeNodeContext{Root: NativeNodeRootState{Scale: root.scale, Translation: root.translation}}
	if input.Camera.Present {
		eye, target := [3]float64{}, [3]float64{}
		for i := 0; i < 3; i++ {
			eye[i] = float64(input.Camera.Eye[i])
			target[i] = float64(input.Camera.Target[i])
			context.CameraDirection[i] = float64(input.Camera.Direction[i])
		}
		context.CameraPosition = &eye
		context.CameraTarget = &target
	}
	time := ClassicTime{Sequence: c.next.controller.sequence, FrameMS: c.next.controller.frame}
	if input.NodeDomain == ClassicNodeGameArithmetic {
		next, pose, e := d.nodePose.Prepare(c.next.nodeHints, NodePosePrepareInput{Stamp: c.next.stamp, Key: c.next.key, NodeDomain: input.NodeDomain, Time: time, GlobalFrames: c.next.controller.globals, InstanceWorld: input.InstanceWorld, Camera: input.Camera, PreF: p.scalarPreF})
		if e != nil {
			return c.reject(e)
		}
		c.next.nodeHints, p.nodePose = next, pose
		p.globals, p.stacks, p.worlds = pose.body.globals, pose.body.stacks, pose.body.worlds
	} else {
		p.globals = ribbonCopy(c.next.controller.globals)
		p.stacks, p.worlds = make([]nativeNodeMatrix, len(d.nodes)), make([]nativeNodeMatrix, len(d.nodes))
	}
	for _, i := range d.order {
		if p.nodePose != nil {
			continue
		}
		n := d.nodes[i]
		parent, pivot := root.world, [3]float32{}
		if n.parent >= 0 {
			parent, pivot = p.stacks[n.parent], d.nodes[n.parent].pivot
		}
		t := ribTrackTime(n.trs.translation, time, p.globals)
		s := ribTrackTime(n.trs.scaling, time, p.globals)
		r := ribTrackTime(n.trs.rotation, time, p.globals)
		translation := n.trs.translation.nodeVector(t, d.sequences, d.globals, [3]float32{}, input.NodeDomain)
		scale := n.trs.scaling.nodeVector(s, d.sequences, d.globals, [3]float32{1, 1, 1}, input.NodeDomain)
		q, rotationWrite := n.trs.rotation.nodeRotationSample(r, d.sequences, d.globals, input.NodeDomain)
		var rotation nativeNodeMatrix
		if rotationWrite {
			rotation = classicMatrix16(classicQuaternion48(q))
		}
		stack, world, e := nativeNodeTransformPreparedForNodeDomain(parent, n.pivot, pivot, translation, scale, q, n.flags, context, &root.basis, &rotation, input.NodeDomain, rotationWrite)
		if e != nil {
			return c.reject(e)
		}
		p.stacks[i], p.worlds[i] = stack, world
	}
	if c.next.controller.flags&0x80 != 0 {
		if !c.ringsOwned {
			for i, r := range c.next.rings {
				c.next.rings[i] = r.clone()
			}
			c.ringsOwned = true
		}
		for call, node := range d.postorder {
			if ordinal := d.pre2ByNode[node]; ordinal >= 0 {
				if hooks.PublishPRE2Node == nil {
					return c.reject(riberr("缺真实PRE2单node消费者"))
				}
				angle := p2store(p2mul(p2f(1.5707963705062866), p2f(1)))
				rot, e := p2zRotation(angle)
				if e != nil {
					return c.reject(e)
				}
				token := &ModelNodePublication{info: ModelNodePublicationInfo{RibbonFrameStamp: c.next.stamp, Key: c.next.key, SourceSHA: d.info.SourceSHA, RibbonDefinitionKey: d.info.Key, SourceNode: uint32(node), SourceOrdinal: uint32(ordinal), NativeKind: 5, NodeDomain: input.NodeDomain, VisibilityDomain: input.VisibilityDomain, CallOrdinal: uint32(call), PublishSerial: c.next.stamp.PosePublishSerial}, candidate: c, definition: d, sequence: time.Sequence, frame: time.FrameMS, globals: p.globals, flags: c.next.controller.flags, delta: c.next.controller.pre2Delta, world: p2multiply48(classicMatrix48(p.stacks[node]), rot), sortCenter: p2sortCenter(classicMatrix48(root.world), d.nodes[node].pivot), active: true}
				e = hooks.PublishPRE2Node(token)
				token.active = false
				token.candidate = nil
				if e != nil {
					return c.reject(e)
				}
				if !token.consumed {
					return c.reject(riberr("PRE2回调未消费真实node"))
				}
			}
			if ordinal := d.ribbonByNode[node]; ordinal >= 0 {
				if hooks.ReadRibbonTick == nil {
					return c.reject(riberr("缺真实Ribbon DWORD源"))
				}
				r := c.next.rings[ordinal]
				r.nodeDomain = input.NodeDomain
				r.publishProperties(d.emitters[ordinal], c.next.controller, d.sequences, d.globals, input.RibbonVisibilityDomain, input.RibbonScalarDomain, input.RibbonTextureSlotDomain)
				r.world(classicMatrix48(p.stacks[node]))
				// Node0的扩展数路径不能接纳非有限高度；只在真实insert门前拒绝本候选。
				if input.RibbonScalarDomain == RIBBScalarGame && input.NodeDomain == ClassicNodeLegacy && r.flags&3 == 3 && r.ready && !classicFinite(r.above, r.below) {
					return c.reject(ErrRibbonUnsupported)
				}
				r.pivotWorld = p2sortCenter(classicMatrix48(root.world), d.emitters[ordinal].public.SourcePivot)
				tick, e := hooks.ReadRibbonTick()
				if e != nil {
					return c.reject(e)
				}
				if e = r.step(tick, input.RibbonTextureSlotDomain); e != nil {
					return c.reject(e)
				}
			}
		}
	}
	c.next.controller.flags |= 1
	c.next.publication = p
	return nil
}

// 只替换选中global槽的实际时刻；原Classic曲线/分母和nil分支不改。
func ribTrackTime(t *classicTrack, time ClassicTime, globals []uint32) ClassicTime {
	if t != nil && t.global >= 0 && int(t.global) < len(globals) {
		time.GlobalElapsedMS = globals[t.global]
	}
	return time
}
