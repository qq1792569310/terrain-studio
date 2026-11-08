package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"unsafe"
)

// ResourceMember 是资源准备层已解析的导入文件、W3D/W3B或IMP正文；作者接纳时复制并冻结。
type ResourceMember struct {
	Name string
	Data []byte
}

// resourceRoot 只保留相对本文档原始读面的净覆盖；目录及正文发布后均不可修改。
type resourceRoot struct {
	members map[string][]byte
}

func (r *resourceRoot) lookup(name string) ([]byte, bool) {
	if r == nil {
		return nil, false
	}
	data, ok := r.members[name]
	return data, ok
}

type resourceHistory struct {
	before, after *resourceRoot
	members       []string
}

// ResourceView 冻结创建时的有效资源覆盖，保留既有导入器读口签名。
// 覆盖正文独立保活；未覆盖成员仍借所属Doc的原包读面及其生命周期。
type ResourceView struct {
	original *Document
	root     *resourceRoot
}

func (d *Document) ResourceView() *ResourceView {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return &ResourceView{original: d, root: d.resources}
}

// ReadOriginalMember 在本视图中读取当前有效成员，返回调用方独占副本。
func (v *ResourceView) ReadOriginalMember(name string) ([]byte, error) {
	return v.readMember(name, false)
}

// ReadOriginalTextureView 只向纹理只读消费者借正文；后续编辑、撤销和关闭均不覆写。
func (v *ResourceView) ReadOriginalTextureView(name string) ([]byte, error) {
	return v.readMember(name, true)
}

func (v *ResourceView) readMember(name string, textureView bool) ([]byte, error) {
	key, err := memberName(name)
	if err != nil {
		return nil, err
	}
	if v == nil || v.original == nil {
		return nil, ErrClosed
	}
	if data, ok := v.root.lookup(key); ok {
		if textureView {
			return data, nil
		}
		return bytes.Clone(data), nil
	}
	return v.original.readOriginalMemberKey(key, textureView)
}

func (v *ResourceView) OriginalMemberSize(name string) (uint64, error) {
	key, err := memberName(name)
	if err != nil {
		return 0, err
	}
	if v == nil || v.original == nil {
		return 0, ErrClosed
	}
	if data, ok := v.root.lookup(key); ok {
		return uint64(len(data)), nil
	}
	return v.original.originalMemberSizeKey(key)
}

func (v *ResourceView) HasOriginalMember(name string) (bool, error) {
	key, err := memberName(name)
	if err != nil {
		return false, err
	}
	if v == nil || v.original == nil {
		return false, ErrClosed
	}
	if _, ok := v.root.lookup(key); ok {
		return true, nil
	}
	return v.original.hasOriginalMemberKey(key)
}

// WithMembers 创建未提交候选；不改变作者版本、历史或当前资源资格。
func (v *ResourceView) WithMembers(members []ResourceMember) (*ResourceView, error) {
	ordered, err := normalizeResourceMembers(members)
	if err != nil {
		return nil, err
	}
	next, _, _, err := v.withMembers(ordered)
	if err != nil {
		return nil, err
	}
	return &ResourceView{original: v.original, root: next}, nil
}

func normalizeResourceMembers(members []ResourceMember) ([]ResourceMember, error) {
	ordered := make([]ResourceMember, len(members))
	for i, member := range members {
		key, err := memberName(member.Name)
		if err != nil {
			return nil, err
		}
		ordered[i] = ResourceMember{Name: key, Data: member.Data}
	}
	slices.SortFunc(ordered, func(a, b ResourceMember) int { return strings.Compare(a.Name, b.Name) })
	for i := 1; i < len(ordered); i++ {
		if ordered[i-1].Name == ordered[i].Name {
			return nil, fmt.Errorf("%w：资源成员重复：%s", ErrInvalidEdit, ordered[i].Name)
		}
	}
	return ordered, nil
}

// 名称已在公开写入口归一化；这里只生成私有候选，原包坏读不得当作成员缺失。
func (v *ResourceView) withMembers(members []ResourceMember) (*resourceRoot, []string, []string, error) {
	if v == nil || v.original == nil {
		return nil, nil, nil, ErrClosed
	}
	next := v.root
	var changed, missing []string
	for _, member := range members {
		current, covered := v.root.lookup(member.Name)
		if covered && bytes.Equal(current, member.Data) {
			continue
		}
		original, err := v.original.readOriginalMemberKey(member.Name, true)
		present := err == nil
		if err != nil && !errors.Is(err, ErrMemberNotFound) {
			return nil, nil, nil, err
		}
		if !covered && present && bytes.Equal(original, member.Data) {
			continue
		}
		if next == v.root {
			next = &resourceRoot{members: make(map[string][]byte, len(members))}
			if v.root != nil {
				maps.Copy(next.members, v.root.members)
			}
		}
		if present && bytes.Equal(original, member.Data) {
			delete(next.members, member.Name)
		} else {
			next.members[member.Name] = bytes.Clone(member.Data)
		}
		changed = append(changed, member.Name)
		if !present {
			missing = append(missing, member.Name)
		}
	}
	if next != nil && len(next.members) == 0 {
		next = nil
	}
	return next, changed, missing, nil
}

