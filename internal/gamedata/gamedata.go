// Package gamedata 只读访问本机经典魔兽客户端（MPQ 版）的游戏数据。
//
// 与 terraincopy-go 的约定一致：按游戏补丁覆盖顺序
// war3patch.mpq → war3xlocal.mpq → war3x.mpq → war3.mpq 打开，
// 基础 war3.mpq 必需。目录内的其它 MPQ 按不区分大小写的文件名排序，
// 仅补充标准归档中缺失的资源。客户端归档均以只读方式打开。
package gamedata

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/slk"
)

const baseArchiveName = "war3.mpq"

// 补丁覆盖顺序，与游戏一致：排在前面的归档优先。
var archiveOrder = []string{"war3patch.mpq", "war3xlocal.mpq", "war3x.mpq", baseArchiveName}

// Client 是一组按优先级排列的只读客户端归档。
type Client struct {
	Dir      string
	paths    []string
	archives []mpq.Archive
	mu       sync.Mutex
}

// Discover 只检查指定目录中的经典游戏归档，返回按优先级排序的路径。
func Discover(dir string) ([]string, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("gamedata: 请选择包含 war3.mpq 的魔兽客户端目录")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("gamedata: 无法确定客户端目录: %w", err)
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, fmt.Errorf("gamedata: 无法读取客户端目录 %s: %w", abs, err)
	}
	found := map[string]string{}
	for _, entry := range entries {
		lower := strings.ToLower(entry.Name())
		if filepath.Ext(lower) != ".mpq" || entry.IsDir() && !slices.Contains(archiveOrder, lower) {
			continue
		}
		if prior, ok := found[lower]; ok {
			return nil, fmt.Errorf("gamedata: 客户端目录含大小写重复的归档 %s 与 %s", prior, entry.Name())
		}
		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("gamedata: 无法检查 %s: %w", entry.Name(), err)
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("gamedata: %s 不是普通文件", entry.Name())
		}
		found[lower] = entry.Name()
	}
	if found[baseArchiveName] == "" {
		return nil, fmt.Errorf("gamedata: 目录 %s 缺少 war3.mpq；当前只支持 MPQ 客户端，不支持 CASC", abs)
	}
	paths := make([]string, 0, len(found))
	for _, name := range archiveOrder {
		if actual, ok := found[name]; ok {
			paths = append(paths, filepath.Join(abs, actual))
			delete(found, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(found)) {
		paths = append(paths, filepath.Join(abs, found[name]))
	}
	return paths, nil
}

// Open 打开目录中的全部客户端归档。已发现但打不开的归档会明确报错，不回退旧数据。
func Open(dir string) (*Client, error) {
	paths, err := Discover(dir)
	if err != nil {
		return nil, err
	}
	c := &Client{Dir: filepath.Dir(paths[0]), paths: paths, archives: make([]mpq.Archive, len(paths))}
	for i, p := range paths {
		a, err := mpq.Open(p)
		if err != nil {
			c.Close()
			return nil, fmt.Errorf("gamedata: 打开 %s: %w", filepath.Base(p), err)
		}
		c.archives[i] = a
	}
	return c, nil
}

// Paths 返回实际打开的归档路径。
func (c *Client) Paths() []string {
	out := make([]string, len(c.paths))
	copy(out, c.paths)
	return out
}

// Files 返回已打开的归档数量。
func (c *Client) Files() int { return len(c.archives) }

// Has 报告文件是否存在于任一归档。
func (c *Client) Has(name string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, a := range c.archives {
		if a == nil {
			continue
		}
		if a.Has(name) {
			return true
		}
	}
	return false
}

// Read 按优先级读取文件。
func (c *Client) Read(name string) ([]byte, error) {
	data, _, err := c.ReadSource(name)
	return data, err
}

// ReadSource在一次实际读取中保留最高优先级来源，坏覆盖不回退下一归档。
func (c *Client) ReadSource(name string) ([]byte, string, error) {
	return c.ReadSourceBuffer(name, nil)
}

// ReadSourceBuffer沿同一选源路径显式借用调用方缓冲；底层不支持时仍独占Read。
// 非nil缓冲可被本次读取或失败覆盖，Client不持有它；nil保持ReadSource的独占语义。
func (c *Client) ReadSourceBuffer(name string, buffer []byte) ([]byte, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, a := range c.archives {
		if a == nil {
			continue
		}
		if !a.Has(name) {
			continue
		}
		var data []byte
		var err error
		if reusable, ok := a.(interface {
			ReadBuffer(string, []byte) ([]byte, error)
		}); ok && buffer != nil {
			data, err = reusable.ReadBuffer(name, buffer)
		} else {
			data, err = a.Read(name)
		}
		if err != nil {
			return nil, a.Path(), fmt.Errorf("gamedata: 读取 %s: %w", name, err)
		}
		return data, a.Path(), nil
	}
	return nil, "", fmt.Errorf("gamedata: 客户端归档中没有 %s", name)
}

// Close 关闭全部归档。
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var firstErr error
	for i, a := range c.archives {
		if a == nil {
			continue
		}
		if err := a.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		c.archives[i] = nil
	}
	return firstErr
}

