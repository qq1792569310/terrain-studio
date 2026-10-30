package weather

import (
	"math"
	"math/big"
	"slices"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func carryValue(quality, rateDT, old float32) float32 {
	// 19D9C0的x87乘加到原fstp才落f32，不在乘法后额外存储。
	f := func(v float32) *big.Float {
		return new(big.Float).SetPrec(64).SetMode(big.ToNearestEven).SetFloat64(float64(v))
	}
	value := new(big.Float).SetPrec(64).SetMode(big.ToNearestEven).Mul(f(quality), f(rateDT))
	value.Add(value, f(old))
	out, _ := value.Float32()
	return out
}
func requestDomain(value float32) bool { return finite(value) && value >= 0 && float64(value) < 0x1p32 }

type poolGrowth struct {
	e           *emitter
	particles   []Particle
	alive, free []uint32
}

func (s *System) Host(stamp Stamp, input HostInput) (HostResult, error) {
	var out HostResult
	if err := s.accepts(stamp); err != nil {
		return out, err
	}
	if !finite(input.EmissionQuality) || input.EmissionQuality < 0 || input.Step != nil && !finite(*input.Step) {
		return out, inputError("宿主秒差／出生质量无效")
	}
	seen := make(map[GridID]bool, len(input.Presented))
	for _, id := range input.Presented {
		if uint64(id) >= uint64(len(s.grids)) || seen[id] {
			return out, inputError("呈现格越界或重复")
		}
		seen[id] = true
	}
	var growth []poolGrowth
	step := s.manager && input.ManagerGate && input.Step != nil
	if step {
		dt := *input.Step
		if dt < 0 {
			dt = 0
		} else if dt > .5 {
			dt = .5
		}
		// 所有转换和所需池先核完／备完，失败不能消耗任一随机流或推进前面的实例。
		for _, id := range input.Presented {
			for _, e := range s.grids[id].emitters {
				flags := e.flags | 1
				if math.Abs(float64(*input.Step)) < 0x1p-22 {
					flags |= 0x80
				}
				if flags&3 == 3 || flags&0x20 != 0 {
					desiredValue := float32(float32(e.rate*math.Float32frombits(0x3f933333)) * e.profile.info.Definition.LifeSpan)
					if !requestDomain(desiredValue) {
						return out, inputError("原池容量转换超出uint32域")
					}
					desired := unsigned(desiredValue)
					if uint64(desired) > uint64(len(e.particles)) {
						g := poolGrowth{e: e, particles: make([]Particle, int(desired)), alive: make([]uint32, len(e.alive), int(desired)), free: make([]uint32, len(e.free), int(desired))}
						copy(g.particles, e.particles)
						copy(g.alive, e.alive)
						copy(g.free, e.free)
						for i := len(e.particles); i < int(desired); i++ {
							g.free = append(g.free, uint32(i))
						}
						growth = append(growth, g)
					}
				}
				if flags&0x180 == 0 {
					if flags&0x20 != 0 && !requestDomain(float32(input.EmissionQuality*e.rate)) {
						return out, inputError("一次出生请求超出uint32域")
					}
					if flags&3 == 3 && !requestDomain(carryValue(input.EmissionQuality, float32(e.rate*dt), e.carry)) {
						return out, inputError("连续出生累计超出uint32域")
					}
				}
			}
		}
	}
	out.Changed = s.gate != input.ManagerGate || math.Float32bits(s.quality) != math.Float32bits(input.EmissionQuality) || !slices.Equal(s.presented, input.Presented)
	for _, id := range s.presented {
		s.grids[id].presented = false
	}
	s.presented = append(s.presented[:0], input.Presented...)
	for _, id := range s.presented {
		s.grids[id].presented = true
	}
	s.gate = input.ManagerGate
	s.quality = input.EmissionQuality
	for _, g := range growth {
		g.e.particles, g.e.alive, g.e.free = g.particles, g.alive, g.free
	}
	if step {
		for _, id := range s.presented {
			for _, e := range s.grids[id].emitters {
				// 745840：present→发布transform／非零步→帧尾。真实零步也经过帧尾。
				e.flags |= 1
				e.published = e.transform
				if math.Abs(float64(*input.Step)) >= 0x1p-22 {
					e.flags |= 0x40
					e.step(*input.Step, s.quality, &s.emptyRandom)
					e.flags |= 0x800
				} else {
					e.flags |= 0x80
				}
				if e.flags&0x40 == 0 {
					e.step(*input.Step, s.quality, &s.emptyRandom)
				}
				e.flags &^= 0xC0
			}
		}
		out.Stepped = true
		out.Changed = true
	}
	s.stamp = stamp
	out.Stamp = stamp
	info := s.Info()
	out.EmitterCount = info.EmitterCount
	out.AliveCount = info.AliveCount
	return out, nil
}
func (e *emitter) spawn(dt float32) Particle {
	p := Particle{Age: float32(unitWord(e.random.next()) * dt)}
	y, x := signedWord(e.random.next()), signedWord(e.random.next())
	p.Position = [3]float32{float32(float32(e.width*x) * .5), float32(float32(e.length*y) * .5), 0}
	if e.flags&0x200 == 0 {
		p.Position = mdx.PRE2TransformDrawPoint(mdx.ClassicMatrix48(e.published), p.Position)
	}
	latitude := float32(signedWord(e.random.next()) * e.profile.latitude)
	longitude := float32(signedWord(e.random.next()) * e.profile.longitude)
	d := e.profile.info.Definition
	speed := float32(float32(float32(signedWord(e.random.next())*d.Variation)+1) * d.Velocity)
	radius := float32(float32(math.Sin(float64(latitude))) * speed)
	vz := float32(float32(math.Cos(float64(latitude))) * speed)
	vy := float32(float32(math.Sin(float64(longitude))) * radius)
	vx := float32(float32(math.Cos(float64(longitude))) * radius)
	p.Velocity = [3]float32{vx, vy, vz}
	if e.flags&0x200 == 0 {
		p.Velocity = mdx.PRE2TransformDirection(mdx.ClassicMatrix48(e.published), p.Velocity)
	}
	return p
}
func (e *emitter) births(n uint32, dt float32) uint32 {
	var born uint32
	for n != 0 && len(e.free) > 0 {
		n--
		slot := e.free[len(e.free)-1]
		e.free = e.free[:len(e.free)-1]
		e.alive = append(e.alive, slot)
		e.particles[slot] = e.spawn(dt)
		born++
	}
	return born
}
func (e *emitter) step(seconds, quality float32, empty *randomState) {
	dt := seconds
	if dt < 0 {
		dt = 0
	} else if dt > .5 {
		dt = .5
	}
	if e.flags&0x20 != 0 && e.flags&0x180 == 0 {
		e.births(unsigned(float32(quality*e.rate)), 0)
		e.flags &^= 0x20
	}
	if e.flags&3 == 3 && e.flags&0x180 == 0 {
		e.carry = carryValue(quality, float32(e.rate*dt), e.carry)
		born := e.births(unsigned(e.carry), dt)
		e.carry = float32(e.carry - float32(born))
	}
	d := e.profile.info.Definition
	for i := 0; i < len(e.alive); {
		slot := e.alive[i]
		p := &e.particles[slot]
		p.Age = float32(p.Age + dt)
		for p.Phase < 2 && p.Age > math.Float32frombits(e.profile.stages[p.Phase].Words[11]) {
			p.Phase++
		}
		if p.Age >= d.LifeSpan || p.Phase >= 2 {
			e.free = append(e.free, slot)
			e.alive[i] = e.alive[len(e.alive)-1]
			e.alive = e.alive[:len(e.alive)-1]
			continue
		}
		for axis := 0; axis < 2; axis++ {
			p.Position[axis] = float32(float32(p.Velocity[axis]*dt) + p.Position[axis])
		}
		accelDT := float32(d.Acceleration * dt)
		half := float32(float32(accelDT*dt) * .5)
		move := float32(float32(p.Velocity[2]*dt) - half)
		p.Position[2] = float32(move + p.Position[2])
		p.Velocity[2] = float32(p.Velocity[2] - accelDT)
		i++
	}
	if len(e.alive) == 0 && uint64(empty.next())*32 <= math.MaxUint32 {
		e.particles = nil
		e.alive = nil
		e.free = nil
	}
	e.flags &^= 1
}
func (e *emitter) reset() {
	// 19D860每次回收alive首项并以最后项填洞，顺序并非简单正向遍历。
	for len(e.alive) > 0 {
		slot := e.alive[0]
		e.free = append(e.free, slot)
		e.alive[0] = e.alive[len(e.alive)-1]
		e.alive = e.alive[:len(e.alive)-1]
	}
}
