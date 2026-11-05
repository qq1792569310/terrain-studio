package sceneimport

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 复用源内静态Bone/GEOS二进制，独立写入坏轴心、坏法线、越界TextureID及坏／缺贴图。
func TestSceneImportStaticPivotRepairAndDiagnostics(t *testing.T) {
	files := r3ModelFiles()
	raw := files[`models\tree.mdx`]
	for _, tag := range []string{"PIVT", "NRMS"} {
		at := bytes.Index(raw, []byte(tag))
		if at < 0 {
			t.Fatal("静态输入缺预期块", tag)
		}
		binary.LittleEndian.PutUint32(raw[at+8:], math.Float32bits(float32(math.NaN())))
	}
	at := bytes.Index(raw, []byte("KMTF"))
	if at < 0 {
		t.Fatal("静态输入缺预期KMTF")
	}
	// KMTF头16字节，其后(frame,id)×3，末TextureID由2改为5；0/1分别走坏读与缺失替代。
	binary.LittleEndian.PutUint32(raw[at+36:], 5)
	raw = r27AppendSNDS(raw, 272)
	files[`models\tree.mdx`] = raw
	files[`a.blp`] = append([]byte("BLP1"), make([]byte, 60)...)
	delete(files, `b.blp`)
	original := bytes.Clone(raw)
	i, _ := r3Importer(files)
	load := func(path string) (render.ModelAsset, Profile) {
		t.Helper()
		profile := Profile{Path: path, PathingKnown: true, ShadowKnown: true, Pathing: "_", Shadow: "_"}
		model, err := i.model(&profile)
		if err != nil || model.Definition == nil {
			t.Fatal("合法模型未到导入资格接点", path, err)
		}
		// 按import.go正常模型成功分支连接真实资产、modelConsumer与qualifyProfile；路径和投影定义明确为空。
		profile.Asset, profile.ModelSourceKey, profile.Ready = model.Key, model.SourceKey, true
		profile.ConsumerReason = i.modelConsumer[modelConsumerKey(profile)]
		qualifyProfile(&profile)
		return model, profile
	}
	model, profile := load(`models\tree.mdx`)
	if !profile.Ready || !profile.Editable || profile.ConsumerReason != "" || profile.EditReason != "" || !model.Definition.Info().SourcePivotsRepaired || !model.Definition.Info().SourceNormalsRepaired {
		t.Fatal("已完成静态修复的模型未Ready／Editable", profile, model.Unsupported)
	}
	want := []string{"模型声音未播放", "模型源法线修复", "模型静态轴心修复", "模型源值替代", "模型贴图坏读替代", "模型贴图缺失替代"}
	if len(model.Unsupported) != len(want) {
		t.Fatal("六种已处理诊断未完整保留", model.Unsupported)
	}
	for _, feature := range want {
		if r81Unsupported(model, feature) == "" {
			t.Fatal("已处理诊断丢失", feature, model.Unsupported)
		}
	}
	if !attachmentOnlyUnsupported(model) || !bytes.Equal(files[`models\tree.mdx`], original) {
		t.Fatal("已处理诊断误阻岸浪资格或修改了原资源")
	}

	// 单个MRF事件有合法结构，但仍没有实际消费者，不能随已处理诊断一起放行。
	unsupported, err := mdx.CompileMDL([]byte(strings.Replace(r79bSceneParent, `"SPNXKID1"`, `"MRFXBAD1"`, 1)))
	if err != nil {
		t.Fatal("合法未支持消费者输入无法编码", err)
	}
	files[`models\unsupported.mdx`] = unsupported.Binary
	files[`r84\body.blp`] = fixtureMips()
	blocked, profile := load(`models\unsupported.mdx`)
	if !profile.Ready || profile.Editable || profile.ConsumerReason == "" || r81Unsupported(blocked, "附带消费者未实现") == "" || attachmentOnlyUnsupported(blocked) {
		t.Fatal("真实未支持消费者未阻断普通编辑及岸浪资格", profile, blocked.Unsupported)
	}
	// 岸浪原三类子资源只取消单项；普通模型的消费者阻断分支不将它们列为已处理诊断。
	for _, feature := range []string{attachmentResourceFeature, premResourceFeature, eventResourceFeature} {
		if !attachmentOnlyUnsupported(render.ModelAsset{Unsupported: []render.UnsupportedFeature{{Feature: feature}}}) || modelHandledDiagnostic(feature) {
			t.Fatal("旧子资源单项政策或普通消费者分类被放宽", feature)
		}
	}
}