// TerrainArt 是 TerrainArt\Terrain.slk 与 CliffTypes.slk 的查询接口。
type TerrainArt struct {
	Ground *slk.Table
	Cliffs *slk.Table
}

// TerrainArt 解析并返回地形艺术定义表。
func (c *Client) TerrainArt() (*TerrainArt, error) {
	ground, err := c.readSLK(`TerrainArt\Terrain.slk`)
	if err != nil {
		return nil, err
	}
	cliffs, err := c.readSLK(`TerrainArt\CliffTypes.slk`)
	if err != nil {
		return nil, err
	}
	return &TerrainArt{Ground: ground, Cliffs: cliffs}, nil
}

func (c *Client) readSLK(name string) (*slk.Table, error) {
	data, err := c.Read(name)
	if err != nil {
		return nil, err
	}
	t, err := slk.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("gamedata: 解析 %s: %w", name, err)
	}
	return t, nil
}

// Doodads 是 Doodads\Doodads.slk 的查询接口（装饰物的模型与美术变化数）。
type Doodads struct {
	Table *slk.Table
}

// Doodads 解析并返回装饰物定义表（游戏目录）。
func (c *Client) Doodads() (*Doodads, error) {
	data, err := c.Read(`Doodads\Doodads.slk`)
	if err != nil {
		return nil, err
	}
	table, err := slk.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("gamedata: 解析 Doodads.slk: %w", err)
	}
	return &Doodads{Table: table}, nil
}

// ParseDoodads 从字节解析 Doodads.slk（地图内的覆盖优先）。
func ParseDoodads(data []byte) (*Doodads, error) {
	table, err := slk.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("gamedata: 解析 Doodads.slk: %w", err)
	}
	return &Doodads{Table: table}, nil
}

// Model 返回装饰物 ID 对应的模型路径（未定义返回空串）。
func (d *Doodads) Model(id [4]byte) string {
	if d == nil || d.Table == nil {
		return ""
	}
	row := d.Table.Row(string(id[:]))
	if row == nil {
		row = d.Table.RowFold(string(id[:]))
	}
	if row == nil {
		return ""
	}
	return strings.TrimSpace(row["file"])
}

// TexturePath 返回装饰物的贴图路径（pathtex 列），没有定义时返回空串。
func (d *Doodads) TexturePath(id [4]byte) string {
	if d == nil || d.Table == nil {
		return ""
	}
	row := d.Table.Row(string(id[:]))
	if row == nil {
		row = d.Table.RowFold(string(id[:]))
	}
	if row == nil {
		return ""
	}
	return strings.TrimSpace(row["pathtex"])
}

// Variations 返回该装饰物的美术变化数（file 后缀 0..n-1），没有定义时为 0。
func (d *Doodads) Variations(id [4]byte) int {
	if d == nil || d.Table == nil {
		return 0
	}
	row := d.Table.Row(string(id[:]))
	if row == nil {
		row = d.Table.RowFold(string(id[:]))
	}
	if row == nil {
		return 0
	}
	var n int
	if _, err := fmt.Sscanf(strings.TrimSpace(row["numvar"]), "%d", &n); err != nil {
		return 0
	}
	return n
}

// Destructables 是 Units\DestructableData.slk 的查询接口。
//
// 树、箱子、木桶这类"可破坏物"不在这张表以外的任何地方：war3map.doo 里
// 摆放的树（ATtr/NTtw/…）就是可破坏物，模型与贴图都要从这里取。
type Destructables struct {
	Table *slk.Table
}

// Destructables 解析并返回可破坏物定义表（游戏目录）。
func (c *Client) Destructables() (*Destructables, error) {
	data, err := c.Read(`Units\DestructableData.slk`)
	if err != nil {
		return nil, err
	}
	table, err := slk.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("gamedata: 解析 DestructableData.slk: %w", err)
	}
	return &Destructables{Table: table}, nil
}

// ParseDestructables 从字节解析 DestructableData.slk（地图内的覆盖优先）。
func ParseDestructables(data []byte) (*Destructables, error) {
	table, err := slk.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("gamedata: 解析 DestructableData.slk: %w", err)
	}
	return &Destructables{Table: table}, nil
}

