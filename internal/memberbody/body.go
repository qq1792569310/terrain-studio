// Package memberbody 为归档和文档提供独立于上层包的不可变成员正文。
package memberbody

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
)

// Body 是可复制的值句柄，底层对象和切片均不导出。
// 改写调用方自己的句柄不会改写其它所有者；零值表示空正文，存在事实由上层维护。
type Body struct {
	storage *bodyStorage
}

type bodyStorage struct {
	data []byte
	hash [sha256.Size]byte
}

// New 隔离调用方输入；不提供要求调用方自行证明独占的移交入口。
func New(data []byte) Body {
	copy := bytes.Clone(data)
	return Body{storage: &bodyStorage{data: copy, hash: sha256.Sum256(copy)}}
}

func (b Body) Len() int {
	if b.storage == nil {
		return 0
	}
	return len(b.storage.data)
}

func (b Body) Copy() []byte {
	if b.storage == nil {
		return nil
	}
	return bytes.Clone(b.storage.data)
}

func (b Body) Hash() [sha256.Size]byte {
	if b.Len() == 0 {
		return sha256.Sum256(nil)
	}
	return b.storage.hash
}

func (b Body) Equal(other Body) bool {
	if b == other {
		return true
	}
	if b.Len() != other.Len() || b.Hash() != other.Hash() {
		return false
	}
	if b.Len() == 0 {
		return true
	}
	return bytes.Equal(b.storage.data, other.storage.data)
}

func (b Body) EqualBytes(data []byte) bool {
	if b.Len() == 0 {
		return len(data) == 0
	}
	return bytes.Equal(b.storage.data, data)
}

func (b Body) ReadAt(destination []byte, offset int64) (int, error) {
	if offset < 0 {
		return 0, fmt.Errorf("memberbody: 读取偏移不能为负数")
	}
	if offset >= int64(b.Len()) {
		return 0, io.EOF
	}
	n := copy(destination, b.storage.data[int(offset):])
	if n < len(destination) {
		return n, io.EOF
	}
	return n, nil
}

// Writer可留存或修改传入切片，因此写出也使用独立副本。
func (b Body) WriteTo(writer io.Writer) (int64, error) {
	if b.Len() == 0 {
		return 0, nil
	}
	n, err := writer.Write(b.Copy())
	if n < 0 || n > b.Len() {
		return 0, fmt.Errorf("memberbody: 写入者返回无效长度%d", n)
	}
	if n < b.Len() && err == nil {
		err = io.ErrShortWrite
	}
	return int64(n), err
}
