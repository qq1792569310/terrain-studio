package sceneimport

import (
	"errors"
	"fmt"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

type CliffPresenceSource struct {
	ProbeID      uint32
	Path, Source string
	Present      bool
}
type CliffTextureAttempt struct {
	Path, Stage, Error string
	Source             ResourceSource
}
type CliffColdError struct {
	Stage, Row, Field, Requested, Selected string
	PaletteIndex                           uint32
	TypeID                                 [4]byte
	Resource                               ResourceSource
	Attempts                               []CliffTextureAttempt
	Cause                                  error
}

func (e *CliffColdError) Error() string {
	return fmt.Sprintf("崖坡冷准备%s %s→%s 行%s/%d.%s 来源%s SHA=%s：%v", e.Stage, e.Requested, e.Selected, e.Row, e.PaletteIndex, e.Field, e.Resource.Source, e.Resource.SHA256, e.Cause)
}
func (e *CliffColdError) Unwrap() error { return e.Cause }
func cliffFailure(stage, requested, selected string, source ResourceSource, attempts []CliffTextureAttempt, cause error) error {
	return &CliffColdError{Stage: stage, Requested: requested, Selected: selected, Resource: source, Attempts: append([]CliffTextureAttempt(nil), attempts...), Cause: cause}
}

// 真存在查询不读正文；缺optional能力是明确限制，不调用旧Has吞错误。
func (i *importer) cliffPresence(name string) (bool, string, error) {
	if i.ctx != nil {
		if e := i.ctx.Err(); e != nil {
			return false, "", e
		}
	}
	d, ok := i.doc.(interface{ HasOriginalMember(string) (bool, error) })
	if !ok {
		return false, "map", fmt.Errorf("%w：地图reader未提供真实名称存在查询", editdoc.ErrUnsupported)
	}
	found, e := d.HasOriginalMember(name)
	if e != nil {
		return false, "map", &ResourceReadError{Path: name, Source: "map", Cause: e}
	}
	if found {
		return true, "map", nil
	}
	g, ok := i.game.(interface {
		HasSource(string) (bool, string, error)
	})
	if !ok {
		return false, "client", fmt.Errorf("%w：客户端reader未提供真实名称存在查询", editdoc.ErrUnsupported)
	}
	found, source, e := g.HasSource(name)
	if e != nil {
		return false, source, &ResourceReadError{Path: name, Source: source, Cause: e}
	}
	return found, source, nil
}

func (i *importer) cliffRead(name string) ([]byte, error) {
	return i.cliffReadUsing(name, nil)
}

// readMember只替换地图成员读取；nil沿普通独立副本读口，客户端回退与来源记录不变。
func (i *importer) cliffReadUsing(name string, readMember func(string) ([]byte, error)) ([]byte, error) {
	if i.ctx != nil {
		if e := i.ctx.Err(); e != nil {
			return nil, e
		}
	}
	name = strings.ReplaceAll(name, "/", `\`)
	if readMember == nil {
		readMember = i.doc.ReadOriginalMember
	}
	data, e := readMember(name)
	if e == nil {
		i.recordRead(name, "map", data)
		return data, nil
	}
	if !errors.Is(e, editdoc.ErrMemberNotFound) {
		return nil, &ResourceReadError{Path: name, Source: "map", Cause: e}
	}
	g, ok := i.game.(interface {
		HasSource(string) (bool, string, error)
	})
	if !ok {
		return nil, fmt.Errorf("%w：客户端缺少真实名称查询", editdoc.ErrUnsupported)
	}
	found, source, e := g.HasSource(name)
	if e != nil {
		return nil, &ResourceReadError{Path: name, Source: source, Cause: e}
	}
	if !found {
		return nil, fmt.Errorf("%w：%s", ErrMissing, name)
	}
	if reader, ok := i.game.(interface {
		ReadSource(string) ([]byte, string, error)
	}); ok {
		var actual string
		data, actual, e = reader.ReadSource(name)
		if e == nil && actual != source {
			e = errors.New("存在收据与实际读取归档不同")
		}
		if e != nil {
			return nil, &ResourceReadError{Path: name, Source: actual, Cause: e}
		}
		source = actual
	} else {
		data, e = i.game.Read(name)
		if e != nil {
			return nil, &ResourceReadError{Path: name, Source: source, Cause: e}
		}
	}
	i.recordRead(name, source, data)
	return data, nil
}

func cliffProbeAttempts(probes []CliffPresenceSource) []CliffTextureAttempt {
	out := make([]CliffTextureAttempt, len(probes))
	for n, p := range probes {
		stage := "presence-missing"
		if p.Present {
			stage = "presence-present"
		}
		out[n] = CliffTextureAttempt{Path: p.Path, Stage: stage, Source: ResourceSource{Path: p.Path, Source: p.Source}}
	}
	return out
}
func (i *importer) cliffSelect(plan *cliff.SelectionPlan, rows []cliff.CliffTypeRow, budget *cliffBudget) (*cliff.Selection, []CliffPresenceSource, error) {
	step, e := cliff.BeginSelection(plan, rows)
	var probes []CliffPresenceSource
	for e == nil && step.Selection == nil {
		if len(step.Probes) != 1 || step.Cursor == nil {
			return nil, probes, errors.New("选择器没有唯一有序probe")
		}
		p := step.Probes[0]
		if e = budget.reserve("presence-directory", p.Path, uint64(48+len(p.Path))); e != nil {
			return nil, probes, cliffFailure("presence-directory", p.Path, "", ResourceSource{Path: p.Path}, cliffProbeAttempts(probes), e)
		}
		present, source, err := i.cliffPresence(p.Path)
		if err != nil {
			return nil, probes, cliffFailure("presence", p.Path, "", ResourceSource{Path: p.Path, Source: source}, cliffProbeAttempts(probes), err)
		}
		probes = append(probes, CliffPresenceSource{p.ID, p.Path, source, present})
		step, e = cliff.AdvanceSelection(step.Cursor, []cliff.ModelPresence{{ProbeID: p.ID, Path: p.Path, Present: present}})
	}
	if e != nil {
		return nil, probes, cliffFailure("selection", "", "", ResourceSource{}, cliffProbeAttempts(probes), e)
	}
	return step.Selection, probes, nil
}
