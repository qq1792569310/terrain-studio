package render

import (
	"runtime"
	"sync"

	"kaijuengine.com/rendering"
)

type modelTextureDecode struct {
	source TextureAsset
	levels []rendering.TextureMipRGBA
	err    error
}

type modelTextureBatch struct {
	seen map[AssetKey]bool
	jobs []modelTextureDecode
}

func (b *modelTextureBatch) add(scene *sceneData, keys [2]AssetKey) {
	for stage, key := range keys {
		if (stage == 1 && key == keys[0]) || scene.textures[key].Valid() || b.seen[key] {
			continue
		}
		asset := scene.sourceTextures[key]
		if !asset.ModelSampler || asset.modelBLP1 == nil {
			continue
		}
		if b.seen == nil {
			b.seen = make(map[AssetKey]bool)
		}
		b.seen[key] = true
		b.jobs = append(b.jobs, modelTextureDecode{source: asset})
	}
}

func (b *modelTextureBatch) decode(scene *sceneData) error {
	jobs := b.jobs
	workers := min(len(jobs), runtime.GOMAXPROCS(0), 4)
	// 每个工作者仅读冻结源并写入自己的结果，场景目录仍由 owner 发布。
	decode := func(worker int) {
		for i := worker; i < len(jobs); i += workers {
			job := &jobs[i]
			levels, _, err := modelTextureOptions(job.source)
			if err != nil {
				job.err = err
				continue
			}
			job.levels, job.err = decodeModelBLP1Levels(job.source, levels)
		}
	}
	var wg sync.WaitGroup
	for worker := 1; worker < workers; worker++ {
		wg.Go(func() { decode(worker) })
	}
	decode(0)
	wg.Wait()
	for _, job := range jobs {
		if job.err != nil {
			return job.err
		}
	}
	for i := range jobs {
		job := &jobs[i]
		asset := job.source
		asset.Levels, asset.modelBLP1 = job.levels, nil
		scene.sourceTextures[asset.Key] = asset
		job.levels = nil
	}
	return nil
}

// 若本帧未完成登记，仍保留原编码源以供原失败恢复路径使用。
func (b *modelTextureBatch) restorePending(scene *sceneData) {
	for _, job := range b.jobs {
		if key := job.source.Key; !scene.textures[key].Valid() {
			scene.sourceTextures[key] = job.source
		}
	}
}
