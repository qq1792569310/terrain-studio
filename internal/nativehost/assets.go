package nativehost

import (
	"embed"
	"fmt"
	"sync"

	"kaijuengine.com/engine/assets"
)

//go:embed stock/*
var stockAssets embed.FS

// AssetDatabase 持有本项目运行资源；渲染器可用 Cache 接入自己嵌入的 shader/SPV。
type AssetDatabase struct {
	mu    sync.RWMutex
	cache map[string][]byte
}

func NewAssetDatabase() *AssetDatabase {
	return &AssetDatabase{cache: make(map[string][]byte)}
}

func (*AssetDatabase) PostWindowCreate(assets.PostWindowCreateHandle) error { return nil }

func (a *AssetDatabase) Cache(key string, data []byte) {
	a.mu.Lock()
	a.cache[key] = append([]byte(nil), data...)
	a.mu.Unlock()
}

func (a *AssetDatabase) CacheRemove(key string) {
	a.mu.Lock()
	delete(a.cache, key)
	a.mu.Unlock()
}

func (a *AssetDatabase) CacheClear() {
	a.mu.Lock()
	clear(a.cache)
	a.mu.Unlock()
}

func (a *AssetDatabase) Exists(key string) bool {
	a.mu.RLock()
	_, ok := a.cache[key]
	a.mu.RUnlock()
	if ok {
		return true
	}
	file, err := stockAssets.Open("stock/" + key)
	if err != nil {
		return false
	}
	_ = file.Close()
	return true
}

func (a *AssetDatabase) Read(key string) ([]byte, error) {
	a.mu.RLock()
	data, ok := a.cache[key]
	a.mu.RUnlock()
	if ok {
		return data, nil
	}
	data, err := stockAssets.ReadFile("stock/" + key)
	if err != nil {
		return nil, fmt.Errorf("原生运行资源 %q 不可读：%w", key, err)
	}
	return data, nil
}

func (a *AssetDatabase) ReadText(key string) (string, error) {
	data, err := a.Read(key)
	return string(data), err
}

func (a *AssetDatabase) Close() { a.CacheClear() }
