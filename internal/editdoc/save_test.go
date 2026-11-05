package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

func testDirectory(t testing.TB) string {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatal("找不到测试所属项目根目录")
		}
		root = parent
	}
	root = filepath.Join(root, "tmp")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(root, "editdoc-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := removeOwnedDirectory(root, dir); err != nil {
			t.Error(err)
		}
	})
	return dir
}

func fakeSaveDocument(t testing.TB) (*Document, string) {
	t.Helper()
	d := fixtureDocument(t, 9, 9, 2, OpenOptions{})
	dir := testDirectory(t)
	d.sourcePath = filepath.Join(dir, "source.w3x")
	d.basePath = filepath.Join(dir, "immutable.w3x")
	data := []byte("只供保存合同使用的不可变原包替身")
	if err := os.WriteFile(d.sourcePath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.basePath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	d.baseSHA = hex.EncodeToString(digest[:])
	d.protected = []string{d.sourcePath, d.basePath}
	d.publishState()
	return d, filepath.Join(dir, "saved.w3x")
}

func TestResidentSaveBusyReadersAndCheckpoint(t *testing.T) {
	d, output := fakeSaveDocument(t)
	d.reader = &fixtureReader{files: map[string][]byte{"shared.blp": []byte("共享原纹理")}, reads: map[string]int{}}
	texture, err := d.ReadOriginalTextureView("shared.blp")
	if err != nil {
		t.Fatal(err)
	}
	applyOK(t, d, "edit", Edit{Height: []HeightEdit{{[4]int{2, 2, 2, 2}, 512}}})
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(release) })
	d.saver = func(source, target string, writes map[string][]byte, checks mpq.SaveChecks, logf mpq.Logf) error {
		if source != d.basePath || target != output || len(writes) != 1 || writes["war3map.wpm"] != nil || !bytes.Equal(checks.Members["war3map.w3e"], writes["war3map.w3e"]) {
			return fmt.Errorf("保存入参不匹配")
		}
		close(entered)
		<-release
		if err := checks.BeforePublish(); err != nil {
			return err
		}
		*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("受控替身发布身份")))
		return nil
	}
	type saved struct {
		receipt SaveReceipt
		err     error
	}
	finished := make(chan saved, 1)
	go func() {
		receipt, err := d.SaveAs(output)
		finished <- saved{receipt, err}
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("保存未进入受控I/O")
	}
	readDone := make(chan error, 1)
	go func() {
		if state := d.State(); !state.Saving || !state.Dirty {
			readDone <- fmt.Errorf("保存观察状态异常：%+v", state)
			return
		}
		if _, ok := d.Placement(Handle{0, 1}); !ok {
			readDone <- fmt.Errorf("保存阻断对象观察")
			return
		}
		if len(d.QueryPlacements([4]float32{-2000, -2000, 2000, 2000})) != 2 {
			readDone <- fmt.Errorf("保存阻断空间查询")
			return
		}
		if _, err := d.ReadOriginalMember("war3map.w3e"); err != nil {
			readDone <- err
			return
		}
		view, err := d.ReadOriginalTextureView("shared.blp")
		if err == nil && (!bytes.Equal(view, texture) || &view[0] != &texture[0] || cap(view) != cap(texture)) {
			err = errors.New("保存期间纹理共享正文或真实cap改变")
		}
		readDone <- err
	}()
	select {
	case err := <-readDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("只读观察等待整包保存")
	}
	if _, err := d.Apply(command(d, "busy"), Edit{}); !errors.Is(err, ErrBusy) {
		t.Fatalf("保存期间写入未显式busy：%v", err)
	}
	if _, err := d.SaveAs(output); !errors.Is(err, ErrBusy) {
		t.Fatalf("并发保存未显式busy：%v", err)
	}
	once.Do(func() { close(release) })
	result := <-finished
	if result.err != nil || result.receipt.Revision != 2 || !reflect.DeepEqual(result.receipt.WrittenMembers, []string{"war3map.w3e"}) || d.State().Saving || d.State().Dirty || d.State().SavedRevision != 2 {
		t.Fatalf("保存checkpoint发布失败：%+v %v %+v", result.receipt, result.err, d.State())
	}
	if _, err := d.Undo(command(d, "undo-saved")); err != nil || !d.State().Dirty {
		t.Fatalf("Undo离开保存状态未标dirty：%v", err)
	}
	if _, err := d.Redo(command(d, "redo-saved")); err != nil || d.State().Dirty {
		t.Fatalf("Redo回保存数据未清dirty：%v", err)
	}
}

