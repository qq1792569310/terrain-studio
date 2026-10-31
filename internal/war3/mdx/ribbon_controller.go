package mdx

import "math"

// ribbonControllerHold是V3锁帧位，放在原控制器低字节标志之外；随flags进入clockHash与克隆。
const ribbonControllerHold = 0x10000

func (c *RibbonModelCandidate) SetPlayback(in ModelPlaybackInput) error {
	if err := c.valid(); err != nil {
		return err
	}
	v := c.next.controller
	d := c.next.definition
	if in.Sequence != nil {
		seq := *in.Sequence
		if seq < -1 || seq < 0 && d.info.CompiledSequenceCount != 0 || seq >= int32(d.info.CompiledSequenceCount) {
			return c.reject(riberr("选中序列越界"))
		}
		if seq != v.sequence {
			v.sequence = seq
			v.flags &^= 5
			if seq >= 0 {
				v.frame = d.sequences[seq].Start
			} else {
				v.frame = 0
			}
		}
	}
	if in.FrameMS != nil {
		if v.sequence < 0 || *in.FrameMS < d.sequences[v.sequence].Start || *in.FrameMS > d.sequences[v.sequence].End {
			return c.reject(riberr("局部帧越界"))
		}
		v.frame = *in.FrameMS
		v.flags &^= 1
	}
	if in.Speed != nil {
		if !classicFinite(*in.Speed) {
			return c.reject(riberr("倍率非有限"))
		}
		v.speed = *in.Speed
	}
	if in.Paused != nil {
		if *in.Paused {
			v.flags |= 8
		} else {
			v.flags &^= 8
		}
	}
	if in.Hold != nil {
		if *in.Hold {
			v.flags |= ribbonControllerHold
		} else {
			v.flags &^= ribbonControllerHold
		}
	}
	if in.GlobalElapsedMS != nil {
		v.previewGlobal = *in.GlobalElapsedMS
		for i, p := range d.globals {
			v.globals[i] = 0
			if p != 0 {
				v.globals[i] = *in.GlobalElapsedMS % p
			}
		}
		v.flags &^= 1
	}
	c.next.controller = v
	return nil
}
func (c *RibbonModelCandidate) AdvanceAnimation(in ModelAnimationInput) error {
	if err := c.valid(); err != nil {
		return err
	}
	if (in.AnimationCurrentMS == nil) == (in.IncrementMS == nil) {
		return c.reject(riberr("动画时间须恰一个入口"))
	}
	v := &c.next.controller
	now := v.lastMS
	if in.AnimationCurrentMS != nil {
		now = *in.AnimationCurrentMS
	} else {
		now += uint32(*in.IncrementMS)
	}
	delta := int32(now - v.lastMS)
	v.lastMS = now
	if v.flags&0x20 != 0 {
		delta = 0
		v.flags &^= 0x20
	}
	if v.flags&8 != 0 {
		delta = 0
	}
	v.pre2Delta = float32(float64(float32(delta)) * float64(float32(.001)))
	value := float64(float32(delta)) * float64(v.speed)
	if value < 0 {
		value -= .5
	} else {
		value += .5
	}
	if value < math.MinInt32 || value > math.MaxInt32 {
		return c.reject(riberr("动画整数增量越界"))
	}
	step := int32(value)
	for i, p := range c.next.definition.globals {
		v.globals[i] += uint32(step)
		if p == 0 {
			v.globals[i] = 0
		} else {
			v.globals[i] %= p
		}
	}
	v.previewGlobal += uint32(step)
	// 锁帧对象（R82／R85死亡外观）停在所选帧，不按循环标志回绕；与无RIBB模型的冻结时钟一致。
	if v.sequence >= 0 && v.flags&ribbonControllerHold == 0 {
		seq := c.next.definition.sequences[v.sequence]
		frame := int32(uint32(v.frame) + uint32(step))
		duration := seq.End - seq.Start
		if seq.Flags&1 != 0 {
			frame = min(max(frame, seq.Start), seq.End)
		} else if duration > 0 {
			frame = seq.Start + int32(uint32(frame-seq.Start)%uint32(duration))
		}
		v.frame = frame
	}
	return nil
}
