package editdoc

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
)

func r2SavePaths(t testing.TB, d *Document) string {
	t.Helper()
	dir := testDirectory(t)
	d.sourcePath, d.basePath = filepath.Join(dir, "source.w3x"), filepath.Join(dir, "immutable.w3x")
	original := []byte("R2只读保存替身：两个路径字节相同，不能覆盖输入")
	for _, path := range []string{d.sourcePath, d.basePath} {
		if err := os.WriteFile(path, original, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	d.baseSHA = fmt.Sprintf("%x", sha256.Sum256(original))
	d.protected = []string{d.sourcePath, d.basePath}
	d.publishState()
	return dir
}

func TestR2PathingSaveTouchedCheckpointAndSecondSave(t *testing.T) {
	d, rules := r2Document(t, 9, 9, nil)
	// 原包的手工值不当作terrain层；首次真实高度尾链将全图换为原生冷/暖合成。
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM(32, 32, bytes.Repeat([]byte{0xee}, 1024))}}
	r2Bind(t, d, rules)
	dir := r2SavePaths(t, d)
	var saved []map[string][]byte
	d.saver = func(source, target string, writes map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
		if source != d.basePath || target == d.sourcePath || target == d.basePath {
			return errors.New("错误复制来源或目的")
		}
		if err := checks.BeforePublish(); err != nil {
			return err
		}
		copyWrites := map[string][]byte{}
		for name, body := range writes {
			copyWrites[name] = bytes.Clone(body)
		}
		saved = append(saved, copyWrites)
		*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(target)))
		return nil
	}
	// 未相关编辑：不物化，保原WPM成员。
	if _, err := d.SaveAs(filepath.Join(dir, "untouched.w3x")); err != nil {
		t.Fatal(err)
	}
	if len(saved[0]) != 0 || d.State().PathingTouched {
		t.Fatal("未触及就重生成WPM")
	}
	applyOK(t, d, "height", Edit{Height: []HeightEdit{{[4]int{4, 4, 4, 4}, 1}}})
	if _, err := d.Undo(command(d, "undo-height")); err != nil {
		t.Fatal(err)
	}
	if !d.State().DerivedDirty || !d.State().Dirty || !d.State().PathingTouched {
		t.Fatal("作者净Undo丢首次物化义务")
	}
	want := r2WPM(32, 32, bytes.Repeat([]byte{0x40}, 1024))
	for _, name := range []string{"first.w3x", "second.w3x"} {
		receipt, err := d.SaveAs(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		latest := saved[len(saved)-1]
		if len(latest) != 1 || !bytes.Equal(latest["war3map.wpm"], want) || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.wpm"}) {
			t.Fatal("二次SaveAs错误退回原WPM或写作者净零成员")
		}
		if d.State().Dirty || d.State().DerivedDirty || !d.State().PathingTouched {
			t.Fatal("保存checkpoint与单调touched混淆")
		}
	}
	// 首Save后继续改再Undo，WPM身份仍在同一暖state，不能重Bind。
	warm := d.pathing
	applyOK(t, d, "after-save-height", Edit{Height: []HeightEdit{{[4]int{2, 2, 2, 2}, 256}}})
	if _, err := d.Undo(command(d, "after-save-undo")); err != nil {
		t.Fatal(err)
	}
	if d.pathing != warm || d.State().Dirty || !d.State().PathingTouched {
		t.Fatal("Undo回checkpoint丢暖身份或虚报dirty")
	}
	if _, err := d.SaveAs(filepath.Join(dir, "third.w3x")); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(saved[len(saved)-1]["war3map.wpm"], want) {
		t.Fatal("后续Save未复用当前暖正文")
	}
}

