package app

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 每行是自有小值；来源键只供查询，不是客户可回传的资源授权。
type TerrainChoice struct {
	Entry                                        editdoc.RampEntry          `json:",omitempty"`
	MaterialKinds                                []editdoc.RampMaterialKind `json:",omitempty"`
	GroundID                                     *[4]byte                   `json:",omitempty"`
	ListedPaletteIndex                           *uint32                    `json:",omitempty"`
	FirstMatchIndex                              *uint32                    `json:",omitempty"`
	ExpectedAppendIndex                          *uint32                    `json:",omitempty"`
	FullIndex                                    uint32
	RawNibble                                    byte
	EffectiveGroundID                            *[4]byte `json:",omitempty"`
	GroundSelectable                             bool
	Reason                                       string `json:",omitempty"`
	SourceKey, ObjectKey, TextureKey, ProfileKey [32]byte
	Buildable, Walkable, Flyable, BlightPriority int32
}

type TerrainChoicesSnapshot struct {
	DocID, RulesID, Subject                string
	Revision                               uint64
	MaterialUniverseKey, CurrentPaletteKey cliff.Key
	AcceptedPaletteKey                     render.AssetKey
	AcceptedOrder                          uint64
	Ready                                  bool
	UnavailableReason                      string `json:",omitempty"`
	Offset, Total                          uint32
	Choices                                []TerrainChoice
}

func rampMaterialKinds() []editdoc.RampMaterialKind {
	return []editdoc.RampMaterialKind{editdoc.RampKeep, editdoc.RampGround, editdoc.RampBlight, editdoc.RampNothing, editdoc.RampUnnothing}
}

// 保完整作者表和重复项；附加Master只列尚不在表的精确四字节ID。
func terrainChoicesPage(s editdoc.TerrainPaletteSnapshot, u *editdoc.MaterialUniverse, subject string, offset, limit int) (TerrainChoicesSnapshot, error) {
	out := TerrainChoicesSnapshot{DocID: s.DocID, Revision: s.Revision, RulesID: s.RulesID, Subject: subject, MaterialUniverseKey: cliff.Key(s.UniverseKey), CurrentPaletteKey: s.CurrentPaletteKey, Offset: uint32(offset), Choices: []TerrainChoice{}}
	if offset < 0 || limit < 1 || limit > 256 || subject != "ramp_entries" && subject != "ramp_materials" {
		return out, editdoc.ErrInvalidEdit
	}
	if u == nil || u.Info().Key != s.UniverseKey || u.Info().RulesID != s.RulesID {
		out.UnavailableReason = "完整冷材质目录未就绪"
		return out, nil
	}
	out.Ready = true
	if subject == "ramp_entries" {
		out.Total = 2
		if offset > 2 {
			return out, editdoc.ErrInvalidEdit
		}
		entries := []TerrainChoice{{Entry: editdoc.RampNative}, {Entry: editdoc.RampComposite, MaterialKinds: rampMaterialKinds()}}
		out.Choices = append(out.Choices, entries[offset:min(2, offset+limit)]...)
		return out, nil
	}
	// map桶、4*N快照与Master行副本先作有界查询扣账；不在查询路径加载源或截前16。
	n, m := uint64(len(s.GroundIDs)), uint64(u.Info().MaterialCount)
	if n > uint64(^uint32(0)) || n*68+m*256 > 32<<20 {
		return out, fmt.Errorf("%w：完整材质查询目录超过32MiB", editdoc.ErrHistoryBudget)
	}
	first := make(map[[4]byte]uint32, len(s.GroundIDs))
	for j, id := range s.GroundIDs {
		if _, ok := first[id]; !ok {
			first[id] = uint32(j)
		}
	}
	rows := u.Rows()
	total := len(s.GroundIDs)
	for _, row := range rows {
		if _, ok := first[row.ID]; !ok {
			total++
		}
	}
	if uint64(total) > uint64(^uint32(0)) || offset > total {
		return out, editdoc.ErrInvalidEdit
	}
	out.Total = uint32(total)
	add := func(id [4]byte, listed *uint32) {
		row, ok := u.Rule(id)
		v := TerrainChoice{GroundID: &id, ListedPaletteIndex: listed, GroundSelectable: ok && !editdoc.RampGroundReserved(id) && id != ([4]byte{})}
		if !ok {
			v.Reason = "当前表项不在完整受信目录"
		} else {
			v.SourceKey = row.SourceKey
			v.ObjectKey = row.ObjectKey
			v.TextureKey = row.TextureKey
			v.ProfileKey = row.ProfileKey
			v.Buildable = row.Buildable
			v.Walkable = row.Walkable
			v.Flyable = row.Flyable
			v.BlightPriority = row.BlightPriority
			if !v.GroundSelectable {
				v.Reason = "原生材质哨兵，不能作为ordinary ground"
			}
		}
		index, found := first[id]
		if found {
			value := index
			v.FirstMatchIndex = &value
		} else {
			index = uint32(len(s.GroundIDs))
			value := index
			v.ExpectedAppendIndex = &value
		}
		v.FullIndex = index
		v.RawNibble = byte(index & 15)
		var effective [4]byte
		if int(v.RawNibble) < len(s.GroundIDs) {
			effective = s.GroundIDs[v.RawNibble]
		} else if !found && uint32(v.RawNibble) == index {
			effective = id
		}
		if effective != ([4]byte{}) {
			v.EffectiveGroundID = &effective
		}
		out.Choices = append(out.Choices, v)
	}
	end := min(total, offset+limit)
	for j := offset; j < min(end, len(s.GroundIDs)); j++ {
		v := uint32(j)
		add(s.GroundIDs[j], &v)
	}
	j := len(s.GroundIDs)
	for _, row := range rows {
		if _, ok := first[row.ID]; ok {
			continue
		}
		if j >= offset && j < end {
			add(row.ID, nil)
		}
		j++
		if j >= end {
			break
		}
	}
	return out, nil
}

