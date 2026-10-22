// mpq 包在 StormLib 之上提供 MPQ 归档的高层操作：
// Open/OpenRW/Create、Read/Upsert/Remove、枚举、临时副本写回（MapSave）
// 以及 CAME 深度保护头的检测与修复（formats/mpq-w3x.md §3.4）。
package mpq

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// MPQ 魔数（MPQ 头起始 4 字节）。
var mpqMagic = [4]byte{'M', 'P', 'Q', 0x1A}

// cameMarker 是 CAME 保护器写进 MPQ 头 +4（HeaderSize 字段）的标记 'CAME'（小端 u32 = 0x454D4143）。
const cameMarker uint32 = 0x454D4143

// CAME 扫描常量（原工具 _detect_came_protection）。
const (
	cameScanWindow = 8192 // 只扫文件头前 8192 字节
	cameScanStep   = 512  // .w3x 的 MPQ 头按 512 对齐
)

// DetectCAME 检测文件是否被 CAME 深度保护改写了 MPQ 头。
// 命中时返回 MPQ 头偏移；未命中返回 ok=false。
func DetectCAME(path string) (mpqOffset int, ok bool, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, false, fmt.Errorf("mpq: DetectCAME(%q): %w", path, err)
	}
	defer f.Close()
	header := make([]byte, cameScanWindow)
	n, err := io.ReadFull(f, header)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return 0, false, fmt.Errorf("mpq: DetectCAME(%q): %w", path, err)
	}
	header = header[:n]
	limit := cameScanWindow
	if len(header) < limit {
		limit = len(header)
	}
	for off := 0; off+8 <= limit; off += cameScanStep {
		if header[off] != mpqMagic[0] || header[off+1] != mpqMagic[1] ||
			header[off+2] != mpqMagic[2] || header[off+3] != mpqMagic[3] {
			continue
		}
		if binary.LittleEndian.Uint32(header[off+4:]) == cameMarker {
			return off, true, nil
		}
	}
	return 0, false, nil
}

// RepairCAMETo 把被 CAME 改写的文件修复后写入 dstPath（不改原文件）：
// HeaderSize(+4)→32、FormatVersion(+12)→0、ArchiveSize(+8)→min(文件长-偏移, 0xFFFFFFFF)。
func RepairCAMETo(srcPath, dstPath string, mpqOffset int) error {
	raw, err := repairedCAMEBytes(srcPath, mpqOffset)
	if err != nil {
		return err
	}
	if dstInfo, err := os.Stat(dstPath); err == nil {
		srcInfo, err := os.Stat(srcPath)
		if err != nil {
			return fmt.Errorf("mpq: RepairCAME(%q): %w", srcPath, err)
		}
		if os.SameFile(srcInfo, dstInfo) {
			return fmt.Errorf("mpq: RepairCAME: 修复目标不能覆盖源文件")
		}
	}
	if err := os.WriteFile(dstPath, raw, 0o644); err != nil {
		return fmt.Errorf("mpq: RepairCAME 写临时副本: %w", err)
	}
	return nil
}

// 临时副本写入CreateTemp返回的原句柄，不关闭后按可替换路径重新打开写入。
func repairCAMEToWriter(srcPath string, dst io.Writer, mpqOffset int) error {
	raw, err := repairedCAMEBytes(srcPath, mpqOffset)
	if err != nil {
		return err
	}
	n, err := dst.Write(raw)
	if err == nil && n != len(raw) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return fmt.Errorf("mpq: RepairCAME 写自有临时句柄: %w", err)
	}
	return nil
}

func repairedCAMEBytes(srcPath string, mpqOffset int) ([]byte, error) {
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, fmt.Errorf("mpq: RepairCAME(%q): %w", srcPath, err)
	}
	if mpqOffset < 0 || len(raw) < 16 || mpqOffset > len(raw)-16 ||
		raw[mpqOffset] != mpqMagic[0] || raw[mpqOffset+1] != mpqMagic[1] ||
		raw[mpqOffset+2] != mpqMagic[2] || raw[mpqOffset+3] != mpqMagic[3] {
		return nil, fmt.Errorf("mpq: RepairCAME(%q): 偏移 %d 处不是 MPQ 头", srcPath, mpqOffset)
	}
	binary.LittleEndian.PutUint32(raw[mpqOffset+4:], 32)
	archiveSize := uint64(len(raw) - mpqOffset)
	if archiveSize > 0xFFFFFFFF {
		archiveSize = 0xFFFFFFFF
	}
	binary.LittleEndian.PutUint32(raw[mpqOffset+8:], uint32(archiveSize))
	binary.LittleEndian.PutUint16(raw[mpqOffset+12:], 0)
	return raw, nil
}