func TestR2PathingSaveFailureAndStickyAuthorNetZero(t *testing.T) {
	d, rules := r2Document(t, 9, 9, nil)
	rules.Placements[0].Alive = r2Solid(1, 1, 1, 0, 0)
	r2Bind(t, d, rules)
	dir := r2SavePaths(t, d)
	add := make([]PlacementSpec, 32)
	for i := range add {
		add[i] = simplePlacement(-768, -1792)
	}
	applyOK(t, d, "overlap", Edit{Add: add})
	if _, err := d.Undo(command(d, "undo")); err != nil {
		t.Fatal(err)
	}
	before := d.State()
	warm := d.pathing
	want := r2WPM(32, 32, bytes.Repeat([]byte{0x40}, 1024))
	want[16+7*32+7] = 0xc2
	failed := errors.New("WPM受控发布失败")
	d.saver = func(_ string, _ string, writes map[string][]byte, _ mpq.SaveChecks, _ mpq.Logf) error {
		if len(writes) != 1 || !bytes.Equal(writes["war3map.wpm"], want) {
			t.Fatal("作者净零错误省略sticky派生或错误写DOO")
		}
		return failed
	}
	if _, err := d.SaveAs(filepath.Join(dir, "failed.w3x")); !errors.Is(err, failed) || d.State() != before || d.pathing != warm {
		t.Fatal("失败发布checkpoint或丢暖状态")
	}
	d.saver = func(_ string, _ string, writes map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
		if !bytes.Equal(writes["war3map.wpm"], want) {
			t.Fatal("重试不保sticky正文")
		}
		*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256(want))
		return nil
	}
	if _, err := d.SaveAs(filepath.Join(dir, "success.w3x")); err != nil || d.State().Dirty || !d.State().PathingTouched {
		t.Fatal("成功未建立派生checkpoint", err)
	}
	// 作者Undo的反向Redo不会重放旧计数快照，仍沿当前暖计数运算。
	if _, err := d.Redo(command(d, "redo")); err != nil {
		t.Fatal(err)
	}
	if d.State().DerivedDirty || !d.State().Dirty {
		t.Fatal("相同WPM与改变DOO的保存身份未分开")
	}
}

func TestR2PathingArchiveWholeGridPreservesUnknown(t *testing.T) {
	d, rules := r2Document(t, 9, 9, nil)
	dir := testDirectory(t)
	archivePath := filepath.Join(dir, "body.mpq")
	a, err := mpq.Create(archivePath, 64)
	if err != nil {
		t.Fatal(err)
	}
	unknown := []byte{0, 1, 0xff, 0x7f, 0x84}
	originalWPM := r2WPM(32, 32, bytes.Repeat([]byte{0xee}, 1024))
	for name, body := range map[string][]byte{"war3map.w3e": d.rawTerrain, "war3map.doo": d.rawDoodads, "war3map.wpm": originalWPM, "unknown\\opaque.bin": unknown} {
		if err := a.Upsert(name, body); err != nil {
			a.Close()
			t.Fatal(err)
		}
	}
	if err := a.Flush(); err != nil {
		a.Close()
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	archiveBody, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	prefix := bytes.Repeat([]byte{0x5a}, 512)
	original := append(bytes.Clone(prefix), archiveBody...)
	source := filepath.Join(dir, "source.w3x")
	if err := os.WriteFile(source, original, 0o600); err != nil {
		t.Fatal(err)
	}
	opened, err := Open(source, testOptions(OpenOptions{DocumentID: d.id, WorkDir: filepath.Join(dir, "work"), BrushRules: d.brushRules}))
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	// 先证明原夹具经同一公开入口可读，再判断保存是否保护未知正文。
	if body, err := opened.ReadOriginalMember("unknown/opaque.bin"); err != nil || !bytes.Equal(body, unknown) {
		t.Fatalf("保存前原夹具成员不符：%v", err)
	}
	r2Bind(t, opened, rules)
	applyOK(t, opened, "height", Edit{Height: []HeightEdit{{[4]int{4, 4, 4, 4}, 256}}})
	if _, err := opened.Undo(command(opened, "undo")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"saved-1.w3x", "saved-2.w3x"} {
		output := filepath.Join(dir, name)
		receipt, err := opened.SaveAs(output)
		if err != nil || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.wpm"}) {
			t.Fatal("全份WPM保存失败", err)
		}
		raw, err := os.ReadFile(output)
		if err != nil || !bytes.Equal(raw[:512], prefix) {
			t.Fatal("前缀改变", err)
		}
		reopened, err := Open(output, OpenOptions{WorkDir: filepath.Join(dir, "reopen-work")})
		if err != nil {
			t.Fatal(err)
		}
		for member, want := range map[string][]byte{"war3map.wpm": r2WPM(32, 32, bytes.Repeat([]byte{0x40}, 1024)), "war3map.w3e": d.rawTerrain, "war3map.doo": d.rawDoodads, "unknown/opaque.bin": unknown} {
			got, err := reopened.ReadOriginalMember(member)
			if err != nil || !bytes.Equal(got, want) {
				reopened.Close()
				t.Fatal("重开逻辑成员不符", member, err)
			}
		}
		if err := reopened.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if raw, err := os.ReadFile(source); err != nil || !bytes.Equal(raw, original) {
		t.Fatal("原包被改", err)
	}
}
