package editdoc

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/pathidentity"
	"terrainstudiokaijuv3/internal/war3/doo"
)

type saveFunction func(source, output string, writes map[string][]byte, checks mpq.SaveChecks, logf mpq.Logf) error

func saveArchive(source, output string, writes map[string][]byte, checks mpq.SaveChecks, logf mpq.Logf) error {
	return mpq.SaveChecked(source, output, writes, nil, checks, logf)
}

type saveData struct {
	savedSpecialTailKey  [32]byte
	writes               map[string][]byte
	expected             map[string][]byte
	missing              []string
	savedPoints          [][7]byte
	savedAlive           map[Handle]struct{}
	savedValues          map[Handle]Placement
	savedPathing         []byte
	savedGroundIDs       [][4]byte
	savedCliffIDs        [][4]byte
	savedNativeAuthorKey [32]byte
	savedShadow          []byte
	savedResources       *resourceRoot
}

// serialize 只在 SaveAs 持操作锁时调用；查询读者仍能并行访问稳定的作者正文。
// 未变成员直接使用不可变原字节，变化成员在此才分配完整写出流。
func (d *Document) serialize() (saveData, error) {
	out := saveData{writes: make(map[string][]byte), expected: make(map[string][]byte), savedAlive: make(map[Handle]struct{}, d.aliveCount), savedValues: make(map[Handle]Placement, d.aliveCount)}
	terrain := d.rawTerrain
	pointRewrite := d.originalDiff != 0
	if d.nativePoints != nil {
		pointRewrite = d.nativePoints.AuthorKey() != d.nativeOriginalAuthorKey
		out.savedNativeAuthorKey = d.nativePoints.AuthorKey()
	}
	rewrite := !sameGroundIDs(d.terrain.GroundIDs, d.originalGroundIDs) || !sameGroundIDs(d.terrain.CliffIDs, d.originalCliffIDs) || pointRewrite
	if rewrite {
		current := *d.terrain
		count := int(d.terrain.Width) * int(d.terrain.Height)
		current.Points = make([]byte, count*7)
		for i := 0; i < count; i++ {
			p, e := d.pointKnown(i)
			if e != nil {
				return saveData{}, fmt.Errorf("保存原生点%d：%w", i, e)
			}
			copy(current.Points[i*7:], p[:])
		}
		terrain = current.Build()
		end := d.pointOffset + count*7
		terrain = append(terrain, d.rawTerrain[end:]...)
		out.writes["war3map.w3e"] = terrain
	}
	out.expected["war3map.w3e"] = terrain
	out.savedSpecialTailKey = d.specialPersistenceInfo().CurrentTailKey
	specialRewrite := d.specialCanonical && out.savedSpecialTailKey != d.specialPersistenceInfo().OriginalTailKey
	if d.originalRemoved != 0 || d.newAlive != 0 || d.originalUpdated != 0 || specialRewrite {
		tail, e := d.encodeCurrentSpecial()
		if e != nil {
			return saveData{}, e
		}
		file := doo.File{Version: d.dooVersion, SubVersion: d.dooSub, Special: tail, Entries: make([]doo.Entry, 0, d.aliveCount)}
		for _, slot := range d.orderedSlots() {
			file.Entries = append(file.Entries, slot.entry)
		}
		data, err := file.Build()
		if err != nil {
			return saveData{}, fmt.Errorf("序列化摆放表：%w", err)
		}
		if d.dooPresent && d.originalRemoved == 0 && d.newAlive == 0 && d.originalUpdated == 0 {
			prefix := len(d.rawDoodads) - len(d.dooSpecial)
			if prefix < 16 {
				return saveData{}, ErrInvalidEdit
			}
			data = make([]byte, prefix+len(tail))
			copy(data, d.rawDoodads[:prefix])
			copy(data[prefix:], tail)
		}
		out.writes[doo.FileName], out.expected[doo.FileName] = data, data
	} else if d.dooPresent {
		out.expected[doo.FileName] = d.rawDoodads
	} else {
		out.missing = []string{doo.FileName}
	}
	// 冷WPM原字节与四层冷建分别保留；首次真实依赖编辑后，按格比较本次暖态selector3
	// 与打开时派生基线：偏离的格写派生（含sticky31留下的差异），其余格写原字节。
	if err := d.serializeStatic(&out); err != nil {
		return saveData{}, err
	}
	if err := d.serializeShadow(&out); err != nil {
		return saveData{}, err
	}
	d.serializeResize(&out)
	d.serializeResources(&out)
	if d.pathing != nil && d.pathing.touched {
		body := d.pathing.diskBody()
		out.writes["war3map.wpm"], out.expected["war3map.wpm"] = body, body
		out.savedPathing = bytes.Clone(body[16:])
	}
	count := int(d.terrain.Width) * int(d.terrain.Height)
	out.savedPoints = make([][7]byte, count)
	for index := range out.savedPoints {
		if rewrite {
			p, e := d.pointKnown(index)
			if e != nil {
				return saveData{}, e
			}
			out.savedPoints[index] = p
		} else {
			out.savedPoints[index] = d.pointValue(index)
		}
	}
	out.savedGroundIDs = append([][4]byte(nil), d.terrain.GroundIDs...)
	out.savedCliffIDs = append([][4]byte(nil), d.terrain.CliffIDs...)
	for index := range d.slots {
		if slot := &d.slots[index]; slot.alive {
			out.savedAlive[slot.placement.Handle] = struct{}{}
			out.savedValues[slot.placement.Handle] = slot.placement
		}
	}
	return out, nil
}

