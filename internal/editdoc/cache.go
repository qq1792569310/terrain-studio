package editdoc

import (
	"bytes"
	"container/list"
	"fmt"
	"strings"
)

type cacheEntry struct {
	name string
	data []byte
}

type memberCache struct {
	limit, used int64
	items       map[string]*list.Element
	order       list.List
}

func (c *memberCache) init(limit int64) {
	c.clear()
	c.limit = limit
	c.items = make(map[string]*list.Element)
}

func (c *memberCache) clear() {
	c.items = nil
	c.order.Init()
	c.used = 0
}

func (c *memberCache) get(name string) ([]byte, bool) {
	item := c.items[name]
	if item == nil {
		return nil, false
	}
	c.order.MoveToFront(item)
	return item.Value.(cacheEntry).data, true
}

// put接管私有reader返回的独占正文；入缓存后所有别名均只读。
func (c *memberCache) put(name string, data []byte) {
	if int64(len(data)) > c.limit {
		return
	}
	for c.order.Len() >= 256 || c.used > c.limit-int64(len(data)) {
		item := c.order.Back()
		entry := item.Value.(cacheEntry)
		c.used -= int64(len(entry.data))
		delete(c.items, entry.name)
		c.order.Remove(item)
	}
	c.items[name] = c.order.PushFront(cacheEntry{name, data})
	c.used += int64(len(data))
}

// memberName 仅折叠经典 MPQ 的 ASCII 大小写与分隔符，不破坏 ANSI 名称字节。
func memberName(name string) (string, error) {
	if name == "" || len(name) > 1024 || strings.IndexByte(name, 0) >= 0 {
		return "", fmt.Errorf("%w：成员名称为空、过长或包含零字节", ErrInvalidEdit)
	}
	name = strings.ReplaceAll(name, "/", "\\")
	if strings.HasPrefix(name, "\\") || strings.Contains(name, ":") {
		return "", fmt.Errorf("%w：成员名称不能是磁盘路径", ErrInvalidEdit)
	}
	for _, part := range strings.Split(name, "\\") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("%w：成员名称含无效路径段", ErrInvalidEdit)
		}
	}
	data := []byte(name)
	for i, value := range data {
		if value >= 'A' && value <= 'Z' {
			data[i] = value + ('a' - 'A')
		}
	}
	return string(data), nil
}

func (d *Document) ReadOriginalMember(name string) ([]byte, error) {
	return d.readOriginalMember(name, false)
}

// ReadOriginalTextureView仅供已确认只读的纹理解码链；返回切片及其真实cap可被资产长期持有。
// 驱逐和Close只解除Doc引用，不覆写正文；普通读口及作者原成员仍返回独立副本。
func (d *Document) ReadOriginalTextureView(name string) ([]byte, error) {
	return d.readOriginalMember(name, true)
}

func (d *Document) readOriginalMember(name string, textureView bool) ([]byte, error) {
	key, err := memberName(name)
	if err != nil {
		return nil, err
	}
	return d.readOriginalMemberKey(key, textureView)
}

func (d *Document) readOriginalMemberKey(key string, textureView bool) ([]byte, error) {
	d.readMu.Lock()
	defer d.readMu.Unlock()
	if d.dead.Load() {
		return nil, ErrClosed
	}
	switch key {
	case "war3map.w3e":
		return bytes.Clone(d.rawTerrain), nil
	case "war3map.doo":
		if !d.dooPresent {
			return nil, ErrMemberNotFound
		}
		return bytes.Clone(d.rawDoodads), nil
	case "war3map.w3r":
		return staticOriginal(&d.regions)
	case "war3map.w3c":
		return staticOriginal(&d.cameras)
	case "war3mapunits.doo":
		return staticOriginal(&d.units.table)
	}
	if data, ok := d.cache.get(key); ok {
		if textureView {
			return data, nil
		}
		return bytes.Clone(data), nil
	}
	if d.reader == nil {
		return nil, fmt.Errorf("%w：%s", ErrMemberNotFound, key)
	}
	data, err := d.reader.read(key)
	if err != nil {
		return nil, err
	}
	d.cache.put(key, data)
	if textureView {
		return data, nil
	}
	return bytes.Clone(data), nil
}
