package app

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/doo"
)

// 真实准备的可编辑普通DOO与完整拓扑：raw高度作者的Z跟随沿现有对象更新桥接到render World。
// CPU接纳辅助不冒GPU呈现；实际HTTP新帧由根集中验证。
func TestR95GroundFollowHostBridge(t *testing.T) {
	id := [4]byte{'R', '0', '9', '5'}
	original, doc := r9AppPrepared(t, 0, false, func(files, _ map[string][]byte) {
		files[`doodads\doodads.slk`] = []byte("ID;PWXL;N;E\nC;X1;Y1;K\"ID\"\nC;X2;K\"file\"\nC;X3;K\"numVar\"\nC;X4;K\"pathTex\"\nC;X5;K\"shadow\"\nC;X1;Y2;K\"R095\"\nC;X2;K\"r95-follow\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")
		files["r95-follow.mdl"] = r16AppSource(true, true, true)
		files["native.tga"] = bytes.Clone(files["pixel.tga"])
		// 沿R75完整CLIF声明与实际贴图源建立真实Topo。
		var cliffs strings.Builder
		cliffs.WriteString("ID;PWXL;N;E\n")
		for y, row := range [][]string{{"ID", "cliffModelDir", "rampModelDir", "groundTile", "upperTile", "texDir", "texFile"}, {"CLIF", "Cliffs", "CliffTrans", "Ldrt", "Ldrt", "replacement", "cliff"}} {
			for x, v := range row {
				fmt.Fprintf(&cliffs, "C;X%d;Y%d;K%q\n", x+1, y+1, v)
			}
		}
		files[`terrainart\clifftypes.slk`] = []byte(cliffs.String())
		files[`replacement\cliff.tga`] = bytes.Clone(files[`ground\tile.tga`])
		file, err := doo.Parse(files["war3map.doo"])
		if err != nil {
			t.Fatal(err)
		}
		file.Entries = []doo.Entry{
			{TypeID: id, X: -512, Y: -512, Z: 5, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: 1},
			{TypeID: id, X: -448, Y: -448, Z: 300, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 2},
		}
		if files["war3map.doo"], err = file.Build(); err != nil {
			t.Fatal(err)
		}
	})
	runtime := r16AppOwner(t, &r16AppTicks{})
	t.Cleanup(func() { _ = runtime.Close() })
	p, doc := r16BootstrapAuthorDocument(t, runtime, original, doc)
	if profile, ok := p.FindProfile(id, 0); !ok || !profile.Editable || !p.RampReady() {
		t.Fatal("可编辑普通DOO与完整拓扑前置未到达", profile)
	}
	clock, _, _, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	_, surface, err := prepareColdCliffState(p)
	if err != nil {
		t.Fatal(err)
	}
	r75PublishCPU(t, p, surface, clock, r11Maintain(t, p, doc, "r95-initial-M", 1))
	a, b := editdoc.Handle{Slot: 0, Generation: 1}, editdoc.Handle{Slot: 1, Generation: 1}
	// 点(4,4)为A所在格点：原地面0，raw+64后为16。
	change, err := doc.Apply(editdoc.Meta{CommandID: "r95-height", ExpectedRevision: doc.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 64}}})
	if err != nil {
		t.Fatal(err)
	}
	delta := r75PublishCPU(t, p, surface, clock, change)
	if len(delta.Updated) != 1 || delta.Updated[0].After.ID != (render.ObjectID{Slot: 0, Generation: 1}) || delta.Updated[0].ChangeMask != render.ObjectChangePosition || delta.Updated[0].Before.World[13] != 5 || delta.Updated[0].After.World[13] != 16 || len(delta.ObjectEvents) != 1 || delta.ObjectEvents[0].Kind != render.ObjectEventUpdate {
		t.Fatal("Z跟随未沿对象更新桥接到World", delta.Updated)
	}
	if p.Placements[a].Position[2] != 16 || p.Placements[b].Position[2] != 300 {
		t.Fatal("宿主镜像未接纳跟随或改了固定Z")
	}
	undo, err := doc.Undo(editdoc.Meta{CommandID: "r95-undo", ExpectedRevision: doc.State().Revision})
	if err != nil {
		t.Fatal(err)
	}
	delta = r75PublishCPU(t, p, surface, clock, undo)
	if len(delta.Updated) != 1 || delta.Updated[0].After.World[13] != 5 || p.Placements[a].Position[2] != 5 {
		t.Fatal("Undo未把World恢复到原Z", delta.Updated)
	}
}
