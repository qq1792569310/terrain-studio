package sceneimport

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"path"
	"strings"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// PreparedDNC保冷定义及不可变初态；宿主只克隆state，不在热路径重读资源。
type PreparedDNC struct {
	Sources          [2]DNCSource
	InitialStates    [2]*mdx.DNCState
	InitialSnapshots [2]*mdx.DNCSnapshot
}

type DNCSource struct {
	Resource   ResourceSource
	Definition *mdx.DNCDefinition
}

type DNCRuntimeQuote struct {
	CloneBytes, PreparePeakBytes, ReframeBytes, LightingCopyBytes uint64
	RetainedUpper, WorkStepsUpper                                 uint64
}

func (p *PreparedDNC) SameSources(other *PreparedDNC) bool {
	if p == nil || other == nil {
		return p == other
	}
	for slot, source := range p.Sources {
		candidate := other.Sources[slot]
		if source.Resource != candidate.Resource || source.Definition == nil || candidate.Definition == nil || source.Definition.Info() != candidate.Definition.Info() {
			return false
		}
	}
	return true
}

func (p *PreparedDNC) RuntimeQuote() (DNCRuntimeQuote, error) {
	var out DNCRuntimeQuote
	if p == nil {
		return out, nil
	}
	for _, source := range p.Sources {
		if source.Definition == nil {
			return out, errors.New("DNC冷目录缺少真实定义")
		}
		q, err := source.Definition.Quote()
		if err != nil {
			return out, err
		}
		directions, err := modelMul(uint64(source.Definition.Info().LightCount), 2*uint64(unsafe.Sizeof(render.DirectionalLight{})))
		if err != nil {
			return out, err
		}
		for _, part := range [6]struct {
			dst  *uint64
			a, b uint64
		}{
			{&out.CloneBytes, q.CloneBytes, 0},
			{&out.PreparePeakBytes, q.PreparePeakBytes, 0},
			{&out.ReframeBytes, q.ReframeBytes, 0},
			{&out.LightingCopyBytes, q.LightingCopyBytes, directions},
			{&out.RetainedUpper, q.CloneBytes, q.SnapshotBytes},
			{&out.WorkStepsUpper, q.WorkStepsUpper, 0},
		} {
			*part.dst, err = modelSum(*part.dst, part.a, part.b)
			if err != nil {
				return out, err
			}
		}
	}
	return out, nil
}

func (i *importer) dncSource(name string, config mdx.DNCCompileConfig) (DNCSource, error) {
	base := modelBasename(strings.ReplaceAll(name, `\`, "/"))
	for _, candidate := range [2]string{base + ".mdx", base + ".mdl"} {
		data, err := i.modelRead(candidate)
		if errors.Is(err, ErrMissing) {
			continue
		}
		if err != nil {
			return DNCSource{}, err
		}
		format := mdx.ClassicBinaryMDX
		if strings.EqualFold(path.Ext(candidate), ".mdl") {
			format = mdx.ClassicTextMDL
		}
		options := mdx.ClassicCompileOptions{Format: format, Target: mdx.ClassicKKWEEditorD3D8}
		source := i.source(candidate)
		if i.dncPrevious != nil {
			for _, previous := range i.dncPrevious.Sources {
				info := previous.Definition.Info()
				if previous.Resource == source && info.Format == format && math.Float32bits(info.Config.ScaledAnimTime) == math.Float32bits(config.ScaledAnimTime) && math.Float32bits(info.Config.DayHours) == math.Float32bits(config.DayHours) {
					return DNCSource{Resource: source, Definition: previous.Definition}, nil
				}
			}
		}
		sourceQuote, err := mdx.QuoteGameNativeKRTX8Compile(data, options, ModelCompileMaxWorkSteps)
		if err != nil {
			return DNCSource{}, err
		}
		_, err = mdx.QuoteDNCGameCompile(sourceQuote, ModelCompileMaxWorkSteps)
		if err != nil {
			return DNCSource{}, err
		}
		var model *mdx.Model
		if format == mdx.ClassicTextMDL {
			model, err = mdx.ParseMDLSource(data)
		} else {
			model, err = mdx.ParseSource(data)
		}
		if err != nil {
			return DNCSource{}, err
		}
		var sourceKey mdx.ClassicDefinitionKey
		if n, e := hex.Decode(sourceKey[:], []byte(source.SHA256)); e != nil || n != len(sourceKey) {
			return DNCSource{}, errors.New("DNC实际源身份无效")
		}
		definition, err := mdx.CompileDNCGame(model, sourceKey, options, config)
		model = nil
		if err != nil {
			return DNCSource{}, err
		}
		return DNCSource{Resource: source, Definition: definition}, nil
	}
	return DNCSource{}, fmt.Errorf("%w：DNC %s", ErrMissing, name)
}

func (i *importer) prepareDNC(p *Prepared, names [2]string, config mdx.DNCCompileConfig) error {
	var err error
	next := &PreparedDNC{}
	for slot, name := range names {
		if slot == 1 && normalizedResource(modelBasename(name)) == normalizedResource(modelBasename(names[0])) {
			next.Sources[slot] = next.Sources[0]
		} else {
			next.Sources[slot], err = i.dncSource(name, config)
			if err != nil {
				return fmt.Errorf("DNC %s：%w", name, err)
			}
		}
		definition := next.Sources[slot].Definition
		if i.dncPrevious != nil {
			previous := i.dncPrevious
			if previous.Sources[slot].Resource == next.Sources[slot].Resource && previous.Sources[slot].Definition.Info() == definition.Info() && previous.InitialSnapshots[slot].Info().Stamp.DocID == p.Scene.DocID {
				next.InitialStates[slot], next.InitialSnapshots[slot] = previous.InitialStates[slot], previous.InitialSnapshots[slot]
				continue
			}
		}
		before, e := definition.NewState()
		if e != nil {
			return e
		}
		state, snapshot, e := definition.Prepare(before, mdx.DNCPrepareInput{Stamp: mdx.RibbonFrameStamp{DocID: p.Scene.DocID, Revision: p.Scene.Revision, SimulationRevision: 1}, Hour: 12, GlobalElapsedMS: 0, EnvironmentRevision: p.Scene.Environment.Revision})
		before = nil
		if e != nil {
			return fmt.Errorf("DNC %s初态：%w", name, e)
		}
		next.InitialStates[slot], next.InitialSnapshots[slot] = state, snapshot
	}
	environment, err := render.DNCEnvironment(p.Scene.Environment, next.InitialSnapshots)
	if err != nil {
		return err
	}
	p.DNC, p.Scene.Environment = next, environment
	for slot, source := range next.Sources {
		info := source.Definition.Info()
		p.Scene.DNCBindings[slot] = render.DNCBinding{DefinitionKey: info.Key, SourceSHA: info.SourceSHA}
	}
	return nil
}
