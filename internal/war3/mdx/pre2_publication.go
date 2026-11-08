package mdx

import "math"

// 只接真实后序回调中的opaque token；不接可伪造setter正文或回放过期发布。
func (s *PRE2System) PublishModelNode(key PRE2ModelKey, node *ModelNodePublication) error {
	if s == nil || node == nil || !node.active || node.consumed || node.candidate == nil || !node.candidate.busy || node.info.NativeKind != 5 {
		return p2err("单node发布token不在真实同步调用域")
	}
	if key.DocID != node.info.Key.DocID || key.ModelInstanceID != node.info.Key.ModelInstanceID || key.Generation != node.info.Key.Generation {
		return p2err("单node模型身份不符")
	}
	if s.stamp.DocID != node.info.DocID || s.stamp.Revision != node.info.Revision || s.stamp.TerrainOrder != node.info.TerrainOrder || s.stamp.SimulationRevision != node.info.SimulationRevision || s.stamp.SampleSerial != node.info.SampleSerial || s.stamp.CameraRevision != node.info.CameraRevision {
		return p2err("单node不是PRE2候选的共同事件")
	}
	m := s.getModel(key)
	if m == nil || m.retired || m.definition.info.SourceSHA != node.info.SourceSHA || m.definition.info.Format != node.definition.info.Format || m.definition.info.Target != node.definition.info.Target {
		return p2err("单node源或实例不符")
	}
	ord := node.info.SourceOrdinal
	if int(ord) >= len(m.emitters) || m.definition.emitters[ord].public.NodeIndex != node.info.SourceNode {
		return p2err("单node源序不符")
	}
	e := s.getEmitter(m.emitters[ord])
	if e == nil {
		return p2err("单node物理槽缺失")
	}
	if !validClassicNodeDomain(node.info.NodeDomain) || !node.candidate.next.nodeDomainBound || node.candidate.next.nodeDomain != node.info.NodeDomain || m.nodeDomainBound && m.nodeDomain != node.info.NodeDomain {
		return p2err("单node执行域不符")
	}
	if !validPRE2VisibilityDomain(node.info.VisibilityDomain) || !node.candidate.next.visibilityDomainBound || node.candidate.next.visibilityDomain != node.info.VisibilityDomain || m.visibilityDomainBound && m.visibilityDomain != node.info.VisibilityDomain {
		return p2err("单node显隐执行域不符")
	}
	m = s.writableModel(key, m)
	e = s.writableEmitter(e.id)
	m.nodeDomain, m.nodeDomainBound = node.info.NodeDomain, true
	m.visibilityDomain, m.visibilityDomainBound = node.info.VisibilityDomain, true
	e.nodeDomain = node.info.NodeDomain
	e.visibilityDomain = node.info.VisibilityDomain
	if e.flags&0x800 == 0 && math.Abs(float64(node.delta)) >= math.Ldexp(1, -22) {
		if err := s.reserveDirectory(&s.active, 1); err != nil {
			return err
		}
	}
	s.detachEmitterState(e)
	source := m.definition.emitters[ord]
	p := source.properties
	values := [8]float32{e.parameters.speed, e.parameters.variation, p.Latitude, e.parameters.gravity, e.parameters.rate, e.parameters.length, e.parameters.width, 0}
	speedWrite, variationWrite := false, false
	latitudeWrite := false
	gravityWrite := false
	rateWrite := false
	lengthWrite, widthWrite := false, false
	if e.flags&1 != 0 {
		values[7] = 1
	}
	for i, t := range source.tracks {
		if i == 0 {
			time := ribTrackTime(t, ClassicTime{Sequence: node.sequence, FrameMS: node.frame}, node.globals)
			values[i], speedWrite = m.definition.sampleParameter(t, time, node.flags&1 != 0, &e.modelTrackCache[0])
			continue
		}
		if i == 1 {
			time := ribTrackTime(t, ClassicTime{Sequence: node.sequence, FrameMS: node.frame}, node.globals)
			values[i], variationWrite = m.definition.sampleParameter(t, time, node.flags&1 != 0, &e.modelTrackCache[1])
			continue
		}
		if i == 2 {
			time := ribTrackTime(t, ClassicTime{Sequence: node.sequence, FrameMS: node.frame}, node.globals)
			values[i], latitudeWrite = m.definition.sampleParameter(t, time, node.flags&1 != 0, &e.modelTrackCache[2])
			continue
		}
		if i == 3 {
			time := ribTrackTime(t, ClassicTime{Sequence: node.sequence, FrameMS: node.frame}, node.globals)
			values[i], gravityWrite = m.definition.sampleParameter(t, time, node.flags&1 != 0, &e.modelTrackCache[3])
			continue
		}
		if i == 4 {
			time := ribTrackTime(t, ClassicTime{Sequence: node.sequence, FrameMS: node.frame}, node.globals)
			values[i], rateWrite = m.definition.sampleParameter(t, time, node.flags&1 != 0, &e.modelTrackCache[4])
			continue
		}
		if i == 5 {
			time := ribTrackTime(t, ClassicTime{Sequence: node.sequence, FrameMS: node.frame}, node.globals)
			values[i], lengthWrite = m.definition.sampleParameter(t, time, node.flags&1 != 0, &e.modelTrackCache[5])
			continue
		}
		if i == 6 {
			time := ribTrackTime(t, ClassicTime{Sequence: node.sequence, FrameMS: node.frame}, node.globals)
			values[i], widthWrite = m.definition.sampleParameter(t, time, node.flags&1 != 0, &e.modelTrackCache[6])
			continue
		}
		if i == 7 && node.info.VisibilityDomain == PRE2VisibilityGame {
			time := ribTrackTime(t, ClassicTime{Sequence: node.sequence, FrameMS: node.frame}, node.globals)
			values[i] = m.definition.gameVisibility(t, time, node.flags&1 != 0, &e.modelTrackCache[7])
			continue
		}
		if i == 7 && (t == nil || t.compiledCount == 0) {
			values[i] = 1
			continue
		}
		v, _, write := ribbonSample(t, node.sequence, node.frame, node.globals, m.definition.globals, m.definition.sequences, node.flags&1 != 0, false, &e.modelTrackCache[i])
		if write {
			values[i] = v[0]
		} else if t == nil || t.compiledCount == 0 {
			switch i {
			case 3:
				values[i] = p.Gravity
			case 5:
				values[i] = p.Length
			case 6:
				values[i] = p.Width
			}
		}
		if !p2finite(values[i]) {
			return p2err("单node参数非有限")
		}
	}
	e.flags &^= 1
	if values[7] > 0 && p.Squirt == 0 {
		e.flags |= 1
	}
	if rateWrite {
		if values[4] > 0 {
			if e.parameters.rate == 0 && p.Squirt != 0 {
				e.flags |= 0x20
			}
			e.parameters.rate = values[4]
		} else {
			e.parameters.rate = 0
		}
	}
	if variationWrite {
		e.parameters.variation = values[1]
	}
	if speedWrite {
		e.parameters.speed = values[0]
	}
	if latitudeWrite {
		e.parameters.latitude = p2latitude(values[2])
	}
	if gravityWrite {
		e.parameters.gravity = values[3]
	}
	if widthWrite {
		e.parameters.width = values[6]
	}
	if lengthWrite {
		e.parameters.length = values[5]
	}
	if err := s.publishNodeRuntime(e, node.world, node.sortCenter, node.delta); err != nil {
		return err
	}
	m.time = ClassicTime{Sequence: node.sequence, FrameMS: node.frame}
	m.published = true
	node.consumed = true
	return nil
}
