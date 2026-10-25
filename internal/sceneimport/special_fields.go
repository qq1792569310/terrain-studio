package sceneimport

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/special"
)

var errSpecialUnsupported = editdoc.ErrUnsupported

type SpecialFieldSource struct {
	TypeID                           [4]byte
	Field, State, Adapter            string
	RawToken, StringValue            string
	ValueKind                        string
	Int32                            int32
	Float32Bits                      uint32
	Resource                         ResourceSource
	RowID                            string
	Block, EntryOrdinal, ModOrdinal  int32
	OldID, NewID, FieldID, EndMarker [4]byte
	Level, DataPtr                   int32
	Key                              special.Key
}

type SpecialHeightSource struct {
	Section, Field, State, Raw  string
	ValueBits                   uint32
	Selected                    ResourceSource
	Base, Map                   ResourceSource
	MapPresent, MapFieldPresent bool
	Key                         special.Key
}

type SpecialFieldError struct {
	Field  SpecialFieldSource
	Reason string
	Cause  error
}

func (e *SpecialFieldError) Error() string {
	return fmt.Sprintf("特殊地形字段%s.%s（%s，%s，来源%s SHA=%s）：%s：%v", e.Field.TypeID, e.Field.Field, e.Field.State, e.Field.ValueKind, e.Field.Resource.Source, e.Field.Resource.SHA256, e.Reason, e.Cause)
}
func (e *SpecialFieldError) Unwrap() error { return e.Cause }

func specialFieldName(field string) (column string, id [4]byte) {
	switch strings.ToLower(field) {
	case "category":
		return "category", [4]byte{'d', 'c', 'a', 't'}
	case "file":
		return "file", [4]byte{'d', 'f', 'i', 'l'}
	case "numvar":
		return "numvar", [4]byte{'d', 'v', 'a', 'r'}
	case "pathtex":
		return "pathtex", [4]byte{'d', 'p', 't', 'x'}
	}
	return "", id
}

func writeSpecialField(w cliffHashWriter, f SpecialFieldSource) {
	w.fixed(f.TypeID)
	w.text(f.Field)
	w.text(f.State)
	w.text(f.Adapter)
	w.text(f.RawToken)
	w.text(f.StringValue)
	w.text(f.ValueKind)
	w.fixed(f.Int32)
	w.fixed(f.Float32Bits)
	w.source(f.Resource)
	w.text(f.RowID)
	w.fixed(f.Block)
	w.fixed(f.EntryOrdinal)
	w.fixed(f.ModOrdinal)
	w.fixed(f.OldID)
	w.fixed(f.NewID)
	w.fixed(f.FieldID)
	w.fixed(f.EndMarker)
	w.fixed(f.Level)
	w.fixed(f.DataPtr)
}

// 先计字符串及目录，再复制、hash；合法S数字仍是S，不套INI整数转换器。
func (i *importer) finishSpecialField(f SpecialFieldSource, mods *obj.Table, b *cliffBudget) (SpecialFieldSource, error) {
	n, err := cliffAdd(512, uint64(len(f.RawToken)))
	if err == nil {
		n, err = cliffAdd(n, uint64(len(f.StringValue)))
	}
	if err != nil {
		return f, err
	}
	if err = b.reserve("special-field-directory", f.Field, n); err != nil {
		return f, err
	}
	f.RawToken, f.StringValue = strings.Clone(f.RawToken), strings.Clone(f.StringValue)
	w := cliffHashWriter{sha256.New()}
	w.text("v3/special-field/v1")
	writeSpecialField(w, f)
	w.fixed(mods != nil)
	if mods != nil {
		w.source(i.source("war3map.w3d"))
	}
	copy(f.Key[:], w.h.Sum(nil))
	return f, nil
}

func specialFieldFailure(f SpecialFieldSource, reason string) error {
	return &SpecialFieldError{Field: f, Reason: reason, Cause: fmt.Errorf("%w：%s", errSpecialUnsupported, reason)}
}

