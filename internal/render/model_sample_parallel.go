package render

import (
	"fmt"
	"runtime"
	"sync"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 与app.parallelFrameRange同形：连续区段分给至多4个goroutine，每段至少32个实例，少则串行。
func parallelModelRange(n int, work func(i int)) {
	workers := min(runtime.GOMAXPROCS(0), 4, n/32)
	if workers <= 1 {
		for i := 0; i < n; i++ {
			work(i)
		}
		return
	}
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := w * n / workers; i < (w+1)*n/workers; i++ {
				work(i)
			}
		}(w)
	}
	wg.Wait()
}

// 普通经典实例在本帧内的一次采样结果；err在串行发布到该实例时才返回。
type modelSamplePlan struct {
	time  mdx.ClassicTime
	body  *modelSnapshot
	fresh bool
	err   error
}

// 无RIBB的普通实例只读冻结输入、场景目录与上一帧快照缓存，采样器为实例私有，可并行；
// 写frame/digest/缓存的部分仍按scene.order串行。条件与串行循环进入sampleModel前的判定相同；声明剔除的对象不采样。
func (r *Renderer) planModelSamples(input ModelFrameInput, f *classicFrame, culled map[ObjectID]bool) []modelSamplePlan {
	plans := make([]modelSamplePlan, len(r.scene.order))
	parallelModelRange(len(r.scene.order), func(i int) {
		o := r.scene.objects[r.scene.order[i]]
		if o.object.ShadowOnly || culled[o.object.ID] {
			return
		}
		source := r.scene.modelSources[sourceID(o.object)]
		if source == nil || source.asset.Definition == nil || source.asset.Ribbon != nil || o.sampler == nil || input.Times == nil || !r.view.NativeCamera.Present {
			return
		}
		p := &plans[i]
		p.time, p.body, p.fresh, p.err = r.sampleModel(input, f, o, source, mdx.ClassicSampleInput{})
	})
	return plans
}

// 单个经典实例：解析时间/姿态/标量，查快照缓存，未命中才采样并复制快照正文。
// RIBB实例传入本帧已发布的输入；其余由冻结时基与节点/标量目录构造。
func (r *Renderer) sampleModel(input ModelFrameInput, f *classicFrame, o *objectGPU, source *modelSourceGPU, published mdx.ClassicSampleInput) (mdx.ClassicTime, *modelSnapshot, bool, error) {
	id := o.object.ID
	var time mdx.ClassicTime
	if source.asset.Ribbon != nil {
		time = published.Time
	} else {
		var e error
		time, e = input.Times.ResolveClassicTime(id, o.object.Asset)
		if e != nil {
			return time, nil, false, e
		}
	}
	if source.asset.Ribbon == nil && time.GlobalElapsedMS != input.GlobalElapsedMS {
		return time, nil, false, fmt.Errorf("%w：实例global域与本轮冻结输入不同", ErrConflict)
	}
	sampleInput := mdx.ClassicSampleInput{Time: time, InstanceWorld: war3World(o.object.World), Camera: r.view.NativeCamera, Opacity: o.object.Appearance.Opacity}
	if source.asset.Ribbon != nil {
		sampleInput = published
	} else if source.asset.NodeDomain == mdx.ClassicNodeGameArithmetic {
		if input.NodePoses == nil {
			return time, nil, false, fmt.Errorf("%w：普通模型缺少节点姿态目录", ErrConflict)
		}
		pose, e := input.NodePoses.ResolveNodePoseResult(id, o.object.Asset, o.object.ModelSourceKey)
		if e != nil {
			return time, nil, false, fmt.Errorf("模型%v节点姿态来源：%w", id, e)
		}
		sampleInput, e = r.nodePoseInput(pose, f, source, derivedModelKey{uint64(id.Slot) + 1, uint64(id.Generation)}, true, o.object.World, o.object.Appearance.Opacity, input.PosePublishSerial)
		if e != nil {
			return time, nil, false, e
		}
		if sampleInput.Time != time {
			return time, nil, false, fmt.Errorf("%w：普通节点姿态与冻结时基不同", ErrConflict)
		}
	}
	if source.asset.Definition.Info().ScalarDomain == mdx.ClassicScalarGame {
		if input.ScalarResults == nil {
			return time, nil, false, fmt.Errorf("%w：普通模型缺少冻结Game标量结果", ErrConflict)
		}
		var e error
		sampleInput.Scalar, e = input.ScalarResults.ResolveClassicScalarResult(id, o.object.Asset, o.object.ModelSourceKey)
		if e != nil {
			return time, nil, false, fmt.Errorf("模型%v标量来源：%w", id, e)
		}
	}
	key, e := source.asset.Definition.PrepareSampleKey(sampleInput)
	if e != nil {
		return time, nil, false, fmt.Errorf("模型%v：%w", id, e)
	}
	// 实际角点/LUT输入每次查询；别的对象或地形变化也可能改变当前源色。
	lut, e := r.scene.shade.objectRGBChecked(r.scene.terrain, o.object)
	if e != nil {
		return time, nil, false, fmt.Errorf("模型%v：%w", id, e)
	}
	if body := r.modelSnapshots.lookup(o, source, r.scene.modelTokens, lut, key); body != nil {
		return time, body, false, nil
	}
	sample, e := o.sampler.Sample(sampleInput)
	if e != nil {
		return time, nil, false, fmt.Errorf("模型%v：%w", id, e)
	}
	if sample.Definition != source.asset.Definition.Info().Key || sample.Time != time || len(sample.Geosets) != len(source.gpu.data.Geosets) {
		return time, nil, false, fmt.Errorf("%w：采样定义/时间/GEOS身份", ErrInvalidInput)
	}
	body, e := prepareModelSnapshot(o, source, r.scene.modelTokens, lut, key, sample)
	return time, body, true, e
}