func TestResidentSaveFailuresAndProtectedIdentity(t *testing.T) {
	d, output := fakeSaveDocument(t)
	applyOK(t, d, "edit", Edit{Add: []PlacementSpec{simplePlacement(0, 0)}})
	before := d.State()
	oldOutput := []byte("既有输出")
	if err := os.WriteFile(output, oldOutput, 0o600); err != nil {
		t.Fatal(err)
	}
	wantError := errors.New("保存受控失败")
	d.saver = func(string, string, map[string][]byte, mpq.SaveChecks, mpq.Logf) error { return wantError }
	if _, err := d.SaveAs(output); !errors.Is(err, wantError) || d.State() != before {
		t.Fatalf("保存失败改变checkpoint：%v %+v", err, d.State())
	}
	got, _ := os.ReadFile(output)
	if !bytes.Equal(got, oldOutput) {
		t.Fatal("失败保存改变既有输出")
	}
	if _, err := d.SaveAs(d.sourcePath); !errors.Is(err, ErrInvalidEdit) {
		t.Fatalf("允许覆盖原图：%v", err)
	}
	alias := filepath.Join(filepath.Dir(output), "source-hardlink.w3x")
	if err := os.Link(d.sourcePath, alias); err != nil {
		t.Fatal(err)
	}
	if _, err := d.SaveAs(alias); !errors.Is(err, ErrInvalidEdit) {
		t.Fatalf("允许经硬链接覆盖原图：%v", err)
	}
	protected := filepath.Join(filepath.Dir(output), "client.mpq")
	if err := os.WriteFile(protected, []byte("客户端"), 0o600); err != nil {
		t.Fatal(err)
	}
	d.protected = append(d.protected, protected)
	if _, err := d.SaveAs(protected); !errors.Is(err, ErrInvalidEdit) {
		t.Fatalf("允许覆盖受保护归档：%v", err)
	}
	if err := os.WriteFile(d.sourcePath, []byte("外部改图"), 0o600); err != nil {
		t.Fatal(err)
	}
	called := false
	d.saver = func(string, string, map[string][]byte, mpq.SaveChecks, mpq.Logf) error { called = true; return nil }
	if _, err := d.SaveAs(output); !errors.Is(err, mpq.ErrBaseChanged) || called || d.State() != before {
		t.Fatalf("原图污染仍保存：%v called=%v", err, called)
	}
}

type fixtureReader struct {
	files  map[string][]byte
	reads  map[string]int
	err    error
	closed bool
}

func (r *fixtureReader) read(name string) ([]byte, error) {
	r.reads[name]++
	if r.err != nil {
		return nil, r.err
	}
	data, ok := r.files[name]
	if !ok {
		return nil, ErrMemberNotFound
	}
	return bytes.Clone(data), nil
}

func (r *fixtureReader) close() error { r.closed = true; return nil }

func TestResidentOriginalCacheBoundsAndFailures(t *testing.T) {
	t.Run("专用纹理共享与普通读取隔离", r86uOriginalTextureView)
	d := fixtureDocument(t, 3, 3, 0, OpenOptions{ReadCacheBytes: 10})
	r := &fixtureReader{files: map[string][]byte{"a": []byte("12345678"), "b": []byte("87654321"), "large": bytes.Repeat([]byte{1}, 20)}, reads: make(map[string]int)}
	d.reader = r
	first, err := d.ReadOriginalMember("A")
	if err != nil {
		t.Fatal(err)
	}
	first[0] = 0
	second, _ := d.ReadOriginalMember("a")
	if r.reads["a"] != 1 || string(second) != "12345678" {
		t.Fatal("缓存不是不可变自有正文")
	}
	d.ReadOriginalMember("b")
	d.ReadOriginalMember("a")
	d.ReadOriginalMember("large")
	d.ReadOriginalMember("large")
	if r.reads["a"] != 2 || r.reads["large"] != 2 || d.cache.used > 10 || len(d.cache.items) != 1 {
		t.Fatal("缓存字节限制或大成员不缓存合同失效")
	}
	if _, err := d.ReadOriginalMember("missing"); !errors.Is(err, ErrMemberNotFound) {
		t.Fatal("缺失未用公开sentinel")
	}
	broken := errors.New("原包读取失败")
	r.err = broken
	if _, err := d.ReadOriginalMember("broken"); !errors.Is(err, broken) || errors.Is(err, ErrMemberNotFound) {
		t.Fatal("读取失败被伪装缺失")
	}
	r.err = nil
	d.cache.init(1000)
	for index := 0; index < 300; index++ {
		name := fmt.Sprintf("empty-%d", index)
		r.files[name] = []byte{}
		if _, err := d.ReadOriginalMember(name); err != nil {
			t.Fatal(err)
		}
	}
	if len(d.cache.items) != 256 || d.cache.order.Len() != 256 {
		t.Fatal("空成员绕过缓存条目上限")
	}
	if err := d.Close(); err != nil || !r.closed {
		t.Fatalf("关闭没有释放读者：%v", err)
	}
}

