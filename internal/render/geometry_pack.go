package render

import (
	"fmt"
	"math"
	"strings"
	"sync"

	"kaijuengine.com/rendering"
)

// R86：FW每个几何各自vkAllocateMemory（顶点、索引各一次）。本机驱动对设备本地分配按64KiB取整，
// 353×353真实图首帧共134565次分配（原始约653MiB）即取整到8.6GiB，超过7.83GiB heap0而OOM，其中地表族小网格65437个。
// 这里把地表族小网格按登记顺序拼进共享页：同页顶点相接、索引按页内基点改写，绘制时只把
// SceneDrawRun换成页几何并加页内FirstIndex。页内全部成员退休后才退休页几何。
// 只收顶点着色器不读gl_VertexIndex的地表族；模型geoset的model.vert按gl_VertexIndex取原UV，保持独立。
var packedGeometryKinds = map[string]bool{"chunk": true, "shade-geometry": true, "cliff": true, "water": true, "blight": true, "ground-image": true}

const (
	packedPageVertices = 32768
	packedPageIndices  = 98304
	// 虚Ref的Epoch取FW目录不会签发的值；Slot/Generation非零保持Valid语义。
	packedEpoch = math.MaxUint64
)

type packedPage struct {
	vertices []rendering.Vertex
	indices  []uint32
	ref      rendering.SceneResourceRef
	live     int
	after    uint64
	members  []uint32
}

type packedMember struct {
	page       *packedPage
	firstIndex uint32
}

type geometryPacker struct {
	resourceOwner
	mu      sync.Mutex
	open    *packedPage
	members map[uint32]packedMember
	next    uint32
	pages   uint64
}

func newGeometryPacker(inner resourceOwner) *geometryPacker {
	return &geometryPacker{resourceOwner: inner, members: make(map[uint32]packedMember)}
}

// key形如v3/<scene>/<kind>/...；其它几何及超页大网格仍走独立分配。
func packedGeometryKind(key string) bool {
	parts := strings.SplitN(key, "/", 4)
	return len(parts) == 4 && parts[0] == "v3" && packedGeometryKinds[parts[2]]
}

func (p *geometryPacker) CreateGeometry(key string, vertices []rendering.Vertex, indices []uint32) (rendering.SceneResourceRef, error) {
	if !packedGeometryKind(key) || len(vertices) == 0 || len(indices) == 0 || len(vertices) > packedPageVertices || len(indices) > packedPageIndices {
		return p.resourceOwner.CreateGeometry(key, vertices, indices)
	}
	for _, index := range indices {
		if uint64(index) >= uint64(len(vertices)) {
			return rendering.SceneResourceRef{}, fmt.Errorf("场景冷几何索引越界")
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.open != nil && (len(p.open.vertices)+len(vertices) > packedPageVertices || len(p.open.indices)+len(indices) > packedPageIndices) {
		if err := p.sealLocked(); err != nil {
			return rendering.SceneResourceRef{}, err
		}
	}
	if p.open == nil {
		p.open = &packedPage{}
	}
	page := p.open
	base, first := uint32(len(page.vertices)), uint32(len(page.indices))
	page.vertices = append(page.vertices, vertices...)
	for _, index := range indices {
		page.indices = append(page.indices, base+index)
	}
	p.next++
	p.members[p.next] = packedMember{page: page, firstIndex: first}
	page.members = append(page.members, p.next)
	page.live++
	return rendering.SceneResourceRef{Slot: p.next, Generation: 1, Epoch: packedEpoch}, nil
}

// 把当前开放页登记为一个FW几何；之后该页只读，新网格进新页。
func (p *geometryPacker) sealLocked() error {
	page := p.open
	if page == nil {
		return nil
	}
	if page.live == 0 {
		p.dropLocked(page)
		p.open = nil
		return nil
	}
	p.pages++
	ref, err := p.resourceOwner.CreateGeometry(fmt.Sprintf("v3/packed/%d", p.pages), page.vertices, page.indices)
	if err != nil {
		return err
	}
	page.ref = ref
	page.vertices, page.indices = nil, nil
	p.open = nil
	return nil
}

func (p *geometryPacker) dropLocked(page *packedPage) {
	for _, id := range page.members {
		delete(p.members, id)
	}
	page.members = nil
}

func (p *geometryPacker) Retire(ref rendering.SceneResourceRef, after uint64) error {
	if ref.Epoch != packedEpoch {
		return p.resourceOwner.Retire(ref, after)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	m, ok := p.members[ref.Slot]
	if !ok {
		return fmt.Errorf("场景打包几何Ref不存在或已退休")
	}
	delete(p.members, ref.Slot)
	page := m.page
	page.live--
	page.after = max(page.after, after)
	if page.live > 0 || page == p.open {
		return nil
	}
	p.dropLocked(page)
	return p.resourceOwner.Retire(page.ref, page.after)
}

// 冻结包定稿后、固定资源前调用：先封存仍开放的页，再把虚Ref换成页几何与页内索引起点。
func (p *geometryPacker) translate(packet *rendering.SceneFramePacket) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range packet.Passes {
		runs := packet.Passes[i].Runs
		for j := range runs {
			if runs[j].Geometry.Epoch != packedEpoch {
				continue
			}
			m, ok := p.members[runs[j].Geometry.Slot]
			if !ok {
				return fmt.Errorf("场景打包几何Ref不存在或已退休")
			}
			if m.page == p.open {
				if err := p.sealLocked(); err != nil {
					return err
				}
			}
			runs[j].Geometry = m.page.ref
			runs[j].FirstIndex += m.firstIndex
		}
	}
	return nil
}

func (p *geometryPacker) Capabilities() rendering.SceneDeviceCapabilities {
	if c, ok := p.resourceOwner.(interface {
		Capabilities() rendering.SceneDeviceCapabilities
	}); ok {
		return c.Capabilities()
	}
	return rendering.SceneDeviceCapabilities{}
}