// 沿现命令memo指纹核重试正文，不将摘要作为资源完整性或身份合同。
func resourceFingerprint(meta Meta, members []ResourceMember) [32]byte {
	h := sha256.New()
	h.Write([]byte("resources\x00"))
	var value [8]byte
	put := func(n uint64) {
		binary.LittleEndian.PutUint64(value[:], n)
		h.Write(value[:])
	}
	put(meta.ExpectedRevision)
	put(uint64(len(members)))
	for _, member := range members {
		put(uint64(len(member.Name)))
		h.Write([]byte(member.Name))
		put(uint64(len(member.Data)))
		h.Write(member.Data)
	}
	return [32]byte(h.Sum(nil))
}

// ImportResources 将已准备好的资源作为一笔作者事务接入普通历史栈。
func (d *Document) ImportResources(meta Meta, members []ResourceMember) (ChangeSet, error) {
	if err := d.lockWrite(); err != nil {
		return ChangeSet{}, err
	}
	defer d.unlockWrite()
	d.resetNativeCandidate()
	defer d.resetNativeCandidate()
	ordered, err := normalizeResourceMembers(members)
	if err != nil {
		return ChangeSet{}, err
	}
	result, fingerprint, replayed, err := d.beginFingerprint(meta, resourceFingerprint(meta, ordered))
	if err != nil || replayed {
		return result, err
	}
	if d.stroke != nil {
		return ChangeSet{}, ErrStrokeActive
	}
	view := &ResourceView{original: d, root: d.resources}
	next, changed, missing, err := view.withMembers(ordered)
	if err != nil {
		return ChangeSet{}, err
	}
	if len(changed) == 0 {
		result.Noop = true
		d.remember(result, fingerprint)
		return result, nil
	}
	if d.revision == math.MaxUint64 {
		return ChangeSet{}, fmt.Errorf("%w：文档版本耗尽", ErrInvalidEdit)
	}
	terrain, err := d.planTerrain(meta, nil, true, nil, 0)
	if err != nil {
		return ChangeSet{}, err
	}
	native, err := d.nativeDelta(nil)
	if err != nil {
		return ChangeSet{}, err
	}
	if err := d.bindTerrainPathing(terrain, nil, nil); err != nil {
		return ChangeSet{}, err
	}
	history := &resourceHistory{before: d.resources, after: next, members: changed}
	entry := historyEntry{resources: history, cost: resourceHistoryCost(history)}
	historyPlan, err := d.appendHistoryPlan(entry)
	if err != nil {
		return ChangeSet{}, err
	}
	if err := d.checkPoliciesTerrain(nil, nil, nil, nil, nil, terrain); err != nil {
		return ChangeSet{}, err
	}
	// 从此处起没有可失败步骤；覆盖根和地形作者身份在同一锁内一次安装。
	d.dropRedo()
	d.installResources(next)
	if len(missing) != 0 && d.resourceMissing == nil {
		d.resourceMissing = make(map[string]struct{}, len(missing))
	}
	for _, name := range missing {
		d.resourceMissing[name] = struct{}{}
	}
	d.installTerrain(terrain)
	if native != nil {
		d.nativePoints = native.after
		result.Native = native
	}
	historyPlan.install(d)
	d.cursor++
	d.historyUsed += entry.cost
	d.revision++
	result.Revision, result.Terrain = d.revision, terrain
	result.ResourcesChanged, result.ResourceMembers = true, slices.Clone(changed)
	d.remember(result, fingerprint)
	d.publishState()
	return result, nil
}

func resourceHistoryCost(h *resourceHistory) int64 {
	n := historyEntryBaseCost + int64(unsafe.Sizeof(*h)) + int64(cap(h.members))*int64(unsafe.Sizeof(""))
	if h.after != nil {
		n += int64(unsafe.Sizeof(*h.after)) + int64(len(h.after.members))*int64(unsafe.Sizeof(ResourceMember{}))
	}
	for _, name := range h.members {
		n += int64(len(name))
		if body, ok := h.after.lookup(name); ok {
			n += int64(cap(body))
		}
	}
	return n
}

func (d *Document) installResources(next *resourceRoot) {
	d.resources = next
	d.resourceDirty = !sameResourceRoots(next, d.savedResources)
}

func sameResourceRoots(a, b *resourceRoot) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || len(a.members) != len(b.members) {
		return false
	}
	for name, body := range a.members {
		other, ok := b.members[name]
		if !ok || !bytes.Equal(body, other) {
			return false
		}
	}
	return true
}

func (d *Document) serializeResources(out *saveData) {
	if d.resources != nil {
		for name, body := range d.resources.members {
			out.writes[name], out.expected[name] = body, body
		}
	}
	for name := range d.resourceMissing {
		if _, present := d.resources.lookup(name); !present {
			out.missing = append(out.missing, name)
		}
	}
	slices.Sort(out.missing)
	out.savedResources = d.resources
}