// 只支持已审定的无继承单一直接typed修改；不经Find或递归Resolve吞重复。
func (i *importer) specialField(table *slk.Table, mods *obj.Table, typeID [4]byte, field string, b *cliffBudget) (SpecialFieldSource, error) {
	column, fieldID := specialFieldName(field)
	f := SpecialFieldSource{TypeID: typeID, Field: column, FieldID: fieldID, Adapter: "v3/special-direct/v1", RowID: string(typeID[:]), Block: -1, EntryOrdinal: -1, ModOrdinal: -1, Resource: i.source(`Doodads\Doodads.slk`)}
	if column == "" {
		return f, specialFieldFailure(f, "未声明的特殊字段")
	}
	if mods != nil && mods.UnknownTail {
		f.State = "object-influence-unknown"
		return f, specialFieldFailure(f, "物编未知尾无法证明当前字段影响域")
	}
	var chosen *obj.Modification
	if mods != nil {
		for n := range mods.Entries {
			e := &mods.Entries[n]
			key := e.NewID
			if key == ([4]byte{}) {
				key = e.OldID
			}
			if key != typeID {
				continue
			}
			current := f
			current.Resource = i.source("war3map.w3d")
			current.OldID, current.NewID, current.Block, current.EntryOrdinal = e.OldID, e.NewID, int32(e.Block), int32(n)
			if e.OldID != typeID {
				current.State = "object-inheritance"
				return current, specialFieldFailure(current, "相关继承producer未闭，不递归猜父行")
			}
			for m := range e.Mods {
				v := &e.Mods[m]
				if v.FieldID != fieldID {
					continue
				}
				current.ModOrdinal, current.Level, current.DataPtr, current.EndMarker = int32(m), v.Level, v.DataPtr, v.EndMarker
				if chosen != nil {
					current.State = "object-conflict"
					return current, specialFieldFailure(current, "同字段重复或跨块竞争，即使同值也不猜先后")
				}
				if v.Level != 0 || v.DataPtr != 0 {
					current.State = "object-level-data"
					return current, specialFieldFailure(current, "仅支持Level/DataPtr均0的直接字段")
				}
				f = current
				chosen = v
			}
		}
	}
	if chosen != nil {
		if f.Resource.SHA256 == "" {
			return f, specialFieldFailure(f, "直接物编没有真实读取来源")
		}
		f.State = "object-direct"
		if column == "numvar" {
			f.ValueKind, f.Int32 = "I", chosen.Value
			f.RawToken = strconv.FormatInt(int64(chosen.Value), 10)
			if chosen.Type != obj.ValueInt {
				f.ValueKind, f.Float32Bits = "object-non-I", math.Float32bits(chosen.Real)
				return f, specialFieldFailure(f, "直接numVar必须是物编int，不泛化SLK或INI转换")
			}
		} else {
			f.ValueKind, f.RawToken, f.StringValue = "S", chosen.String, chosen.String
			if chosen.Type != obj.ValueString {
				return f, specialFieldFailure(f, "直接file/pathTex必须是物编字符串")
			}
		}
	} else {
		f.Resource, f.Block, f.EntryOrdinal, f.ModOrdinal = i.source(`Doodads\Doodads.slk`), -1, -1, -1
		f.OldID, f.NewID, f.EndMarker, f.Level, f.DataPtr = [4]byte{}, [4]byte{}, [4]byte{}, 0, 0
		f.Adapter = "v3/sylk-numeric/v1"
		if table == nil || table.Row(string(typeID[:])) == nil {
			f.State = "missing-row"
			return f, specialFieldFailure(f, "实际SLK行缺失，未建立逻辑缺cell上下文")
		}
		if !tableHasColumn(table, column) {
			f.State = "missing-column"
			return f, specialFieldFailure(f, "实际SLK列未声明")
		}
		if f.Resource.SHA256 == "" {
			return f, specialFieldFailure(f, "SLK没有真实读取来源")
		}
		meta, present := table.Cell(string(typeID[:]), column)
		f.State, f.ValueKind = "slk-omitted", "omitted"
		if present {
			f.RawToken, f.State = meta.Token, "slk-value"
			if meta.MalformedQuote {
				return f, specialFieldFailure(f, "原K引号损坏")
			}
			switch meta.Kind {
			case slk.CellString:
				f.ValueKind, f.StringValue = "S", table.Get(string(typeID[:]), column)
				if f.StringValue == "" {
					f.State = "slk-empty"
				}
			case slk.CellBoolean:
				f.ValueKind = "Boolean"
			case slk.CellNumber:
				switch meta.Numeric.Kind {
				case slk.NumericInt32:
					f.ValueKind, f.Int32 = "I", meta.Numeric.Int32
				case slk.NumericFloat32:
					f.ValueKind, f.Float32Bits = "F", meta.Numeric.Float32Bits
					if column == "numvar" {
						return f, specialFieldFailure(f, "原numVar F的现场_ftol未闭，本批Unsupported")
					}
				default:
					return f, specialFieldFailure(f, "原数值超出本批typed表述域")
				}
			default:
				return f, specialFieldFailure(f, "CellUnknown/坏K不能伪装成合法非数值零")
			}
		}
	}
	if column != "numvar" && (strings.ContainsRune(f.StringValue, 0) || len(f.StringValue) > 259 || strings.HasPrefix(strings.ToUpper(f.StringValue), "WESTRING_")) {
		return f, specialFieldFailure(f, "路径含NUL、超安全表述域或未挂载本地化")
	}
	return i.finishSpecialField(f, mods, b)
}

