package mdx

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

// 数值期望来自独立位型与MSVCRT字面表，不调用被测归权函数生成want。
func r33StandChoices(rarities ...float32) []ClassicSequenceInfo {
	choices := make([]ClassicSequenceInfo, len(rarities))
	for i, rarity := range rarities {
		choices[i] = ClassicSequenceInfo{Index: uint32(i), Name: fmt.Sprintf("Stand %d", i), Start: int32(i * 1000), End: int32(i*1000 + 999), Rarity: rarity, Compiled: true}
	}
	return choices
}

func r33StandCompiled(t testing.TB, format ClassicFormat, rarities ...float32) (*ClassicDefinition, []byte) {
	t.Helper()
	var text strings.Builder
	fmt.Fprintf(&text, "Version { FormatVersion 800, } Sequences %d {", len(rarities))
	for i, rarity := range rarities {
		fmt.Fprintf(&text, `Anim "Stand %d" { Interval {%d,%d}, Rarity %.9g, }`, i, i*1000, i*1000+999, rarity)
	}
	text.WriteString(`} Textures 1 { Bitmap { Image "a.blp", } } Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } } `)
	text.WriteString(r30VersionGeoset)
	text.WriteString(r30VersionBone + `PivotPoints 1 { {0,0,0}, }`)
	source := []byte(text.String())
	if format == ClassicBinaryMDX {
		source = r30VersionBinary(t, source)
	}
	d, err := CompileClassicGame(source, ClassicCompileOptions{Format: format, Target: ClassicKKWEEditorD3D8}, ClassicMaterialGameD3D9)
	if err != nil {
		t.Fatal("真实Stand源编译前置：", err)
	}
	return d, source
}

func r33StandCheck(t testing.TB, choices []ClassicSequenceInfo, game bool, seed uint32, index int32, draws uint64, peek uint32) {
	t.Helper()
	tx, err := r13Process(t, seed).Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	selectStand := SelectClassicStand
	if game {
		selectStand = SelectClassicStandGame
	}
	got, err := selectStand(choices, tx)
	if err != nil || got != index || tx.Draws() != draws {
		t.Fatal("选择/实际抽数不符：", game, got, err, tx.Draws(), index, draws)
	}
	next, err := tx.Next15()
	if err != nil || next != peek {
		t.Fatal("后继共享随机词不符：", next, peek, err)
	}
}