// Row 返回可破坏物 ID 对应的行。
func (d *Destructables) Row(id [4]byte) map[string]string {
	if d == nil || d.Table == nil {
		return nil
	}
	if row := d.Table.Row(string(id[:])); row != nil {
		return row
	}
	return d.Table.RowFold(string(id[:]))
}

// Model 返回模型路径（不含变化编号后缀）；未定义返回空串。
func (d *Destructables) Model(id [4]byte) string {
	row := d.Row(id)
	if row == nil {
		return ""
	}
	return strings.TrimSpace(row["file"])
}

// Variations 返回美术变化数（模型文件名后缀 0..n-1）；没有定义时返回 0。
func (d *Destructables) Variations(id [4]byte) int {
	row := d.Row(id)
	if row == nil {
		return 0
	}
	var n int
	if _, err := fmt.Sscanf(strings.TrimSpace(row["numvar"]), "%d", &n); err != nil {
		return 0
	}
	return n
}

// TextureFile 返回引擎用来替换模型贴图的路径（模型里的贴图槽是空串时），
// 形如 ReplaceableTextures\AshenvaleTree\AshenTree；没有定义时返回空串。
func (d *Destructables) TextureFile(id [4]byte) string {
	row := d.Row(id)
	if row == nil {
		return ""
	}
	value := strings.TrimSpace(row["texfile"])
	if value == "" || value == "_" || value == "-" || value == "none" {
		return ""
	}
	return value
}

// TextureID 返回 texfile 对应的可替换贴图 ID（11…37 的地形贴图族），没有则为 0。
func (d *Destructables) TextureID(id [4]byte) uint32 {
	row := d.Row(id)
	if row == nil {
		return 0
	}
	var n uint32
	if _, err := fmt.Sscanf(strings.TrimSpace(row["texid"]), "%d", &n); err != nil {
		return 0
	}
	if n > 1<<20 {
		return 0
	}
	return n
}

// JoinPath 把 SLK 的 dir/file 字段拼成归档内路径，缺少扩展名时补 .blp。
func JoinPath(dir, file, ext string) string {
	if strings.TrimSpace(file) == "" {
		return ""
	}
	name := file
	if strings.TrimSpace(dir) != "" {
		name = strings.TrimRight(dir, `\/`) + `\` + file
	}
	if filepath.Ext(strings.ReplaceAll(name, `\`, "/")) == "" {
		name += ext
	}
	return name
}

// GroundTexture 返回地面纹理 ID 对应的 BLP 归档路径；ID 未定义时返回空串。
func (a *TerrainArt) GroundTexture(id [4]byte) string {
	if a == nil || a.Ground == nil {
		return ""
	}
	key := string(id[:])
	row := a.Ground.RowFold(key)
	if row == nil {
		return ""
	}
	return JoinPath(row["dir"], row["file"], ".blp")
}

// GroundTextureCandidates 返回正常地面的格式尝试顺序，不改变 SLK 原始定义。
func (a *TerrainArt) GroundTextureCandidates(id [4]byte) []string {
	return GroundTextureCandidates(a.GroundTexture(id))
}

// GroundTextureCandidates 对齐经典地面入口：去掉扩展后，先尝试 TGA，再尝试 BLP。
// 各候选内部独立执行地图/客户端来源优先级，不把规则推广到模型或其他资源。
func GroundTextureCandidates(name string) []string {
	if strings.TrimSpace(name) == "" {
		return nil
	}
	ext := filepath.Ext(strings.ReplaceAll(name, `\`, "/"))
	stem := name[:len(name)-len(ext)]
	return []string{stem + ".tga", stem + ".blp"}
}

// CliffTextures 返回悬崖纹理 ID 的候选 BLP 路径（含按底图字母的变体），按优先级排列。
func (a *TerrainArt) CliffTextures(id [4]byte, tileset byte) []string {
	if a == nil || a.Cliffs == nil {
		return nil
	}
	key := string(id[:])
	row := a.Cliffs.RowFold(key)
	if row == nil {
		return nil
	}
	base := JoinPath(row["texdir"], row["texfile"], ".blp")
	if base == "" {
		return nil
	}
	out := []string{base}
	for _, c := range []byte{tileset, id[1]} {
		if c == 0 {
			continue
		}
		variant := JoinPath(row["texdir"], string(c)+"_"+row["texfile"], ".blp")
		if variant != "" && variant != base {
			out = append(out, variant)
		}
	}
	return out
}

// GroundTileOfCliff 返回悬崖行里指定的地面纹理 ID（groundtile 或 uppertile）。
func (a *TerrainArt) GroundTileOfCliff(id [4]byte, upper bool) string {
	if a == nil || a.Cliffs == nil {
		return ""
	}
	row := a.Cliffs.RowFold(string(id[:]))
	if row == nil {
		return ""
	}
	if upper {
		return row["uppertile"]
	}
	return row["groundtile"]
}