// 保有效字段自身的来源；地图同值覆盖仍产生独立身份。
func (i *importer) specialHeight(b *cliffBudget) (*special.HeightDefinition, SpecialHeightSource, error) {
	f := SpecialHeightSource{Section: "Terrain", Field: "MaxHeight", State: "missing"}
	base, err := i.profile(`UI\MiscData.txt`)
	if err != nil {
		return nil, f, err
	}
	f.Base = i.source(`UI\MiscData.txt`)
	raw, present := base["terrain"]["maxheight"]
	if present {
		f.Selected = f.Base
	}
	body, err := i.doc.ReadOriginalMember("war3mapMisc.txt")
	if err == nil {
		f.MapPresent = true
		i.record("war3mapMisc.txt", "map", body)
		f.Map = i.source("war3mapMisc.txt")
		var over ini
		over, err = parseINI(body)
		if err == nil {
			if v, ok := over["terrain"]["maxheight"]; ok {
				raw, present, f.MapFieldPresent, f.Selected = v, true, true, f.Map
			}
		}
	} else if errors.Is(err, editdoc.ErrMemberNotFound) {
		err = nil
	}
	if err != nil {
		return nil, f, fmt.Errorf("特殊MaxHeight地图源：%w", err)
	}
	if !present {
		return nil, f, errors.New("特殊MaxHeight实际字段缺失")
	}
	f.Raw, f.State = raw, "value"
	if raw == "" {
		f.State = "empty"
	}
	v, err := iniFloat(ini{"terrain": {"maxheight": raw}}, "Terrain", "MaxHeight")
	if err != nil {
		return nil, f, err
	}
	if err = b.reserve("special-height-source", "MaxHeight", uint64(512+len(raw))); err != nil {
		return nil, f, err
	}
	f.Raw = strings.Clone(f.Raw)
	f.ValueBits = math.Float32bits(v)
	w := cliffHashWriter{sha256.New()}
	w.text("v3/special-height-source/v1")
	w.text(f.Section)
	w.text(f.Field)
	w.text(f.State)
	w.text(f.Raw)
	w.fixed(f.ValueBits)
	w.source(f.Base)
	w.source(f.Map)
	w.source(f.Selected)
	w.fixed(f.MapPresent)
	w.fixed(f.MapFieldPresent)
	copy(f.Key[:], w.h.Sum(nil))
	d, err := special.CompileHeight(special.HeightInput{Value: v, SourceKey: f.Key})
	return d, f, err
}
