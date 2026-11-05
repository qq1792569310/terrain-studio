package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/doo"
)

func TestPlacementAttributes(t *testing.T) {
	t.Run("作者历史与原记录保全", func(t *testing.T) {
		entry := r2Entry([4]byte{'Z', 'P', 'f', 'w'}, -768, -1792)
		entry.Flags, entry.Life, entry.UniqueID, entry.ItemTable = 0xe2, 73, 81, 17
		entry.ItemSets = []doo.ItemSet{{Items: []doo.Item{{TypeID: [4]byte{'I', '0', '0', '1'}, Chance: 55}}}}
		other := r2Entry(entry.TypeID, -512, -1536)
		d, rules := r2Document(t, 9, 9, []doo.Entry{entry, other})
		rules.Placements = append(rules.Placements, PlacementPathingRule{TypeID: entry.TypeID, Variation: 0, Kind: "doodad"})
		r2Bind(t, d, rules)
		seed, err := d.InitialScene()
		if err != nil {
			t.Fatal(err)
		}
		before := seed.Placements[0]
		original, err := d.ReadOriginalMember(doo.FileName)
		if err != nil {
			t.Fatal(err)
		}
		// 预期仅补丁化第一行的变体与低三位，原掉落、创建号、其它行及特殊尾保持原字节。
		want := bytes.Clone(original)
		binary.LittleEndian.PutUint32(want[20:], 0)
		want[52] = 0xe5
		variation, flags := int32(0), byte(5)
		transform := PlacementTransform{Handle: before.Handle, Position: before.Position, Angle: before.Angle, Scale: before.Scale, Variation: &variation, Flags: &flags}
		change := applyOK(t, d, "属性更新", Edit{Update: []PlacementTransform{transform}})
		if len(change.Updated) != 1 || !sameRuntimePlacement(change.Updated[0].Before, before) || len(change.PlacementEvents) != 1 || change.PlacementEvents[0].Kind != PlacementEventUpdate {
			t.Fatal("属性更新未形成同句柄作者事件", change)
		}
		after, ok := d.Placement(before.Handle)
		if !ok || after.Variation != 0 || after.Flags != 0xe5 || after.Life != 73 || after.Position != before.Position || after.Scale != before.Scale || after.Angle != before.Angle || after.RuntimeAngle != before.RuntimeAngle {
			t.Fatal("属性更新改变了未指定字段或遗漏高位", after)
		}
		variation, flags = 9, 7
		change.Updated[0].After.Flags = 0
		data, err := d.serialize()
		if err != nil || !bytes.Equal(data.writes[doo.FileName], want) || len(data.writes) != 1 {
			t.Fatal("属性未写回原槽或重建了无关字段", err)
		}
		if _, err := d.Undo(command(d, "撤销属性")); err != nil {
			t.Fatal(err)
		}
		if current, _ := d.Placement(before.Handle); !sameRuntimePlacement(current, before) || d.State().Dirty {
			t.Fatal("撤销未还原完整属性或保存差分")
		}
		data, err = d.serialize()
		if err != nil || len(data.writes) != 0 || !bytes.Equal(data.expected[doo.FileName], original) {
			t.Fatal("撤销后原记录正文失真", err)
		}
		if _, err := d.Redo(command(d, "重做属性")); err != nil {
			t.Fatal(err)
		}
		if current, _ := d.Placement(before.Handle); !sameRuntimePlacement(current, after) {
			t.Fatal("重做借用了请求指针或返回切片")
		}
		for _, invalid := range []PlacementTransform{
			{Handle: after.Handle, Position: after.Position, Angle: after.Angle, Scale: after.Scale, Variation: new(int32(-1))},
			{Handle: after.Handle, Position: after.Position, Angle: after.Angle, Scale: after.Scale, Flags: new(byte(8))},
		} {
			state := d.State()
			if _, err := d.Apply(command(d, "拒绝属性"), Edit{Update: []PlacementTransform{invalid}}); !errors.Is(err, ErrInvalidEdit) || d.State() != state {
				t.Fatal("非法属性未原子拒绝", err)
			}
		}
	})

	t.Run("指纹覆盖属性存在性与值", func(t *testing.T) {
		for _, name := range []string{"变体存在性", "变体值", "Flags存在性", "Flags值"} {
			t.Run(name, func(t *testing.T) {
				d := fixtureDocument(t, 9, 9, 1, OpenOptions{})
				seed, _ := d.InitialScene()
				p := seed.Placements[0]
				first := PlacementTransform{Handle: p.Handle, Position: p.Position, Angle: p.Angle, Scale: p.Scale}
				second := first
				switch name {
				case "变体存在性":
					second.Variation = new(p.Variation)
				case "变体值":
					first.Variation, second.Variation = new(p.Variation), new(int32(0))
				case "Flags存在性":
					second.Flags = new(p.Flags & 7)
				case "Flags值":
					first.Flags, second.Flags = new(p.Flags&7), new(byte(0))
				}
				meta := command(d, "属性重试")
				if change, err := d.Apply(meta, Edit{Update: []PlacementTransform{first}}); err != nil || !change.Noop {
					t.Fatal("合法相同属性未到达Noop断言", err)
				}
				if replay, err := d.Apply(meta, Edit{Update: []PlacementTransform{first}}); err != nil || !replay.Replayed {
					t.Fatal("同属性重试未重放", err)
				}
				state := d.State()
				if _, err := d.Apply(meta, Edit{Update: []PlacementTransform{second}}); !errors.Is(err, ErrCommandConflict) || d.State() != state {
					t.Fatal("属性存在性或值未进入请求指纹", err)
				}
			})
		}
	})

	t.Run("保存检查点与重开", func(t *testing.T) {
		d, output := fakeSaveDocument(t)
		seed, _ := d.InitialScene()
		before := seed.Placements[0]
		if err := d.AppendPathingProfiles(seed.DocID, seed.Revision, []PlacementPathingRule{{TypeID: before.TypeID, Variation: 0, Kind: "doodad"}}, nil); err != nil {
			t.Fatal(err)
		}
		variation, flags := int32(0), byte(0)
		applyOK(t, d, "保存属性", Edit{Update: []PlacementTransform{{Handle: before.Handle, Position: before.Position, Angle: before.Angle, Scale: before.Scale, Variation: &variation, Flags: &flags}}})
		var saved []byte
		d.saver = func(_, _ string, writes map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
			saved = bytes.Clone(writes[doo.FileName])
			*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256(saved))
			return nil
		}
		if receipt, err := d.SaveAs(output); err != nil || d.State().Dirty || len(receipt.WrittenMembers) != 1 || receipt.WrittenMembers[0] != doo.FileName {
			t.Fatal("属性保存未形成正确检查点", err)
		}
		data, err := d.serialize()
		if err != nil {
			t.Fatal(err)
		}
		reopened, err := newFromMembers(data.expected["war3map.w3e"], saved, true, testOptions(OpenOptions{}))
		if err != nil {
			t.Fatal(err)
		}
		defer reopened.Close()
		cold, err := reopened.InitialScene()
		if err != nil || len(cold.Placements) != 2 || cold.Placements[0].Variation != 0 || cold.Placements[0].Flags != 0 || cold.Placements[0].Life != before.Life || !samePlacement(cold.Placements[1], seed.Placements[1]) {
			t.Fatal("保存重开遗漏属性或改变未编辑对象", err)
		}
		if _, err := d.Undo(command(d, "撤销已存属性")); err != nil || !d.State().Dirty {
			t.Fatal("撤销未离开属性保存检查点", err)
		}
		if _, err := d.Redo(command(d, "重做已存属性")); err != nil || d.State().Dirty {
			t.Fatal("重做未返回属性保存检查点", err)
		}
	})
}