func TestR33GameStandWeightsAndSelection(t *testing.T) {
	edge := math.Float32frombits(0x40a1e275)
	t.Run("game_pow_and_reciprocal_rounding", func(t *testing.T) {
		power64, _ := p2sequencePowerHigh(edge).Float64()
		if math.Float64bits(power64) != 0x4040aaaaa905dbc8 || math.Float32bits(float32(power64)) != 0x42055555 {
			t.Fatal("pow直接binary64/f32位型不同", power64)
		}
		game, err := p2gameSequenceWeight(edge)
		legacy, oldErr := p2sequenceWeight(edge)
		if err != nil || oldErr != nil || math.Float32bits(game) != 0x3cf5c290 || math.Float32bits(legacy) != 0x3cf5c28f {
			t.Fatal("Game额外f32落存或Legacy出口被改变", game, legacy, err, oldErr)
		}
	})
	t.Run("game_multiply100_rounding", func(t *testing.T) {
		for _, tc := range []struct {
			rarity, weight, scaled uint32
			integer                int32
		}{{0x40a1e275, 0x3cf5c290, 0x40400000, 3}, {0x3ff8c1df, 0x3e851eb8, 0x41d00000, 26}} {
			weight, err := p2gameSequenceWeight(math.Float32frombits(tc.rarity))
			scaled := float32(weight * float32(100))
			integer, intErr := p2trunc(p2f(scaled))
			if err != nil || intErr != nil || math.Float32bits(weight) != tc.weight || math.Float32bits(scaled) != tc.scaled || integer != tc.integer {
				t.Fatal("Game乘100须独立落f32", tc, weight, scaled, integer, err, intErr)
			}
		}
		old, err := p2sequenceWeight(math.Float32frombits(0x3ff8c1df))
		integer, intErr := p2trunc(p2mul(p2f(old), p2f(100)))
		if err != nil || intErr != nil || math.Float32bits(old) != 0x3e851eb8 || integer != 25 {
			t.Fatal("相同f32权重的Legacy乘法不能随Game变化", old, integer, err, intErr)
		}
	})
	t.Run("selection_differs_from_legacy", func(t *testing.T) {
		for _, format := range []ClassicFormat{ClassicBinaryMDX, ClassicTextMDL} {
			d, _ := r33StandCompiled(t, format, edge, 0)
			r33StandCheck(t, d.Sequences(), true, 20, 0, 1, 26079)
			r33StandCheck(t, d.Sequences(), false, 20, 1, 1, 26079)
		}
	})
	t.Run("compiled_directory_and_original_order", func(t *testing.T) {
		d, _ := r33StandCompiled(t, ClassicBinaryMDX, make([]float32, 256)...)
		if d.Info().SequenceCount != 256 || d.Info().CompiledSequenceCount != 0 {
			t.Fatal("真实byte编译目录不同", d.Info())
		}
		r33StandCheck(t, d.Sequences(), true, 0, -1, 0, 38)
		choices := r33StandChoices(0, 0)
		choices[0].Compiled = false
		choices[0].Rarity = float32(math.NaN())
		r33StandCheck(t, choices, true, 0, 1, 1, 7719)
		choices = r33StandChoices(0, 0)
		choices[0].Name, choices[1].Name = "Stand Z", "Stand A"
		r33StandCheck(t, choices, true, 0, 0, 1, 7719)
	})
	t.Run("stand_prefix_and_fallback", func(t *testing.T) {
		r33StandCheck(t, nil, true, 0, -1, 0, 38)
		choices := r33StandChoices(0, 0, 0, 0)
		choices[0].Name, choices[1].Name, choices[2].Name, choices[3].Name = "Death", "stan", "", "sTaNd suffix"
		r33StandCheck(t, choices, true, 0, 3, 1, 7719)
		r33StandCheck(t, choices[:3], true, 0, 0, 0, 38)
		choices[3].Rarity = 7
		r33StandCheck(t, choices, true, 0, 0, 0, 38)
	})
	t.Run("zero_and_one_totals_without_random", func(t *testing.T) {
		r33StandCheck(t, r33StandChoices(7), true, 0, 0, 0, 38)
		r33StandCheck(t, r33StandChoices(6), true, 0, 0, 0, 38)
		r33StandCheck(t, r33StandChoices(0), true, 0, 0, 1, 7719)
	})
	t.Run("signed_total_and_cumulative_wrap", func(t *testing.T) {
		for _, count := range []int{2, 8, 32} {
			rarities := make([]float32, count)
			for i := range rarities {
				rarities[i] = -24
			}
			draws, peek := uint64(1), uint32(7719)
			if count == 2 {
				draws, peek = 0, 38
			}
			r33StandCheck(t, r33StandChoices(rarities...), true, 0, 0, draws, peek)
		}
		// 32*0x64000000回绕为MIN；新Game须抽，旧Legacy仍按其原适配不抽。
		rarities := make([]float32, 32)
		for i := range rarities {
			rarities[i] = -24
		}
		r33StandCheck(t, r33StandChoices(rarities...), false, 0, 0, 0, 38)
	})
	t.Run("range_boundaries_and_shared_process", func(t *testing.T) {
		rarities := make([]float32, 32)
		for i := range rarities {
			rarities[i] = -24
		}
		for _, game := range []bool{true, false} {
			process := r13Process(t, 0)
			tx, _ := process.Begin()
			selector := SelectClassicStand
			if game {
				selector = SelectClassicStandGame
			}
			first, err := selector(r33StandChoices(rarities...), tx)
			second, nextErr := selector(r33StandChoices(1, 0), tx)
			wantSecond, wantDraws, wantPeek := int32(0), uint64(1), uint32(7719)
			if game {
				wantSecond, wantDraws, wantPeek = 1, 2, 21238
			}
			if err != nil || nextErr != nil || first != 0 || second != wantSecond || tx.Draws() != wantDraws {
				t.Fatal("MIN后继模型的可见选择/共享流不同", game, first, second, tx.Draws(), err, nextErr)
			}
			tx.Commit()
			next, _ := process.Begin()
			word, err := next.Next15()
			next.Abort()
			if err != nil || word != wantPeek {
				t.Fatal("Commit后共享词不同", word, wantPeek, err)
			}
		}
		process := r13Process(t, 20)
		tx, _ := process.Begin()
		if _, err := SelectClassicStandGame(r33StandChoices(edge, 0), tx); err != nil {
			t.Fatal(err)
		}
		tx.Abort()
		tx, _ = process.Begin()
		word, _ := tx.Next15()
		tx.Abort()
		if word != 103 {
			t.Fatal("Abort改变进程流", word)
		}
	})
	t.Run("pow_overflow_and_subnormal_weight", func(t *testing.T) {
		for _, tc := range []struct {
			rarity float32
			bits   uint32
		}{{math.Float32frombits(0x42ffffff), 0x0020000b}, {128, 0}, {math.MaxFloat32, 0}} {
			weight, err := p2gameSequenceWeight(tc.rarity)
			if err != nil || math.Float32bits(weight) != tc.bits {
				t.Fatal("Game溢出/次正规权重不同", tc, weight, err)
			}
			r33StandCheck(t, r33StandChoices(tc.rarity), true, 0, 0, 0, 38)
		}
	})
	t.Run("invalid_weights_do_not_draw", func(t *testing.T) {
		for _, rarity := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), -150, -149, -128, -24.5} {
			tx, _ := r13Process(t, 0).Begin()
			_, err := SelectClassicStandGame(r33StandChoices(rarity), tx)
			if !errors.Is(err, ErrPRE2Input) || tx.Draws() != 0 {
				t.Fatal("坏单项未在Range前拒绝", rarity, err, tx.Draws())
			}
			next, _ := tx.Next15()
			tx.Abort()
			if next != 38 {
				t.Fatal("失败消费随机", next)
			}
		}
		bad := r33StandChoices(0)
		bad[0].Index = 1
		tx, _ := r13Process(t, 0).Begin()
		if _, err := SelectClassicStandGame(bad, tx); !errors.Is(err, ErrPRE2Input) || tx.Draws() != 0 {
			t.Fatal("坏metadata未先拒绝", err)
		}
		tx.Abort()
		if _, err := SelectClassicStandGame(r33StandChoices(0), nil); !errors.Is(err, ErrPRE2Input) {
			t.Fatal("nil事务错误变化", err)
		}
		if _, err := SelectClassicStandGame(r33StandChoices(6), tx); !errors.Is(err, kkwerand.ErrTransaction) {
			t.Fatal("退化Range绕过已结束事务", err)
		}
		ignored := r33StandChoices(float32(math.NaN()))
		ignored[0].Name = "Death"
		r33StandCheck(t, ignored, true, 0, 0, 0, 38)
	})
	t.Run("legacy_and_pre2_entrypoints_unchanged", func(t *testing.T) {
		for _, tc := range []struct{ rarity, bits uint32 }{{0, 0x3f800000}, {0x40400000, 0x3e000000}, {0x40a1e275, 0x3cf5c28f}, {0x3ff8c1df, 0x3e851eb8}} {
			value, err := p2sequenceWeight(math.Float32frombits(tc.rarity))
			if err != nil || math.Float32bits(value) != tc.bits {
				t.Fatal("Legacy归权出口变化", tc, value, err)
			}
		}
		text := strings.Replace(string(r13PRE2Source(1, "", "", nil)), `Sequences 1 { Anim "Stand" { Interval {0,2000}, } }`, `Sequences 2 { Anim "Stand Edge" { Interval {0,999}, Rarity 5.05889368057251, } Anim "Stand Main" { Interval {1000,1999}, } }`, 1)
		definition, err := CompilePRE2([]byte(text), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
		if err != nil || definition.Info().CompiledSequenceCount != 2 {
			t.Fatal("合法Legacy PRE2桥前置", err)
		}
		tx, _ := r13Process(t, 20).Begin()
		got, err := PRE2SelectStand(definition, tx)
		tx.Abort()
		if err != nil || got != 1 || tx.Draws() != 1 {
			t.Fatal("PRE2旧入口被偷换Game", got, err, tx.Draws())
		}
	})
	t.Run("raw_mdx_mdl_metadata_unchanged", func(t *testing.T) {
		for _, format := range []ClassicFormat{ClassicBinaryMDX, ClassicTextMDL} {
			d, source := r33StandCompiled(t, format, edge, 0)
			original := append([]byte(nil), source...)
			info, sequences := d.Info(), d.Sequences()
			if len(sequences) != 2 || math.Float32bits(sequences[0].Rarity) != 0x40a1e275 || !sequences[1].Compiled {
				t.Fatal("raw二序列metadata不同", sequences)
			}
			r33StandCheck(t, sequences, true, 20, 0, 1, 26079)
			r33StandCheck(t, sequences, false, 20, 1, 1, 26079)
			if d.Info() != info || !reflect.DeepEqual(d.Sequences(), sequences) || !bytes.Equal(source, original) {
				t.Fatal("选择改变源/定义/Key", format)
			}
		}
		// raw非有限在普通Classic仍兼容为0；不能把新API错误宣传成文件级硬拒。
		_, source := r33StandCompiled(t, ClassicBinaryMDX, 0)
		chunks := r30VersionChunks(t, source)
		for _, chunk := range chunks {
			if chunk.tag == "SEQS" {
				binary.LittleEndian.PutUint32(chunk.body[96:], 0x7fc00001)
			}
		}
		source = r30VersionJoin(chunks...)
		// 重新连接私有记录副本，复用真实parser保留原兼容信号。
		m, err := ParseSourceWithObjectIDs(source)
		if err != nil || m.SequenceRarityError() == nil || m.Sequences[0].Rarity != 0 {
			t.Fatal("raw兼容边界改变", m, err)
		}
		d, err := CompileClassicGame(source, ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8}, ClassicMaterialGameD3D9)
		if err != nil || d.Sequences()[0].Rarity != 0 {
			t.Fatal("普通Classic旧兼容被扩成严格错误", err)
		}
	})
}