func r86uOriginalTextureView(t *testing.T) {
	t.Helper()
	// 私有reader独占移交不另拷，也不截掉真实容量。
	var cache memberCache
	cache.init(100)
	owned := make([]byte, 8, 32)
	copy(owned, "12345678")
	cache.put("owned", owned)
	got, ok := cache.get("owned")
	if !ok || &got[0] != &owned[0] || cap(got) != 32 || cache.used != 8 {
		t.Fatal("私有独占正文被复制或cap失真")
	}
	d := fixtureDocument(t, 3, 3, 0, OpenOptions{ReadCacheBytes: 8})
	r := &fixtureReader{files: map[string][]byte{"a.blp": []byte("12345678"), "b.blp": []byte("87654321"), "large.blp": bytes.Repeat([]byte{7}, 20), "empty.blp": {}}, reads: map[string]int{}}
	d.reader = r
	state := d.State()
	view, e := d.ReadOriginalTextureView("A.BLP")
	cached, present := d.cache.get("a.blp")
	if e != nil || !present || string(view) != "12345678" || &view[0] != &cached[0] || cap(view) != cap(cached) {
		t.Fatal("首次miss未借缓存同一正文", e)
	}
	r.files["a.blp"][0] = 'x'
	if string(view) != "12345678" {
		t.Fatal("reader移交仍别名外部Map输入")
	}
	r.files["a.blp"][0] = '1'
	copyOut, e := d.ReadOriginalMember("a.blp")
	if e != nil || &copyOut[0] == &view[0] {
		t.Fatal("普通读取失去独占副本", e)
	}
	copyOut[0] = 0
	hit, e := d.ReadOriginalTextureView("a.blp")
	if e != nil || string(hit) != "12345678" || &hit[0] != &view[0] || cap(hit) != cap(view) || r.reads["a.blp"] != 1 {
		t.Fatal("普通返回改写缓存或hit丢共享", e)
	}
	if _, e = d.ReadOriginalTextureView("b.blp"); e != nil {
		t.Fatal(e)
	}
	if _, ok := d.cache.get("a.blp"); ok || string(view) != "12345678" {
		t.Fatal("驱逐覆写已借正文或未守缓存字节限额")
	}
	reloaded, e := d.ReadOriginalTextureView("a.blp")
	if e != nil || r.reads["a.blp"] != 2 || &reloaded[0] == &view[0] || !bytes.Equal(reloaded, view) {
		t.Fatal("驱逐后读取冒用旧借用或失原值", e)
	}
	large, e := d.ReadOriginalTextureView("large.blp")
	if e != nil {
		t.Fatal(e)
	}
	largeAgain, e := d.ReadOriginalTextureView("large.blp")
	if e != nil || r.reads["large.blp"] != 2 || &large[0] == &largeAgain[0] || !bytes.Equal(large, largeAgain) || d.cache.used > 8 {
		t.Fatal("未缓存大成员语义改变", e)
	}
	for i := 0; i < 2; i++ {
		if data, e := d.ReadOriginalTextureView("empty.blp"); e != nil || len(data) != 0 {
			t.Fatal("空成员被当缺失", e)
		}
	}
	if r.reads["empty.blp"] != 1 {
		t.Fatal("空成员未按原条目规则缓存")
	}
	for _, name := range []string{"war3map.w3e", "war3map.doo"} {
		a, e := d.ReadOriginalTextureView(name)
		if e != nil || len(a) == 0 {
			t.Fatal(e)
		}
		first := a[0]
		a[0] ^= 255
		b, e := d.ReadOriginalMember(name)
		if e != nil || b[0] != first {
			t.Fatal("保护原成员被专用口暴露可写别名", name, e)
		}
	}
	if _, e := d.ReadOriginalTextureView("missing.blp"); !errors.Is(e, ErrMemberNotFound) {
		t.Fatal("专用口丢缺失sentinel", e)
	}
	marker := errors.New("专用原成员真实坏读")
	r.err = marker
	if _, e := d.ReadOriginalTextureView("broken.blp"); !errors.Is(e, marker) || errors.Is(e, ErrMemberNotFound) {
		t.Fatal("专用口吞真实坏读", e)
	}
	r.err = nil
	if d.State() != state {
		t.Fatal("原纹理读取改变作者/保存状态")
	}
	if e := d.Close(); e != nil || !r.closed || d.cache.used != 0 || len(d.cache.items) != 0 || string(view) != "12345678" || !bytes.Equal(large, largeAgain) {
		t.Fatal("Close未清引用或覆写已借正文", e)
	}
	if _, e := d.ReadOriginalTextureView("a.blp"); !errors.Is(e, ErrClosed) {
		t.Fatal("关闭后专用读取未拒绝", e)
	}
	if _, e := d.ReadOriginalTextureView("../a.blp"); !errors.Is(e, ErrInvalidEdit) {
		t.Fatal("关闭后的名称错误顺序改变", e)
	}
}

