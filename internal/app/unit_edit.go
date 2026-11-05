package app

import (
	"errors"

	"terrainstudiokaijuv3/internal/editdoc"
)

// UnitView 是GET /v1/units的条目；Kind/Ready按当前已准备类型资源判定，Position[2]取当前显示地面Z。
type UnitView struct {
	Handle   editdoc.Handle
	Ordinal  uint32
	TypeID   [4]byte
	Kind     string
	Owner    int32
	Position [3]float32
	Facing   float32
	Ready    bool
	Reason   string `json:"Reason,omitempty"`
}

type UnitPage struct {
	DocID    string     `json:"docId"`
	Revision uint64     `json:"revision"`
	Offset   int        `json:"offset"`
	Limit    int        `json:"limit"`
	Total    int        `json:"total"`
	Items    []UnitView `json:"items"`
	HasMore  bool       `json:"hasMore"`
}

func cloneUnitCommand(cmd *Command) error {
	if cmd.Edit.Units != nil {
		return errors.New("单位编辑必须使用独立typed命令")
	}
	if cmd.Action != "unit.edit" {
		if cmd.Unit != nil {
			return errors.New("只有unit.edit接受Unit正文")
		}
		return nil
	}
	if cmd.Unit == nil || cmd.Region != nil || cmd.MapCamera != nil || cmd.Special != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || cmd.Path != "" || cmd.GameDir != "" || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 {
		return errors.New("unit.edit需要唯一typed Unit正文")
	}
	value := *cmd.Unit
	value.Add = append([]editdoc.UnitSpec(nil), value.Add...)
	value.Update = append([]editdoc.UnitUpdate(nil), value.Update...)
	for index := range value.Update {
		update := &value.Update[index]
		update.Position = cloneStaticValue(update.Position)
		update.Facing = cloneStaticValue(update.Facing)
		update.Owner = cloneStaticValue(update.Owner)
	}
	value.Remove = append([]editdoc.Handle(nil), value.Remove...)
	cmd.Unit = &value
	return nil
}
