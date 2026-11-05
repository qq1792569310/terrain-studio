package render

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
)

func TestObjectResourceAppend(t *testing.T) {
	t.Run("提交保暖并可新增", func(t *testing.T) {
		input := TakeSceneModelTextures(testScene(5))
		r, f := r13Open(t, input)
		oldPacket := testFrame(t, r)
		defer oldPacket.Lease.Release()
		oldPush := append([]byte(nil), oldPacket.Passes[0].Push...)
		oldRuns := append([]rendering.SceneDrawRun(nil), oldPacket.Passes[0].Runs...)
		oldScene, oldTerrain, oldFrame := r.scene, r.scene.terrain, r.modelFrame
		oldObject := r.scene.objects[input.Objects[0].ID]
		oldGPU := r.scene.models[input.Models[0].Key]
		oldSource := r.scene.modelSources[modelSourceID{input.Models[0].Key, input.Models[0].SourceKey}]
		oldTexture := r.scene.textures[input.Textures[1].Key]
		oldTokens := r.scene.modelTokens.clone()
		oldState, oldSample, oldToken := r.modelState, r.lastSampleSerial, r.token
		before := r.Status()
		oldCatalog, oldMaskHash := r.scene.modelCatalog, r.scene.shade.definitionHash
		alias := input.Models[0]
		alias.SourceKey = LogicalSourceKey{40}
		added := classicFixtureAsset(AssetKey{41}, AssetKey{42}, 24, 1, 0, false)
		added.Unsupported = []UnsupportedFeature{{Asset: added.Key, Feature: "追加资源诊断", Detail: "用于核对目录诊断发布"}}
		candidate := input
		candidate.Models = append(candidate.Models, alias, added)
		candidate.Textures = append(candidate.Textures, TextureAsset{Key: AssetKey{42}, ModelSampler: true, NativeSamplerFlags: 2, Levels: input.Textures[1].Levels})
		candidate.ShadowMasks = []FixedShadowMask{{Key: AssetKey{43}, Width: 1, Height: 1, Mask: []byte{255}}}
		calls, buffers := f.next, f.bufferCalls
		commit, abort, err := r.PrepareObjectResources(candidate)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.scene.models) != 1 || len(r.scene.modelSources) != 1 || len(r.scene.textures) != 2 || len(r.scene.shade.masks) != 0 || r.scene.modelCatalog != oldCatalog || r.scene.shade.definitionHash != oldMaskHash || !reflect.DeepEqual(r.Status(), before) {
			t.Fatal("准备阶段提前发布资源或状态")
		}
		if f.next != calls+1 || f.bufferCalls != buffers+1 {
			t.Fatal("共享模型重新登记或移交纹理没有保持首用登记", f.next-calls, f.bufferCalls-buffers)
		}
		commit()
		commit()
		abort()
		if r.scene != oldScene || r.scene.terrain != oldTerrain || r.modelFrame != oldFrame || r.scene.objects[input.Objects[0].ID] != oldObject || r.scene.models[input.Models[0].Key] != oldGPU || r.scene.modelSources[modelSourceID{input.Models[0].Key, input.Models[0].SourceKey}] != oldSource || r.scene.textures[input.Textures[1].Key] != oldTexture {
			t.Fatal("追加替换了旧场景、对象、冻结样本或资源正文")
		}
		if r.scene.modelSources[modelSourceID{alias.Key, alias.SourceKey}].gpu != oldGPU || !reflect.DeepEqual(r.scene.modelTokens, oldTokens) || r.modelState != oldState || r.lastSampleSerial != oldSample || r.token != oldToken || r.scene.revision != input.Revision {
			t.Fatal("仅准备资源却改变token、时钟、作者版本或共享关系")
		}
		stats := r.Status()
		if stats.Stats.ModelAssets != 2 || stats.Stats.TextureAssets != 3 || stats.Stats.GeometryCreated != before.Stats.GeometryCreated+1 || stats.AppliedRevision != before.AppliedRevision || stats.ReadySampleSerial != before.ReadySampleSerial || !reflect.DeepEqual(stats.Unsupported, added.Unsupported) || r.scene.modelCatalog == oldCatalog || r.scene.shade.definitionHash == oldMaskHash {
			t.Fatal("资源目录、诊断或统计未按追加发布", stats)
		}
		if r.scene.textures[AssetKey{42}].Valid() || len(r.scene.sourceTextures[AssetKey{42}].Levels) != 1 || r.scene.shade.masks[AssetKey{43}].Mask[0] != 255 || len(r.pendingRetire) != 0 || len(f.retired) != 0 {
			t.Fatal("新增延迟纹理、固定影子或旧引用持有错误")
		}
		object := Object{ID: ObjectID{2, 1}, Asset: added.Key, ModelSourceKey: added.SourceKey, ShadowMask: AssetKey{43}, World: identity(), Appearance: classicFixtureAppearance()}
		if err = r.Apply(ChangeSet{DocID: input.DocID, BaseRevision: 1, Revision: 2, Upsert: []Object{object}, ObjectEvents: []ObjectEvent{{ObjectEventAdd, object.ID}}}); err != nil {
			t.Fatal("追加后实际Add失败", err)
		}
		nextPacket := testFrame(t, r)
		defer nextPacket.Lease.Release()
		if r.Status().Stats.VisibleObjects != 2 || !r.scene.textures[AssetKey{42}].Valid() || nextPacket.Identity.Token == oldPacket.Identity.Token {
			t.Fatal("新对象没有消费追加目录并生成独立冻结包")
		}
		if !bytes.Equal(oldPacket.Passes[0].Push, oldPush) || !reflect.DeepEqual(oldPacket.Passes[0].Runs, oldRuns) || r.modelLeases[oldPacket.Identity.Token] != oldPacket.Lease {
			t.Fatal("新Add改变了旧flight正文或lease")
		}
	})
	t.Run("中止与失败保旧目录", func(t *testing.T) {
		for _, fail := range []bool{false, true} {
			t.Run(map[bool]string{false: "中止", true: "登记失败"}[fail], func(t *testing.T) {
				input := testScene(5)
				r, f := r13Open(t, input)
				oldPacket := testFrame(t, r)
				defer oldPacket.Lease.Release()
				completeTestFrame(r, oldPacket)
				before := r.Status()
				oldFrame, oldCatalog := r.modelFrame, r.scene.modelCatalog
				added := classicFixtureAsset(AssetKey{51}, AssetKey{52}, 24, 1, 0, false)
				candidate := input
				candidate.Models = append(candidate.Models, added)
				candidate.Textures = append(candidate.Textures, TextureAsset{Key: AssetKey{52}, ModelSampler: true, NativeSamplerFlags: 2, Levels: input.Textures[1].Levels})
				if fail {
					f.failBuffer = f.bufferCalls + 1
				}
				lastOldRef := f.next
				commit, abort, err := r.PrepareObjectResources(candidate)
				if fail {
					if err == nil || commit != nil || abort != nil {
						t.Fatal("未命中纹理登记后、模型UV登记失败")
					}
				} else {
					if err != nil {
						t.Fatal(err)
					}
					abort()
					abort()
					commit()
				}
				if len(r.scene.models) != 1 || len(r.scene.modelSources) != 1 || len(r.scene.textures) != 2 || r.scene.modelCatalog != oldCatalog || r.modelFrame != oldFrame || !reflect.DeepEqual(r.Status(), before) {
					t.Fatal("失败／中止发布了候选目录或破坏旧状态")
				}
				if len(r.pendingRetire) == 0 || len(f.retired) != 0 {
					t.Fatal("新增引用未沿原pendingRetire链等待退休")
				}
				refs := append([]rendering.SceneResourceRef(nil), r.pendingRetire...)
				for _, ref := range refs {
					if ref.Slot <= lastOldRef {
						t.Fatal("中止把旧资源加入退休链", ref)
					}
				}
				f.failBuffer = 0
				next := r13Freeze(t, r)
				defer next.Lease.Release()
				for _, ref := range refs {
					if serial, exists := f.retired[ref]; !exists || serial != oldPacket.Identity.Token {
						t.Fatal("新增引用未沿最后真实submission退休", ref, serial)
					}
				}
				if r.modelLeases[oldPacket.Identity.Token] != oldPacket.Lease {
					t.Fatal("新增资源退休提前释放了旧lease")
				}
			})
		}
	})
	t.Run("身份与owner门", func(t *testing.T) {
		input := testScene(5)
		r := newRenderer(newFakeResources(), 91)
		if _, _, err := r.PrepareObjectResources(input); !errors.Is(err, ErrNotOpen) {
			t.Fatal("未开文档仍接纳资源", err)
		}
		r, f := r13Open(t, input)
		before := f.next
		for _, wrong := range []InitialScene{{DocID: "其它文档", Revision: 1}, {DocID: input.DocID, Revision: 2}} {
			if _, _, err := r.PrepareObjectResources(wrong); !errors.Is(err, ErrConflict) {
				t.Fatal("错文档／版本仍接纳资源", err)
			}
		}
		if f.next != before {
			t.Fatal("身份拒绝后仍登记资源")
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		if _, _, err := r.PrepareObjectResources(input); !errors.Is(err, ErrClosed) {
			t.Fatal("关闭后仍接纳资源", err)
		}
	})
}
