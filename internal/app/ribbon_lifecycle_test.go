package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
	"time"
	"unsafe"
)

func TestR16ControllerRibbonPauseHiddenFailureAndFrozenBundle(t *testing.T) {
	ctx := context.Background()
	ticks := &r16AppTicks{}
	r := r16AppOwner(t, ticks)
	p := r16AppPrepared(t, "life", true, false, true, false)
	d, e := r.installEffects(ctx, p, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	clock := r13EffectClock(t, p)
	now := time.Unix(100, 0)
	first, _ := r16AppFrame(t, r, d, clock, now)
	id := p.Scene.Objects[0].ID
	before := d.objects[id].publication.Info()
	clock.paused = true
	clock.suspended = true
	d.poseSuspended = true
	calls := ticks.calls
	paused, _ := r16AppFrame(t, r, d, clock, now.Add(time.Second))
	after := d.objects[id].publication.Info()
	if ticks.calls != calls+4 || after.FrameMS != before.FrameMS || !after.Paused || paused.Ribbon.Info().ClockDigest == first.Ribbon.Info().ClockDigest {
		t.Fatal("暂停冻结了ring或未控制原动画")
	}
	failedBefore := paused.Ribbon.Info()
	calls = ticks.calls
	ticks.failAt = calls + 3
	_, _, e = r.publishEffects(ctx, d, clock, r13EffectView(t), now.Add(2*time.Second))
	if e == nil || d.lastRibbonSnapshot.Info() != failedBefore || ticks.calls <= calls {
		t.Fatal("候选失败回写已接纳根/回滚外clock", e)
	}
	ticks.failAt = 0
	if e = r.modelFrameResult(ctx, d, paused, render.ErrTerrainScopePending); e != nil {
		t.Fatal(e)
	}
	calls = ticks.calls
	retry, _, e := r.publishEffects(ctx, d, clock, r13EffectView(t), now.Add(3*time.Second))
	if e != nil || retry.SampleSerial != paused.SampleSerial || retry.Ribbon != paused.Ribbon || ticks.calls != calls {
		t.Fatal("重试额外发布", e)
	}
	if e = r.modelFrameResult(ctx, d, retry, nil); e != nil {
		t.Fatal(e)
	}
	// 0-pose只换共同头，controller可seek，视觉正文、时钟和环不变。
	m := d.objects[id]
	stamp := m.publication.Info().RibbonFrameStamp
	stamp.SampleSerial++
	q, e := m.ribbon.QuoteUpdate(0)
	if e != nil {
		t.Fatal(e)
	}
	c, e := m.ribbon.BeginUpdate(stamp, q, ribbonBudget())
	if e != nil {
		t.Fatal(e)
	}
	frame := int32(50)
	if e = c.SetPlayback(mdx.ModelPlaybackInput{FrameMS: &frame}); e != nil {
		t.Fatal(e)
	}
	_, pub, e := c.Freeze()
	if e != nil {
		t.Fatal(e)
	}
	if pub.Info().FrameMS != 50 || pub.Info().VisualFrameMS != m.publication.Info().VisualFrameMS || pub.Info().LastPoseStamp != m.publication.Info().LastPoseStamp || pub.ClassicInput(255).Time != m.publication.ClassicInput(255).Time {
		t.Fatal("0-pose把controller时刻冒视觉")
	}
	calls = ticks.calls
	if e = r.globalStep(ctx, now.Add(4*time.Second), true, mdx.PRE2ClockStamp{DocID: d.docID}); e != nil {
		t.Fatal(e)
	}
	if ticks.calls != calls {
		t.Fatal("Host无pose读tick")
	}
	clock.paused = false
	clock.suspended = false
	ticks.values = append(make([]uint32, ticks.calls), 6000, 6001, 6002, 6003)
	r16AppFrame(t, r, d, clock, now.Add(6*time.Second))
	if d.objects[id].publication.Info().Paused {
		t.Fatal("legacy suspended泄漏为native pause")
	}
}
func TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery(t *testing.T) {
	t.Run("连续冷信用与owner事件后的联合预算", func(t *testing.T) {
		ctx := context.Background()
		owner := r16AppOwner(t, &r16AppTicks{})
		empty := &sceneimport.Prepared{}
		// 空Prepared的visitor无行；keep仍实际建立一行自有收据目录。
		directoryBytes := uint64(unsafe.Sizeof(modelColdAllocation{}))
		held, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = held.keep(empty); err != nil {
			t.Fatal(err)
		}
		credit, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		other, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = other.Set(sceneimport.ModelPreparationCost{EncodedBytes: 64}); err != nil {
			t.Fatal(err)
		}
		remaining := effectColdLimit - directoryBytes - 64
		if err = credit.Set(sceneimport.ModelPreparationCost{EncodedBytes: remaining}); err != nil {
			t.Fatal("完整基数恰好预算被拒", err)
		}
		accepted := sceneimport.ModelPreparationCost{WorkspaceBytes: remaining - 1, RetainedBytes: 1}
		if err = credit.Set(accepted); err != nil {
			t.Fatal("连续Set没有按绝对成本替换旧值", err)
		}
		if err = credit.Set(sceneimport.ModelPreparationCost{EncodedBytes: remaining + 1}); !errors.Is(err, mdx.ErrPRE2Budget) || credit.cost != accepted {
			t.Fatal("连续Set差一字节未拒或发布失败成本", err, credit.cost)
		}
		if err = credit.Set(accepted); err != nil {
			t.Fatal("拒绝后的完整预算被拒", err)
		}
		if err = other.Set(sceneimport.ModelPreparationCost{EncodedBytes: 65}); !errors.Is(err, mdx.ErrPRE2Budget) || other.cost.EncodedBytes != 64 {
			t.Fatal("交错credit未计其它准备成本", err, other.cost)
		}
		if err = other.Set(sceneimport.ModelPreparationCost{EncodedBytes: 63}); err != nil {
			t.Fatal(err)
		}
		if err = credit.Set(sceneimport.ModelPreparationCost{EncodedBytes: remaining + 1}); err != nil {
			t.Fatal("其它credit归还一字节后未重核", err)
		}
		held.release()
		held.release()
		withoutScene := sceneimport.ModelPreparationCost{WorkspaceBytes: effectColdLimit - 63}
		if err = credit.Set(withoutScene); err != nil {
			t.Fatal("最后scene关闭后仍沿用旧基数", err)
		}
		if err = credit.Set(sceneimport.ModelPreparationCost{WorkspaceBytes: effectColdLimit - 62}); !errors.Is(err, mdx.ErrPRE2Budget) || credit.cost != withoutScene {
			t.Fatal("无scene的连续Set漏计其它credit", err)
		}
		if err = credit.Set(sceneimport.ModelPreparationCost{EncodedBytes: 16}); err != nil {
			t.Fatal(err)
		}
		next, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = next.keep(empty); err != nil {
			t.Fatal(err)
		}
		if err = credit.Set(withoutScene); !errors.Is(err, mdx.ErrPRE2Budget) || credit.cost.EncodedBytes != 16 {
			t.Fatal("新scene安装后未重新计目录", err)
		}
		if err = credit.Set(sceneimport.ModelPreparationCost{RetainedBytes: remaining + 1}); err != nil {
			t.Fatal(err)
		}
		beforeKeep := credit.cost
		if err = credit.keep(empty); !errors.Is(err, mdx.ErrPRE2Budget) || credit.held || credit.cost != beforeKeep || len(owner.sceneCold) != 1 {
			t.Fatal("keep未完整报价自身目录或失败发布owner", err)
		}
		if err = credit.Set(sceneimport.ModelPreparationCost{EncodedBytes: 16}); err != nil {
			t.Fatal(err)
		}
		if err = credit.keep(empty); err != nil {
			t.Fatal("归还准备成本后keep未成功", err)
		}
		if err = credit.Set(sceneimport.ModelPreparationCost{}); err == nil {
			t.Fatal("已移交信用仍接受Set")
		}
		credit.release()
		credit.release()
		next.release()
		next.release()
		other.release()
		if len(owner.sceneCold) != 0 || len(owner.coldCredits) != 0 {
			t.Fatal("最后holder关闭未清联合冷账")
		}
		if err = owner.Close(); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("失败FIFO事件后仍核冷身份冲突", func(t *testing.T) {
		ctx := context.Background()
		owner := r16AppOwner(t, &r16AppTicks{})
		held, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = held.keep(&sceneimport.Prepared{}); err != nil {
			t.Fatal(err)
		}
		credit, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		accepted := sceneimport.ModelPreparationCost{EncodedBytes: 16}
		if err = credit.Set(accepted); err != nil {
			t.Fatal(err)
		}
		stop := errors.New("控制事件失败")
		var original []modelColdAllocation
		leaf := new(uint64)
		// 沿keep的sceneCold收据格式构造非法目录；只在真实FIFO事件内换目录，不改移交正文。
		if err = owner.run(ctx, func() error {
			original = owner.sceneCold[held]
			owner.sceneCold[held] = []modelColdAllocation{{leaf, 8}, {leaf, 9}}
			return stop
		}); !errors.Is(err, stop) {
			t.Fatal(err)
		}
		var typed *sceneimport.ModelPreparationBudgetError
		if err = credit.Set(sceneimport.ModelPreparationCost{EncodedBytes: 17}); !errors.As(err, &typed) || typed.Required != 9 || typed.Limit != 8 || credit.cost != accepted {
			t.Fatal("失败owner事件后沿用旧基数或改写已接纳成本", err)
		}
		typed = nil
		if err = credit.keep(&sceneimport.Prepared{}); !errors.As(err, &typed) || credit.held || credit.cost != accepted || len(owner.sceneCold) != 1 {
			t.Fatal("keep跳过完整身份扫描或发布失败场景", err)
		}
		if err = owner.run(ctx, func() error { owner.sceneCold[held] = original; return nil }); err != nil {
			t.Fatal(err)
		}
		if err = credit.Set(sceneimport.ModelPreparationCost{WorkspaceBytes: effectColdLimit - uint64(unsafe.Sizeof(modelColdAllocation{}))}); err != nil {
			t.Fatal("恢复原冷目录后的恰好预算被拒", err)
		}
		credit.release()
		held.release()
		held.release()
		if err = owner.Close(); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("JPEG源与场景最大首用信用", func(t *testing.T) {
		ctx := context.Background()
		owner := r16AppOwner(t, &r16AppTicks{})
		prepared := r16AppPrepared(t, "jpeg-credit", false, false, true, false)
		picture := image.NewGray(image.Rect(0, 0, 1, 1))
		for n := range picture.Pix {
			picture.Pix[n] = 255
		}
		var jpegBody bytes.Buffer
		if err := jpeg.Encode(&jpegBody, picture, &jpeg.Options{Quality: 100}); err != nil {
			t.Fatal(err)
		}
		raw := make([]byte, 160)
		copy(raw, "BLP1")
		binary.LittleEndian.PutUint32(raw[12:], 1)
		binary.LittleEndian.PutUint32(raw[16:], 1)
		binary.LittleEndian.PutUint32(raw[24:], 1)
		binary.LittleEndian.PutUint32(raw[28:], 160)
		binary.LittleEndian.PutUint32(raw[92:], uint32(jpegBody.Len()))
		raw = append(raw, jpegBody.Bytes()...)
		decoded, err := blp.DecodeNativeMip(raw, 0)
		if err != nil || !bytes.Equal(decoded.Pix, []byte{255, 255, 255, 255}) {
			t.Fatal("信用夹具不是已验证的白色JPEG", err)
		}
		source := render.TakeModelBLP1Texture(prepared.Scene.Textures[0], raw, 4096)
		other := render.TakeModelBLP1Texture(prepared.Scene.Textures[0], bytes.Clone(raw), 2048)
		other.Key[0] ^= 1
		prepared.Scene.Textures = []render.TextureAsset{source, other}
		id, sourceBytes := source.ModelBLP1Allocation()
		counter := &effectColdCounter{}
		if err = counter.record(effectColdRecord{textures: []render.TextureAsset{source, source}}); err != nil || counter.allocations[id] != sourceBytes || len(counter.allocations) != 3 {
			t.Fatal("共享编码源未按实际owner计一次", err, counter.allocations[id], sourceBytes)
		}
		active := &effectColdCounter{}
		textures := map[render.AssetKey]render.TextureAsset{source.Key: source}
		if err = active.asset(prepared.Scene.Models[0], nil, textures); err != nil || active.allocations[id] != sourceBytes {
			t.Fatal("活动FX未计JPEG编码源", err)
		}
		activeBytes := active.bytes
		if err = active.asset(prepared.Scene.Models[0], nil, textures); err != nil || active.bytes != activeBytes {
			t.Fatal("活动FX重复计同一个编码源", err)
		}
		coldBytes := func() uint64 {
			t.Helper()
			var result uint64
			if e := owner.run(ctx, func() error {
				quoted, e := owner.currentColdCounter()
				if e == nil {
					result = quoted.bytes
				}
				return e
			}); e != nil {
				t.Fatal(e)
			}
			return result
		}
		base := *prepared
		base.Scene = prepared.Scene
		base.Scene.Textures = nil
		base.Scene.Models = nil
		base.Scene.Sky = nil
		baseline, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal("无法建立空来源信用", err)
		}
		if err = baseline.keep(&base); err != nil {
			t.Fatal(err)
		}
		directoryBytes := uint64(unsafe.Sizeof(modelColdAllocation{}))
		if baseline.renderWorkspace != 0 || coldBytes() != directoryBytes {
			t.Fatal("空纹理模型天空基线仍带首用信用")
		}
		baseline.release()
		baseline.release()
		first, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = first.keep(prepared); err != nil {
			t.Fatal(err)
		}
		if first.renderWorkspace != 4096 {
			t.Fatal("同场景JPEG未取最大首用值", first.renderWorkspace)
		}
		pending, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		remaining := effectColdLimit - directoryBytes - 4096
		if err = pending.Set(sceneimport.ModelPreparationCost{WorkspaceBytes: remaining}); err != nil {
			t.Fatal("旧scene和新准备的恰好信用被拒", err)
		}
		if err = pending.Set(sceneimport.ModelPreparationCost{WorkspaceBytes: remaining + 1}); err == nil {
			t.Fatal("后台准备未计旧scene首用预留")
		}
		pending.release()
		second, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal("第二场景信用未接纳", err)
		}
		next := *prepared
		next.Scene = prepared.Scene
		next.Scene.DocID = "jpeg-credit-next"
		if err = second.keep(&next); err != nil {
			t.Fatal("第二场景信用未接纳", err)
		}
		if got := coldBytes(); got != 2*(directoryBytes+4096) {
			t.Fatal("同场景未取最大值或跨场景预留未分开", got)
		}
		first.release()
		if got := coldBytes(); got != 2*(directoryBytes+4096) {
			t.Fatal("安装者退出过早归还scene信用", got)
		}
		first.release()
		if got := coldBytes(); got != directoryBytes+4096 {
			t.Fatal("关闭首scene没有只归还自己的预留", got)
		}
		second.release()
		second.release()
		if got := coldBytes(); got != 0 || first.renderWorkspace != 0 || second.renderWorkspace != 0 {
			t.Fatal("最后scene关闭未归还信用", got)
		}
		tooLarge := *prepared
		tooLarge.Scene = prepared.Scene
		tooLarge.Scene.Textures = []render.TextureAsset{render.TakeModelBLP1Texture(prepared.Scene.Textures[0], bytes.Clone(raw), effectColdLimit+1)}
		rejected, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = rejected.keep(&tooLarge); err == nil || rejected.held || rejected.renderWorkspace != 0 || len(owner.sceneCold) != 0 {
			t.Fatal("过额首用预留发布了scene信用", err)
		}
		rejected.release()
		// playback_test.go的冻结二进制夹具固定一个GEOS、三个顶点和三个索引。
		geometry := render.ModelAsset{Definition: r3TestDefinition()}
		geometryBytes := uint64(3)*uint64(unsafe.Sizeof(rendering.Vertex{})) + 3*4
		lowJPEG := render.TakeModelBLP1Texture(prepared.Scene.Textures[0], raw, geometryBytes-1)
		for _, tc := range []struct {
			name     string
			models   []render.ModelAsset
			sky      *render.SkySource
			textures []render.TextureAsset
			want     uint64
		}{
			{"仅模型几何", []render.ModelAsset{geometry}, nil, nil, geometryBytes},
			{"仅天空几何", nil, &render.SkySource{Model: geometry}, nil, geometryBytes},
			{"几何大于JPEG", []render.ModelAsset{geometry}, nil, []render.TextureAsset{lowJPEG}, geometryBytes},
			{"天空大于JPEG", []render.ModelAsset{{}}, &render.SkySource{Model: geometry}, []render.TextureAsset{lowJPEG}, geometryBytes},
			{"JPEG大于模型和天空且同信用不相加", []render.ModelAsset{geometry}, &render.SkySource{Model: geometry}, []render.TextureAsset{source, other}, 4096},
		} {
			t.Run(tc.name, func(t *testing.T) {
				candidate := base
				candidate.Scene = base.Scene
				candidate.Scene.Models, candidate.Scene.Sky, candidate.Scene.Textures = tc.models, tc.sky, tc.textures
				credit, err := owner.newModelColdCredit(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if err = credit.keep(&candidate); err != nil || credit.renderWorkspace != tc.want || coldBytes() != directoryBytes+tc.want {
					t.Fatal("场景首用未取实际最大值", credit.renderWorkspace, tc.want, err)
				}
				pending, err := owner.newModelColdCredit(ctx)
				if err != nil {
					t.Fatal(err)
				}
				remaining := effectColdLimit - directoryBytes - tc.want
				if err = pending.Set(sceneimport.ModelPreparationCost{WorkspaceBytes: remaining}); err != nil {
					t.Fatal("首用最大值的恰好剩余额度被拒", err)
				}
				if err = pending.Set(sceneimport.ModelPreparationCost{WorkspaceBytes: remaining + 1}); err == nil {
					t.Fatal("首用最大值漏计后续准备信用")
				}
				pending.release()
				if err = credit.retain(); err != nil {
					t.Fatal(err)
				}
				credit.release()
				credit.release()
				if credit.renderWorkspace != tc.want || coldBytes() != directoryBytes+tc.want {
					t.Fatal("最后holder退出前归还首用信用")
				}
				credit.release()
				if credit.renderWorkspace != 0 || coldBytes() != 0 || len(owner.sceneCold) != 0 {
					t.Fatal("最后holder未清首用信用")
				}
			})
		}
		geometryOnly := base
		geometryOnly.Scene = base.Scene
		geometryOnly.Scene.Models = []render.ModelAsset{geometry}
		pendingGeometry, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		pendingCost := sceneimport.ModelPreparationCost{WorkspaceBytes: effectColdLimit - directoryBytes - geometryBytes + 1}
		if err = pendingGeometry.Set(pendingCost); err != nil {
			t.Fatal(err)
		}
		rejectedGeometry, err := owner.newModelColdCredit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = rejectedGeometry.keep(&geometryOnly); err == nil || rejectedGeometry.held || rejectedGeometry.renderWorkspace != 0 || len(owner.sceneCold) != 0 || pendingGeometry.cost != pendingCost {
			t.Fatal("差一几何信用失败发布owner或改写原准备", err)
		}
		rejectedGeometry.release()
		pendingGeometry.release()
		if err = owner.Close(); err != nil {
			t.Fatal(err)
		}
	})
	ctx := context.Background()
	ticks := &r16AppTicks{}
	r := r16AppOwner(t, ticks)
	p := r16AppPrepared(t, "one", false, false, true, false)
	d, e := r.installEffects(ctx, p, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	clock := r13EffectClock(t, p)
	input, _ := r16AppFrame(t, r, d, clock, time.Unix(100, 0))
	second := *p
	second.Scene = p.Scene
	second.Scene.DocID = "two"
	d2, e := r.installEffects(ctx, &second, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	if len(r.prototypes) != 1 || d.objects[p.Scene.Objects[0].ID].key.ModelInstanceID == d2.objects[p.Scene.Objects[0].ID].key.ModelInstanceID {
		t.Fatal("同源跨Doc原型/实例生命周期错")
	}
	calls := ticks.calls
	state := d.objects[p.Scene.Objects[0].ID].ribbon
	warm, e := r.installEffects(ctx, p, d, nil)
	if e != nil || warm != d || warm.objects[p.Scene.Objects[0].ID].ribbon != state || ticks.calls != calls || warm.lastBundle.input.Ribbon != input.Ribbon {
		t.Fatal("暖恢复重建环/偷取时", e)
	}
	bad := *p
	bad.Scene = p.Scene
	bad.Scene.Models = append([]render.ModelAsset(nil), p.Scene.Models...)
	bad.Scene.Models[0].Key[0] ^= 1
	if _, e = r.installEffects(ctx, &bad, d, nil); e == nil || d.objects[p.Scene.Objects[0].ID].ribbon != state {
		t.Fatal("错误恢复目录改变已接纳根")
	}
	roots, e := r.ribbonOwned(nil, nil)
	if e != nil || roots.ModelBytes == 0 || roots.PublicationBytes == 0 {
		t.Fatal(roots, e)
	}
	credit, e := r.newModelColdCredit(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = credit.Set(sceneimport.ModelPreparationCost{EncodedBytes: 16}); e != nil {
		t.Fatal(e)
	}
	if e = credit.keep(p); e != nil {
		t.Fatal(e)
	}
	credit.release()
	if len(r.sceneCold) != 1 {
		t.Fatal("安装返回过早归还冷信用")
	}
	credit.release()
	if len(r.sceneCold) != 0 {
		t.Fatal("Close holder未归还")
	}
	counter := &effectColdCounter{}
	leaf := new(uint64)
	if e = counter.own(leaf, 8); e != nil {
		t.Fatal(e)
	}
	if e = counter.own(leaf, 9); e == nil {
		t.Fatal("同identity异bytes未拒")
	} else {
		var typed *sceneimport.ModelPreparationBudgetError
		if !errors.As(e, &typed) {
			t.Fatal("非typed拒绝", e)
		}
	}
	if e = r.retireEffects(ctx, d); e != nil || len(r.prototypes) != 1 {
		t.Fatal("第一Doc退出影响另一Doc", e)
	}
	digest := input.Ribbon.Info().Digest
	if e = r.retireEffects(ctx, d2); e != nil || len(r.prototypes) != 0 {
		t.Fatal("最后owner未退休", e)
	}
	if input.Ribbon.Info().Digest != digest {
		t.Fatal("销毁改写旧冻结输入")
	}
	if e = r.Close(); e != nil {
		t.Fatal(e)
	}
	t.Run("联合银行在取时前拒绝", func(t *testing.T) {
		ticks := &r16AppTicks{}
		r := r16AppOwner(t, ticks)
		r.ownerWorkspace = effectMetadataLimit
		_, e := r.beginEffects(mdx.PRE2ClockStamp{DocID: "budget"}, modelRuntimeLimitBytes, 0)
		if e == nil || ticks.calls != 0 {
			t.Fatal("零剩余被传为继承无限", e)
		}
	})
	t.Run("通用shore同体恢复", func(t *testing.T) {
		r := r16AppOwner(t, &r16AppTicks{})
		p := r16AppPrepared(t, "shore", true, false, true, true)
		d, e := r.installEffects(ctx, p, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		in, s := r16AppFrame(t, r, d, r13EffectClock(t, p), time.Unix(100, 0))
		if s.ShoreInstances == 0 || len(in.DerivedModels) == 0 || in.Ribbon == nil {
			t.Fatal("通用shore未接Ribbon")
		}
		for _, v := range in.DerivedModels {
			if v.Publication == nil || v.Publication.Info().Key.ModelInstanceID != v.ModelInstanceID {
				t.Fatal("shore共同发布身份缺失")
			}
		}
	})
	t.Run("岸浪宿主轮与无pose边界", func(t *testing.T) {
		ticks := &r16AppTicks{}
		r := r16AppOwner(t, ticks)
		p := r16AppPrepared(t, "shore-clocks", false, false, true, true)
		d, e := r.installEffects(ctx, p, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		clock := r13EffectClock(t, p)
		base := time.Unix(200, 0)
		in, _ := r16AppFrame(t, r, d, clock, base)
		previous := in.DerivedModels[0].Publication.Info().PreviewGlobalElapsedMS
		clock.installed(base)
		if _, e = r.installEffects(ctx, p, d, nil); e != nil {
			t.Fatal(e)
		}
		in, _ = r16AppFrame(t, r, d, clock, base.Add(time.Second))
		current := in.DerivedModels[0].Publication.Info().PreviewGlobalElapsedMS
		if current-previous != 1000 || r.hostIncrementMS != 1000 {
			t.Fatal("暖installed吞宿主实际增量", current-previous, r.hostIncrementMS)
		}
		previous = current
		calls := ticks.calls
		for _, ms := range []int{1200, 1400} {
			if e = r.beginHostRound(ctx, base.Add(time.Duration(ms)*time.Millisecond)); e != nil {
				t.Fatal(e)
			}
		}
		if ticks.calls != calls+2 {
			t.Fatal("无pose轮补取Ribbon tick")
		}
		in, _ = r16AppFrame(t, r, d, clock, base.Add(1600*time.Millisecond))
		current = in.DerivedModels[0].Publication.Info().PreviewGlobalElapsedMS
		if current-previous != 200 || r.hostIncrementMS != 200 {
			t.Fatal("shore把每模型距上次pose累计差冒本轮增量", current-previous)
		}
		previous = current
		in, _ = r16AppFrame(t, r, d, clock, base.Add(4*time.Second))
		current = in.DerivedModels[0].Publication.Info().PreviewGlobalElapsedMS
		if current-previous != 2400 || r.hostIncrementMS != 2400 {
			t.Fatal("真正无host轮长间隔被重基", current-previous)
		}
	})
}
