package gamedata

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
)

// 真实Storm MPQ只写本测试临时客户端，Open仍走产品发现／最高优先级及只读打开。
func r86amMPQClient(t testing.TB, files map[string][]byte) *Client {
	t.Helper()
	dir := t.TempDir()
	writeClientMPQ(t, filepath.Join(dir, baseArchiveName), files)
	client, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func writeClientMPQ(t testing.TB, path string, files map[string][]byte) {
	t.Helper()
	archive, err := mpq.Create(path, mpq.SuggestMaxFileCount(0, len(files)))
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		if err = archive.Upsert(name, body); err != nil {
			archive.Close()
			t.Fatal(err)
		}
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
}

type r86amReadArchive struct {
	mpq.Archive
	path  string
	body  []byte
	fault error
	reads *int
}

func (a *r86amReadArchive) Path() string    { return a.path }
func (a *r86amReadArchive) Has(string) bool { return true }
func (a *r86amReadArchive) Read(string) ([]byte, error) {
	*a.reads++
	return bytes.Clone(a.body), a.fault
}

func TestR86amClientReadSourceBufferKeepsOwnershipAndSource(t *testing.T) {
	a, b := bytes.Repeat([]byte{1, 2, 3, 4}, 65), bytes.Repeat([]byte{9, 8, 7}, 7)
	c := r86amMPQClient(t, map[string][]byte{"a.bin": a, "b.bin": b})
	owned, source, err := c.ReadSource("a.bin")
	if err != nil || source != c.Paths()[0] || !bytes.Equal(owned, a) {
		t.Fatal("真实MPQ独占读取未贯通", source, err)
	}
	again, _, err := c.ReadSource("a.bin")
	if err != nil || &again[0] == &owned[0] {
		t.Fatal("普通ReadSource失去独占", err)
	}
	again[0] ^= 0xff
	buffer := make([]byte, 0, len(a)+32)
	first, actual, err := c.ReadSourceBuffer("a.bin", buffer)
	if err != nil || actual != source || !bytes.Equal(first, a) || &first[0] != &buffer[:cap(buffer)][0] {
		t.Fatal("真实ReadBuffer未复用caller分配", actual, err)
	}
	second, actual, err := c.ReadSourceBuffer("b.bin", buffer)
	if err != nil || actual != source || len(second) != len(b) || &second[0] != &first[0] || !bytes.Equal(second, b) || !bytes.Equal(first[:len(b)], b) || !bytes.Equal(owned, a) {
		t.Fatal("显式覆盖或原独占体边界改变", actual, err)
	}
	small := make([]byte, 0, 8)
	grown, actual, err := c.ReadSourceBuffer("a.bin", small)
	if err != nil || actual != source || !bytes.Equal(grown, a) || cap(grown) != len(a) || &grown[0] == &small[:cap(small)][0] {
		t.Fatal("真实容量不足读取未独立增长", actual, err)
	}
	if _, actual, err = c.ReadSourceBuffer("missing.bin", buffer); err == nil || actual != "" {
		t.Fatal("缺失冒真实胜出来源", actual, err)
	}
	t.Run("可选能力缺失仍原Read且坏最高覆盖不回退", func(t *testing.T) {
		reads, lowerReads := 0, 0
		patch := &r86amReadArchive{path: "patch", body: a, reads: &reads}
		base := &r86amReadArchive{path: "base", body: b, reads: &lowerReads}
		client := &Client{archives: []mpq.Archive{patch, base}}
		buf := bytes.Repeat([]byte{0xaa}, len(a))
		data, actual, err := client.ReadSourceBuffer("x", buf)
		if err != nil || actual != "patch" || !bytes.Equal(data, a) || buf[0] != 0xaa || &data[0] == &buf[0] || reads != 1 || lowerReads != 0 {
			t.Fatal("fallback未保独占及来源", actual, reads, lowerReads, err)
		}
		fault := errors.New("最高覆盖真实坏读")
		patch.fault = fault
		if _, actual, err = client.ReadSourceBuffer("x", buf); !errors.Is(err, fault) || actual != "patch" || reads != 2 || lowerReads != 0 {
			t.Fatal("坏覆盖降格或重读下层", actual, reads, lowerReads, err)
		}
	})
}

// 同一真实256KiB成员，仅对照原独占读取与显式caller缓冲；不冒整次冷建收益。
func BenchmarkR86amClientMPQReadBuffer(b *testing.B) {
	body := make([]byte, 256<<10)
	for n := range body {
		body[n] = byte(n*131 + n/251)
	}
	c := r86amMPQClient(b, map[string][]byte{"cliff.bin": body})
	for _, reuse := range []bool{false, true} {
		name := "ReadSource"
		if reuse {
			name = "ReadSourceBuffer"
		}
		b.Run(name, func(b *testing.B) {
			buffer := make([]byte, len(body))
			b.ReportAllocs()
			b.SetBytes(int64(len(body)))
			b.ResetTimer()
			for n := 0; n < b.N; n++ {
				var data []byte
				var err error
				if reuse {
					data, _, err = c.ReadSourceBuffer("cliff.bin", buffer)
				} else {
					data, _, err = c.ReadSource("cliff.bin")
				}
				if err != nil || len(data) != len(body) || data[0] != body[0] || data[len(data)-1] != body[len(body)-1] {
					b.Fatal("真实成员读取不完整", err)
				}
			}
		})
	}
}