func (d *Document) validateDestination(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("%w：保存路径为空", ErrInvalidEdit)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	for _, protected := range d.protected {
		if protected == "" {
			continue
		}
		same, err := pathidentity.Same(abs, protected)
		if err != nil {
			return "", fmt.Errorf("核实保存目的地：%w", err)
		}
		if same {
			return "", fmt.Errorf("%w：禁止覆盖原图、客户端归档或文档基底", ErrInvalidEdit)
		}
	}
	if d.ownedDir != "" {
		inside, err := pathidentity.DirectoryContains(d.ownedDir, abs)
		if err != nil {
			return "", err
		}
		if inside {
			return "", fmt.Errorf("%w：保存目的地不能位于文档私有目录", ErrInvalidEdit)
		}
	}
	if info, err := os.Stat(abs); err == nil && info.IsDir() {
		return "", fmt.Errorf("%w：保存目的地是目录", ErrInvalidEdit)
	} else if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	return abs, nil
}

func (d *Document) verifyOriginal() error {
	digest, err := fileDigest(d.sourcePath)
	if err != nil {
		return fmt.Errorf("核实原图身份：%w", err)
	}
	if digest != d.baseSHA {
		return mpq.ErrBaseChanged
	}
	return nil
}

// SaveAs 在工作线程执行。保存操作锁阻止作者写入，State 和查询不经此锁。
// 序列化、原包复制和原生回读均不持作者数据锁，界面仍能读取 Saving 状态。
func (d *Document) SaveAs(path string) (SaveReceipt, error) {
	if d.dead.Load() {
		return SaveReceipt{}, ErrClosed
	}
	d.mu.RLock()
	active := d.stroke != nil
	d.mu.RUnlock()
	if active {
		return SaveReceipt{}, ErrStrokeActive
	}
	if !d.opMu.TryLock() {
		return SaveReceipt{}, ErrBusy
	}
	defer d.opMu.Unlock()
	if d.dead.Load() {
		return SaveReceipt{}, ErrClosed
	}
	d.mu.RLock()
	active = d.stroke != nil
	d.mu.RUnlock()
	if active {
		return SaveReceipt{}, ErrStrokeActive
	}
	output, err := d.validateDestination(path)
	if err != nil {
		return SaveReceipt{}, err
	}
	d.mu.Lock()
	d.saving = true
	d.publishState()
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		d.saving = false
		d.publishState()
		d.mu.Unlock()
	}()
	if err := d.verifyOriginal(); err != nil {
		return SaveReceipt{}, err
	}
	data, err := d.serialize()
	if err != nil {
		return SaveReceipt{}, err
	}
	d.dropUnchangedWrites(&data)
	receipt := SaveReceipt{DocID: d.id, Revision: d.revision, Path: output, BaseSHA256: d.baseSHA}
	for name := range data.writes {
		receipt.WrittenMembers = append(receipt.WrittenMembers, name)
	}
	slices.Sort(receipt.WrittenMembers)
	checks := mpq.SaveChecks{BaseSHA256: d.baseSHA, Members: data.expected, Missing: data.missing, PublishedSHA256: &receipt.OutputSHA256,
		BeforePublish: func() error {
			if _, err := d.validateDestination(output); err != nil {
				return err
			}
			return d.verifyOriginal()
		}}
	if err := d.saver(d.basePath, output, data.writes, checks, d.logf); err != nil {
		return SaveReceipt{}, err
	}
	if digest, err := hex.DecodeString(receipt.OutputSHA256); err != nil || len(digest) != 32 {
		return SaveReceipt{}, fmt.Errorf("保存未返回有效的已发布字节身份")
	}
	d.mu.Lock()
	d.savedGroundIDs = data.savedGroundIDs
	d.savedCliffIDs = data.savedCliffIDs
	d.savedResources, d.resourceDirty = data.savedResources, false
	d.specialSavedTailKey = data.savedSpecialTailKey
	d.nativeSavedAuthorKey = data.savedNativeAuthorKey
	d.savedAlive = data.savedAlive
	d.savedPoints, d.savedValues = data.savedPoints, data.savedValues
	d.heightDiff, d.placementDiff = 0, 0
	d.regions.checkpoint()
	d.cameras.checkpoint()
	d.units.table.checkpoint()
	if data.savedPathing != nil {
		d.pathing.saved = data.savedPathing
		d.pathing.diff = 0
		d.pathing.headerDiff = false
	}
	if data.savedShadow != nil {
		d.shadow.saved, d.shadow.diff = data.savedShadow, 0
	}
	d.savedRevision = receipt.Revision
	if d.resize != nil {
		d.resize.saved = true
	}
	d.publishState()
	d.mu.Unlock()
	d.logf("[V3文档] 另存完成：版本%d，写入%d个成员，原包保持只读", receipt.Revision, len(receipt.WrittenMembers))
	return receipt, nil
}
