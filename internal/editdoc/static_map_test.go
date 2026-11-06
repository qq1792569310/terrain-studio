package editdoc

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/w3c"
	"terrainstudiokaijuv3/internal/war3/w3r"
)

type staticTestReader struct {
	base  originalReader
	files map[string][]byte
	fail  map[string]error
	reads map[string]int
}

func (r *staticTestReader) read(name string) ([]byte, error) {
	r.reads[name]++
	if err := r.fail[name]; err != nil {
		return nil, err
	}
	if body, ok := r.files[name]; ok {
		return bytes.Clone(body), nil
	}
	if name == "war3map.w3r" || name == "war3map.w3c" || name == "war3map.w3s" {
		return nil, ErrMemberNotFound
	}
	return r.base.read(name)
}
func (r *staticTestReader) close() error { return r.base.close() }

func staticTestDoc(t testing.TB, files map[string][]byte, failures map[string]error) (*Document, *staticTestReader) {
	t.Helper()
	// waterDoc在生产Bind接口上建立真实Native、地形运行根与寻路；静态成员仅在冷读位置冻结。
	d := waterDoc(t)
	reader := &staticTestReader{base: d.reader, files: files, fail: failures, reads: make(map[string]int)}
	d.reader = reader
	d.loadStaticMembers()
	d.publishState()
	if d.nativePoints == nil || d.terrainRuntime == nil {
		t.Fatal("夹具未完成Native与运行根先决条件")
	}
	return d, reader
}