func TestResidentArchiveSaveAndReopen(t *testing.T) {
	dir := testDirectory(t)
	archivePath := filepath.Join(dir, "fixture.mpq")
	a, err := mpq.Create(archivePath, 64)
	if err != nil {
		t.Fatal(err)
	}
	terrain, doodads := fixtureMembers(t, 5, 5, 2)
	unknown := []byte{0x81, 0xff, 0, 7, 0xa4, 0x15}
	for name, value := range map[string][]byte{"war3map.w3e": terrain, doo.FileName: doodads, "unrelated\\opaque.bin": unknown} {
		if err := a.Upsert(name, value); err != nil {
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
	archiveBytes, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	prefix := bytes.Repeat([]byte{0x31}, 512)
	source := filepath.Join(dir, "source.w3x")
	original := append(bytes.Clone(prefix), archiveBytes...)
	if err := os.WriteFile(source, original, 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := Open(source, testOptions(OpenOptions{WorkDir: filepath.Join(dir, "work"), DocumentID: "archive"}))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	applyOK(t, d, "edit", Edit{Add: []PlacementSpec{simplePlacement(7, 8)}, Height: []HeightEdit{{[4]int{2, 2, 2, 2}, 512}}})
	output := filepath.Join(dir, "saved.w3x")
	receipt, err := d.SaveAs(output)
	// raw正向高度不物化WPM（ef07aec），写集只含W3E与DOO。
	if err != nil || receipt.OutputSHA256 == "" || len(receipt.WrittenMembers) != 2 {
		t.Fatalf("原生归档保存失败：%+v %v", receipt, err)
	}
	savedBytes, err := os.ReadFile(output)
	if err != nil || len(savedBytes) < 512 || !bytes.Equal(savedBytes[:512], prefix) {
		t.Fatalf("512字节前缀被改写：%v", err)
	}
	sourceBytes, _ := os.ReadFile(source)
	if !bytes.Equal(sourceBytes, original) {
		t.Fatal("原包被改写")
	}
	reopened, err := Open(output, OpenOptions{WorkDir: filepath.Join(dir, "work")})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	seed, err := reopened.InitialScene()
	if err != nil || len(seed.Placements) != 3 || w3e.GroundHeight(seed.Terrain.Points[(2*5+2)*7:]) != 8704 {
		t.Fatalf("保存后重开作者数据错误：%v", err)
	}
	got, err := reopened.ReadOriginalMember("unrelated/opaque.bin")
	if err != nil || !bytes.Equal(got, unknown) {
		t.Fatalf("未知成员丢失：%v", err)
	}
}

func TestResidentCloseWaitsForSave(t *testing.T) {
	d, output := fakeSaveDocument(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(release) })
	d.saver = func(_ string, _ string, _ map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
		close(entered)
		<-release
		if err := checks.BeforePublish(); err != nil {
			return err
		}
		*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("关闭前发布")))
		return nil
	}
	saved, closed := make(chan error, 1), make(chan error, 1)
	go func() { _, err := d.SaveAs(output); saved <- err }()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("保存未进入受控阶段")
	}
	go func() { closed <- d.Close() }()
	select {
	case <-closed:
		t.Fatal("保存尚未结束却关闭了文档")
	default:
	}
	if !d.State().Saving {
		t.Fatal("等待关闭时保存状态不可读")
	}
	once.Do(func() { close(release) })
	if err := <-saved; err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-closed:
		if err != nil || !d.State().Closed {
			t.Fatalf("关闭失败：%v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("保存后关闭没有完成")
	}
}
