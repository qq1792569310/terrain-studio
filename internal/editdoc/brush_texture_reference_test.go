package editdoc

import (
	"bytes"
	"fmt"
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

// 固定于原55EBE0/55EE30的普通纹理写点和遍历顺序。
// 独立参考直接改自有七字节点，不调用产品stencil、pointPlan、palette或随机助手。
func r2ReferencePaint(seed TerrainSeed, begin BrushBegin, world [2]float64, weights [18]int32, random uint32) ([]byte, uint32) {
	out := bytes.Clone(seed.Points)
	cx := int(math.Trunc((world[0]-float64(seed.CenterX))/128 + 0.5))
	cy := int(math.Trunc((world[1]-float64(seed.CenterY))/128 + 0.5))
	index := -1
	for i, id := range seed.GroundIDs {
		if id == begin.Texture.GroundID {
			index = i
			break
		}
	}
	for x := cx - int(begin.Size) + 1; x <= cx+int(begin.Size)-1; x++ {
		for y := cy - int(begin.Size) + 1; y <= cy+int(begin.Size)-1; y++ {
			if x < 0 || y < 0 || x >= seed.Width || y >= seed.Height {
				continue
			}
			if begin.Shape == BrushCircle {
				distance := math.Hypot(float64(x-cx), float64(y-cy))
				if begin.Size > 1 {
					distance /= float64(begin.Size - 1)
				}
				if distance > 1 {
					continue
				}
			}
			variation := begin.Texture.Variation
			if variation == -1 {
				total := int64(0)
				for _, weight := range weights {
					total += int64(weight)
				}
				roll := int64(1)
				if total > 1 {
					random = uint32(uint64(random)*214013 + 2531011)
					roll += int64((random/65536)%32768) % (total - 1)
				}
				variation = 0
				for i, weight := range weights {
					roll -= int64(weight)
					if roll <= 0 {
						variation = int32(i)
						break
					}
				}
			}
			p := out[(y*seed.Width+x)*7:]
			p[4] = byte(index) | p[4]&0xd0
			p[5] = byte(variation) | p[5]&0xe0
		}
	}
	return out, random
}

func TestR2TextureIndependentPointReference(t *testing.T) {
	for _, shape := range []BrushShape{BrushSquare, BrushCircle} {
		for _, variation := range []int32{-1, 0, 17, 31} {
			t.Run(fmt.Sprintf("%s/%d", shape, variation), func(t *testing.T) {
				d, rules := r2Document(t, 17, 17, nil)
				for i := 0; i < 17*17; i++ {
					p := d.point(i)
					p[0] |= 0x80
					p[1] |= 0x80
					p[3] |= 0x80
					p[5] = 0xe0 | byte(i%32)
					p[6] |= 0x70
				}
				rebaseFixturePoints(d)
				r2Bind(t, d, rules)
				before, _ := d.InitialScene()
				begin := BrushBegin{StrokeID: "paint", Tool: BrushTexture, Shape: shape, Size: 3, RulesID: d.brushRules.ID, Texture: &TextureBrush{GroundID: d.terrain.GroundIDs[1], Variation: variation}}
				if _, err := d.BeginBrush(command(d, "begin"), begin); err != nil {
					t.Fatal(err)
				}
				// Begin拥有payload，调用方修改不改变活动设置。
				ownedBegin := begin
				copyTexture := *begin.Texture
				ownedBegin.Texture = &copyTexture
				begin.Texture.Variation = 2
				world := pointWorld(d, 1, 8)
				want, random := r2ReferencePaint(before.Terrain, ownedBegin, world, d.brushRules.TextureWeights, 1)
				got, err := d.StampBrush(command(d, "stamp"), BrushStamp{StrokeID: "paint", Sequence: 1, World: world, Shift: true})
				if err != nil {
					t.Fatal(err)
				}
				after, _ := d.InitialScene()
				if !bytes.Equal(want, after.Terrain.Points) || r8PeekRandom(t, d.random) != r8RawAfterState(random) {
					t.Fatal("写点/固定variation/共享随机遍历与独立参考不同")
				}
				for _, c := range got.Change.Points {
					if c.Before == c.After {
						t.Fatal("delta混入空点")
					}
				}
				if len(got.Change.DirtyChunks) == 0 {
					t.Fatal("缺材质/寻路dirty")
				}
				for _, c := range got.Change.DirtyChunks {
					if c.Mask&DirtyGroundMaterial == 0 || c.Mask&DirtyPathing == 0 || c.Mask&DirtyGeometry != 0 {
						t.Fatal("纹理dirty混入高度几何或漏依赖")
					}
				}
				endOK(t, d, "paint", 1, false)
				if _, err := d.Undo(command(d, "undo")); err != nil {
					t.Fatal(err)
				}
				restored, _ := d.InitialScene()
				if !bytes.Equal(restored.Terrain.Points, before.Terrain.Points) {
					t.Fatal("纹理Undo不保完整7B")
				}
				if _, err := d.Redo(command(d, "redo")); err != nil {
					t.Fatal(err)
				}
				replayed, _ := d.InitialScene()
				if !bytes.Equal(replayed.Terrain.Points, after.Terrain.Points) || r8PeekRandom(t, d.random) != r8RawAfterState(random) {
					t.Fatal("Redo重抽随机或改正文")
				}
			})
		}
	}
}

func TestR2TextureHalfOpenWeightedSelection(t *testing.T) {
	var weights [18]int32
	for i := range weights {
		weights[i] = 1
	}
	seed := uint32(1)
	process, err := kkwerand.NewProcess(func() (uint32, error) { return seed, nil })
	if err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 1024; n++ {
		before := seed
		tx, err := process.Begin()
		if err != nil {
			t.Fatal(err)
		}
		got, err := textureVariation(weights, tx)
		wantSeed := uint32(uint64(before)*214013 + 2531011)
		want := int32((wantSeed / 65536) % 32768 % 17)
		tx.Commit()
		if err != nil || got != want || r8PeekRandom(t, process) != r8RawAfterState(wantSeed) || got == 17 {
			t.Fatal("半开[1,sum)或MSVCRT状态不同")
		}
		seed = wantSeed
	}
	tx, _ := process.Begin()
	defer tx.Abort()
	weights = [18]int32{}
	if v, err := textureVariation(weights, tx); err != nil || v != 0 {
		t.Fatal("零权重原fallback不正确")
	}
	weights[4] = 1
	if v, err := textureVariation(weights, tx); err != nil || v != 4 {
		t.Fatal("单权重不应消费rand")
	}
	if v, err := tx.Next15(); err != nil || v != r8RawAfterState(seed) {
		t.Fatal("零/单权重消费了进程随机", v, err)
	}
}