func staticTestBase(t testing.TB, d *Document) string {
	t.Helper()
	directory := testDirectory(t)
	d.sourcePath, d.basePath = filepath.Join(directory, "source.w3x"), filepath.Join(directory, "base.w3x")
	body := []byte("静态作者保存合同的原包替身")
	for _, path := range []string{d.sourcePath, d.basePath} {
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	d.baseSHA = fmt.Sprintf("%x", sha256.Sum256(body))
	d.protected = []string{d.sourcePath, d.basePath}
	d.publishState()
	return filepath.Join(directory, "saved.w3x")
}

func TestStaticMapAuthor(t *testing.T) {
	region := w3r.Region{Rect: [4]float32{-64, -32, 64, 32}, Name: "原区域", CreationNumber: 17, WeatherID: [4]byte{'R', 'A', 'l', 'r'}, AmbientSound: "原环境音", ColorBGRA: [4]byte{9, 8, 7, 6}, BlockCamera: 11, MinimapColor: 99}
	other := region
	other.Name = "重复创建号"
	camera := w3c.Camera{Target: [2]float32{10, 20}, ZOffset: 30, Rotation: 40, AngleOfAttack: 50, Distance: 600, Roll: 7, FOV: 70, FarZ: 5000, NearZ: 1, Name: "原镜头"}
	regionTail, cameraTail := []byte{0xde, 0xad, 0, 0xff}, []byte{0, 0x7f, 0x80, 0x5a}
	regionRaw, err := (&w3r.File{Version: 7, Regions: []w3r.Region{region, other}, Tail: regionTail}).Build()
	if err != nil {
		t.Fatal(err)
	}
	cameraRaw, err := (&w3c.File{Version: 0, Cameras: []w3c.Camera{camera, camera}, Tail: cameraTail}).Build()
	if err != nil {
		t.Fatal(err)
	}
	t.Run("两域事务历史保存与原字段", func(t *testing.T) {
		d, reader := staticTestDoc(t, map[string][]byte{"war3map.w3r": regionRaw, "war3map.w3c": cameraRaw, "war3map.w3s": staticTestSounds("gg_snd_lake")}, nil)
		initial, _ := d.InitialScene()
		regions, err := d.ReadRegions(d.id, d.revision, 0, 1)
		if err != nil || regions.Total != 2 || !regions.HasMore || regions.Items[0].Region != region {
			t.Fatal("合法区域夹具未到分页断言", err)
		}
		cameras, err := d.ReadCameras(d.id, d.revision, 0, 256)
		if err != nil || len(cameras.Items) != 2 || cameras.Items[0].Camera != camera {
			t.Fatal("合法镜头夹具未到分页断言", err)
		}
		regionHandle, cameraHandle := regions.Items[0].Handle, cameras.Items[0].Handle
		expectedNative := d.nativePoints
		check := func(change ChangeSet, err error, mask MetadataMask) {
			t.Helper()
			if err != nil || change.Noop || change.MetadataChanges != mask || change.Native == nil || change.Terrain == nil || len(change.Points)+len(change.Added)+len(change.Removed)+len(change.Updated)+len(change.Pathing)+len(change.DirtyChunks) != 0 {
				t.Fatal("元数据未沿完整事务或误改可视正文", err, change)
			}
			if err := change.Native.Validate(expectedNative); err != nil {
				t.Fatal("元数据Native前驱链失配", err)
			}
			expectedNative = change.Native.After()
		}
		change, err := d.ApplyRegions(command(d, "区域新增"), RegionEdit{Add: []RegionSpec{{Rect: [4]float32{100, 200, 300, 400}}}})
		check(change, err, MetadataRegions)
		name, weather, ambient, color := "编辑区域", [4]byte{'R', 'L', 'h', 'r'}, "gg_snd_lake", [4]byte{1, 2, 3, 4}
		change, err = d.ApplyRegions(command(d, "区域更新"), RegionEdit{Update: []RegionUpdate{{Handle: regionHandle, Name: &name, WeatherID: &weather, AmbientSound: &ambient, ColorBGRA: &color}}})
		check(change, err, MetadataRegions)
		newCamera := camera
		newCamera.Name, newCamera.Target = "", [2]float32{-10, -20}
		change, err = d.ApplyCameras(command(d, "镜头新增"), MapCameraEdit{Add: []w3c.Camera{newCamera}})
		check(change, err, MetadataCameras)
		rotation := float32(45)
		change, err = d.ApplyCameras(command(d, "镜头更新"), MapCameraEdit{Update: []MapCameraUpdate{{Handle: cameraHandle, Rotation: &rotation}}})
		check(change, err, MetadataCameras)
		table, err := d.ReadRegionTable(d.id, d.revision)
		if err != nil || len(table) != 3 || table[0].Name != name || table[0].CreationNumber != 17 || table[0].BlockCamera != 11 || table[0].MinimapColor != 99 || table[1].Region != other || table[2].CreationNumber != 18 || table[2].Name != "Region 018" || table[2].ColorBGRA != ([4]byte{0, 0, 255, 255}) {
			t.Fatal("区域默认、原编号或额外字段失真", err, table)
		}
		cameraPage, _ := d.ReadCameras(d.id, d.revision, 0, 256)
		if cameraPage.Items[0].Rotation != 45 || cameraPage.Items[0].Target != camera.Target || cameraPage.Items[2].Name != "Camera 002" {
			t.Fatal("镜头局部更新或自动命名错误", cameraPage)
		}
		change, err = d.ApplyRegions(command(d, "区域移除"), RegionEdit{Remove: []Handle{table[1].Handle}})
		check(change, err, MetadataRegions)
		change, err = d.ApplyCameras(command(d, "镜头移除"), MapCameraEdit{Remove: []Handle{cameraPage.Items[1].Handle}})
		check(change, err, MetadataCameras)
		for _, mask := range []MetadataMask{MetadataCameras, MetadataRegions} {
			c, e := d.Undo(command(d, fmt.Sprint("撤销", mask)))
			check(c, e, mask)
		}
		restored, _ := d.ReadRegionTable(d.id, d.revision)
		if len(restored) != 3 || restored[1].Handle != table[1].Handle || restored[2].Handle != table[2].Handle {
			t.Fatal("历史未恢复原身份和顺序")
		}
		for _, mask := range []MetadataMask{MetadataRegions, MetadataCameras} {
			c, e := d.Redo(command(d, fmt.Sprint("重做", mask)))
			check(c, e, mask)
		}
		output := staticTestBase(t, d)
		var writes map[string][]byte
		d.saver = func(_, _ string, input map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
			writes = input
			if !bytes.Equal(checks.Members[doo.FileName], d.rawDoodads) {
				return errors.New("静态保存改动了DOO")
			}
			*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("静态副本")))
			return nil
		}
		receipt, err := d.SaveAs(output)
		if err != nil || d.State().Dirty || !slices.Equal(receipt.WrittenMembers, []string{"war3map.w3c", "war3map.w3r"}) {
			t.Fatal("静态写集或保存检查点错误", err, receipt)
		}
		savedRegions, err := w3r.ParseFile(writes["war3map.w3r"])
		if err != nil || savedRegions.Version != 7 || len(savedRegions.Regions) != 2 || savedRegions.Regions[0].BlockCamera != 11 || savedRegions.Regions[0].MinimapColor != 99 || savedRegions.Regions[1].CreationNumber != 18 || !bytes.Equal(savedRegions.Tail, regionTail) {
			t.Fatal("区域原字段或尾正文未写回", err)
		}
		savedCameras, err := w3c.Parse(writes["war3map.w3c"])
		if err != nil || !bytes.Equal(savedCameras.Tail, cameraTail) {
			t.Fatal("地图镜头尾正文未写回", err)
		}
		cold := fixtureDocument(t, 17, 17, 0, OpenOptions{})
		cold.reader = &r2OriginalReader{members: writes}
		cold.loadStaticMembers()
		coldTable, err := cold.ReadRegionTable(cold.id, cold.revision)
		coldCamera, cameraErr := cold.ReadCameras(cold.id, cold.revision, 0, 256)
		if err != nil || cameraErr != nil || len(coldTable) != 2 || len(coldCamera.Items) != 2 || coldTable[0].Name != name || coldCamera.Items[0].Rotation != rotation {
			t.Fatal("静态保存重开失真", err, cameraErr)
		}
		if _, err = d.Undo(command(d, "离开保存点")); err != nil || !d.State().Dirty {
			t.Fatal("撤销未离开静态保存点", err)
		}
		if _, err = d.Redo(command(d, "返回保存点")); err != nil || d.State().Dirty {
			t.Fatal("重做未返回静态保存点", err)
		}
		current, _ := d.InitialScene()
		if !bytes.Equal(current.Terrain.Points, initial.Terrain.Points) || len(current.Placements) != len(initial.Placements) || reader.reads["war3map.w3r"] != 1 || reader.reads["war3map.w3c"] != 1 {
			t.Fatal("热编辑重读成员或改动其它作者域")
		}
		meta := command(d, "省略指纹")
		if c, e := d.ApplyRegions(meta, RegionEdit{Update: []RegionUpdate{{Handle: regionHandle}}}); e != nil || !c.Noop {
			t.Fatal("合法空属性未到Noop", e)
		}
		if _, e := d.ApplyRegions(meta, RegionEdit{Update: []RegionUpdate{{Handle: regionHandle, Name: &name}}}); !errors.Is(e, ErrCommandConflict) {
			t.Fatal("静态指纹遗漏字段存在性", e)
		}
		if _, e := d.ReadRegions(d.id, 1, 0, 1); !errors.Is(e, ErrRevisionConflict) {
			t.Fatal("静态读取未守版本", e)
		}
	})

	t.Run("缺失成员净撤销复用与预算失败", func(t *testing.T) {
		d, _ := staticTestDoc(t, nil, nil)
		before := d.State()
		deny := true
		if err := d.BindHistoryBudgetPolicy(d.id, d.revision, 64<<20, func(q HistoryBudgetQuote) error {
			if deny && q.Phase == HistoryBudgetFinal {
				return ErrHistoryAdmissionBusy
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		spec := RegionEdit{Add: []RegionSpec{{Rect: [4]float32{0, 0, 32, 32}}}}
		meta := command(d, "预算后重试")
		if _, err := d.ApplyRegions(meta, spec); !errors.Is(err, ErrHistoryAdmissionBusy) || d.State() != before {
			t.Fatal("预算拒绝发生部分发布", err)
		}
		deny = false
		if _, err := d.ApplyRegions(meta, spec); err != nil {
			t.Fatal("预算恢复后合法输入未达作者", err)
		}
		page, _ := d.ReadRegions(d.id, d.revision, 0, 256)
		old := page.Items[0].Handle
		if _, err := d.Undo(command(d, "撤销缺失成员新增")); err != nil || d.State().Dirty {
			t.Fatal("净撤销未回原缺失状态", err)
		}
		data, err := d.serialize()
		if err != nil || data.writes["war3map.w3r"] != nil || !slices.Contains(data.missing, "war3map.w3r") {
			t.Fatal("原缺失净撤销被写成空成员", err)
		}
		if _, err := d.ApplyCameras(command(d, "截断区域重做"), MapCameraEdit{Add: []w3c.Camera{camera}}); err != nil {
			t.Fatal(err)
		}
		if _, err := d.ApplyRegions(command(d, "复用区域槽"), spec); err != nil {
			t.Fatal(err)
		}
		page, _ = d.ReadRegions(d.id, d.revision, 0, 256)
		if page.Items[0].Handle.Slot != old.Slot || page.Items[0].Handle.Generation != old.Generation+1 {
			t.Fatal("区域槽未按代次复用")
		}
		if _, err := d.ApplyRegions(command(d, "旧句柄"), RegionEdit{Remove: []Handle{old}}); !errors.Is(err, ErrInvalidEdit) {
			t.Fatal("旧代句柄被接纳", err)
		}
	})

	t.Run("坏布局坏读隔离", func(t *testing.T) {
		for _, kind := range []string{"布局", "读取"} {
			t.Run(kind, func(t *testing.T) {
				body := []byte{3, 0, 0, 0, 0, 0, 0, 0}
				failures := map[string]error{}
				if kind == "读取" {
					failures["war3map.w3r"] = errors.New("受控成员坏读")
				}
				d, _ := staticTestDoc(t, map[string][]byte{"war3map.w3r": body, "war3map.w3c": cameraRaw}, failures)
				if _, err := d.InitialScene(); err != nil {
					t.Fatal("坏静态域阻断地形打开", err)
				}
				if _, err := d.ReadRegions(d.id, d.revision, 0, 1); !errors.Is(err, ErrUnsupported) {
					t.Fatal("坏静态域冒充空表", err)
				}
				if _, err := d.ReadCameras(d.id, d.revision, 0, 1); err != nil {
					t.Fatal("坏区域污染地图镜头", err)
				}
				data, err := d.serialize()
				if err != nil || data.writes["war3map.w3r"] != nil || slices.Contains(data.missing, "war3map.w3r") || kind != "读取" && !bytes.Equal(data.expected["war3map.w3r"], body) {
					t.Fatal("坏成员未原样保全", err)
				}
			})
		}
	})
}