func (c *Controller) ReadTerrainChoices(doc string, expected uint64, subject string, offset, limit int) (TerrainChoicesSnapshot, error) {
	c.mu.RLock()
	if c.closed {
		c.mu.RUnlock()
		return TerrainChoicesSnapshot{}, editdoc.ErrClosed
	}
	if c.loading {
		c.mu.RUnlock()
		return TerrainChoicesSnapshot{}, editdoc.ErrBusy
	}
	if c.doc == nil || c.prepared == nil || c.prepared.Scene.DocID != doc || doc == "" || expected == 0 {
		c.mu.RUnlock()
		return TerrainChoicesSnapshot{}, editdoc.ErrRevisionConflict
	}
	d, p, r := c.doc, c.prepared, c.renderer
	snap, err := d.ReadTerrainPalette(expected)
	u := terrainMaterialUniverse(p)
	var accepted render.TerrainScopeStatus
	if r != nil {
		accepted = r.Status().TerrainScope
	}
	c.mu.RUnlock()
	if err != nil {
		return TerrainChoicesSnapshot{}, err
	}
	if snap.DocID != doc {
		return TerrainChoicesSnapshot{}, editdoc.ErrRevisionConflict
	}
	out, err := terrainChoicesPage(snap, u, subject, offset, limit)
	out.AcceptedPaletteKey = accepted.PaletteKey
	out.AcceptedOrder = accepted.Order
	return out, err
}

// 只有worker在通过CAS后签发；Grant不来自公网或Prepared可能滞后的当前表。
func prepareRampBegin(d *editdoc.Document, p *sceneimport.Prepared, b *editdoc.BrushBegin, revision uint64) error {
	if b == nil || b.Tool != editdoc.BrushRamp && b.Tool != editdoc.BrushComposite {
		return nil
	}
	if p == nil || !p.RampReady() {
		return fmt.Errorf("%w：完整Ramp冷目录未准备", editdoc.ErrUnsupported)
	}
	var material *editdoc.RampMaterial
	if b.Tool == editdoc.BrushComposite {
		if err := editdoc.ValidateCompositeBrush(b.Composite); err != nil {
			return err
		}
		material = &b.Composite.Material
	} else {
		if b.Ramp == nil || b.Ramp.Entry != editdoc.RampComposite || b.Ramp.Material == nil {
			return nil
		}
		material = b.Ramp.Material
	}
	if material.Kind != editdoc.RampGround {
		return nil
	}
	if material.GroundID == nil {
		return editdoc.ErrInvalidEdit
	}
	snap, err := d.ReadTerrainPalette(revision)
	if err != nil {
		return err
	}
	grant, err := p.Ramp.Universe.Grant(snap.DocID, snap.CurrentPaletteKey, *material.GroundID)
	if err != nil {
		return err
	}
	b.MaterialGrant = grant
	return nil
}
