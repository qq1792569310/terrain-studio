package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"slices"
	"testing"
	"unsafe"
)

// 参照冻结自379b729的逐word流，独立于产品的新分块写法。
func r115NodePoseOldWordKey(r *NodePoseResult) [32]byte {
	h := sha256.New()
	var b [4]byte
	put := func(v float32) { binary.LittleEndian.PutUint32(b[:], math.Float32bits(v)); h.Write(b[:]) }
	for _, v := range r.info.InstanceWorld {
		put(v)
	}
	for _, matrices := range [][]nativeNodeMatrix{r.body.stacks, r.body.worlds} {
		for _, matrix := range matrices {
			for _, v := range matrix {
				put(v)
			}
		}
	}
	var key [32]byte
	copy(key[:], h.Sum(nil))
	return key
}

func r115NodeMatrix(bits [16]uint32) nativeNodeMatrix {
	var matrix nativeNodeMatrix
	for i, value := range bits {
		matrix[i] = math.Float32frombits(value)
	}
	return matrix
}

func TestR115NodePoseBodyKeyAndAllocationVisit(t *testing.T) {
	t.Run("body_key_byte_stream", func(t *testing.T) {
		world := [16]uint32{
			0x3f800000, 0x80000000, 0, 0, 0, 0x3f800000, 0, 0,
			0, 0, 0x3f800000, 0, 0x41200000, 0xc1a00000, 0x41f00000, 0x3f800000,
		}
		stacks := [2][16]uint32{
			{
				0x7fc01234, 0x7fa00001, 0xffc05678, 0x7f800000, 0xff800000, 1, 0x80000001, 0x7f7fffff,
				0xff7fffff, 0x3f000000, 0xbf800000, 0x00800000, 0x80800000, 0x80000000, 0, 0x3f800000,
			},
			{
				0x3f800010, 0x3f800011, 0x3f800012, 0x3f800013, 0x3f800014, 0x3f800015, 0x3f800016, 0x3f800017,
				0x3f800018, 0x3f800019, 0x3f80001a, 0x3f80001b, 0x3f80001c, 0x3f80001d, 0x3f80001e, 0x3f80001f,
			},
		}
		worlds := [2][16]uint32{
			{
				0x40000000, 0x40000001, 0x40000002, 0x40000003, 0x40000004, 0x40000005, 0x40000006, 0x40000007,
				0x40000008, 0x40000009, 0x4000000a, 0x4000000b, 0x4000000c, 0x4000000d, 0x4000000e, 0x4000000f,
			},
			{13: 0x7fc0beef, 15: 0x80000000},
		}
		// 字面gold在产品修改前由旧逐4B LE32流生成，只针对产品BodyKey向量。
		for _, tc := range []struct {
			name, gold             string
			stackCount, worldCount int
		}{
			{"empty_body", "c89dd8ec6b8aac30788cb897f6e35129f36dc6fe6d946c6ede6e212e0c251a6f", 0, 0},
			{"multiple_matrices_ieee", "bd58e8ed3c55675bef230e9d3abd7ece8400a11b6b7241a5dc8a39c284531ba2", 2, 2},
			{"full_buffer", "94f26c1e0ba6baa42f072ccb6d2f375be8f6fc41db2f53f90363bf8cd78d725c", 4, 3},
			{"cross_buffers_with_tail", "eb05ef0f7bbd102ce60cb820b099b5a597b2b4daa2c053cb06ee74fc5f7ded7d", 8, 8},
		} {
			t.Run(tc.name, func(t *testing.T) {
				pose := &NodePoseResult{body: &nodePoseBody{globals: []uint32{17, 29}}}
				pose.info.InstanceWorld = [16]float32(r115NodeMatrix(world))
				for i := 0; i < tc.stackCount; i++ {
					pose.body.stacks = append(pose.body.stacks, r115NodeMatrix(stacks[i%len(stacks)]))
				}
				for i := 0; i < tc.worldCount; i++ {
					pose.body.worlds = append(pose.body.worlds, r115NodeMatrix(worlds[i%len(worlds)]))
				}
				want := r115NodePoseOldWordKey(pose)
				if hex.EncodeToString(want[:]) != tc.gold {
					t.Fatal("旧逐word参照偏离事前冻结gold", hex.EncodeToString(want[:]), tc.gold)
				}
				if got := pose.bodyKey(); got != want {
					t.Fatal("分块写改变World／stacks／worlds字节流", got, want)
				}
				pose.body.globals[0]++
				pose.body.inputKey[0]++
				pose.body.hasInputKey = true
				pose.info.PreF = true
				if got := pose.bodyKey(); got != want {
					t.Fatal("非矩阵元数据进入BodyKey", got, want)
				}
			})
		}
	})

	t.Run("allocation_identity_order_and_first_error", func(t *testing.T) {
		state := &NodeHintState{type0: make([]nodeHint, 1, 3), type3: make([]nodeHint, 2, 4)}
		other := &NodeHintState{type0: state.type0, type3: make([]nodeHint, 1, 2)}
		body := &nodePoseBody{globals: make([]uint32, 2, 4), stacks: make([]nativeNodeMatrix, 2, 3), worlds: make([]nativeNodeMatrix, 1, 2)}
		pose := &NodePoseResult{body: body}
		pose.info.Published = true
		pose.info.RibbonFrameStamp = RibbonFrameStamp{DocID: "r115", PosePublishSerial: 1, SampleSerial: 1}
		stamp := pose.info.RibbonFrameStamp
		stamp.SampleSerial++
		retry, err := pose.Reframe(stamp)
		if err != nil {
			t.Fatal("合法Reframe未到visitor断言", err)
		}
		noBody := &NodePoseResult{}
		roots := []NodePoseBudgetRoot{
			{}, {State: state, Result: pose}, {State: state, Result: pose},
			{State: other, Result: retry}, {Result: noBody}, {Result: retry},
		}
		type allocation struct {
			identity any
			bytes    uint64
		}
		// 字面顺序来自原State→两bank→Result→body→globals→两矩阵访问合同；大小按真实cap。
		want := []allocation{
			{state, uint64(unsafe.Sizeof(*state))},
			{unsafe.SliceData(state.type0), 3 * uint64(unsafe.Sizeof(nodeHint{}))},
			{unsafe.SliceData(state.type3), 4 * uint64(unsafe.Sizeof(nodeHint{}))},
			{pose, uint64(unsafe.Sizeof(*pose))},
			{body, uint64(unsafe.Sizeof(*body))},
			{unsafe.SliceData(body.globals), 4 * uint64(unsafe.Sizeof(uint32(0)))},
			{unsafe.SliceData(body.stacks), 3 * uint64(unsafe.Sizeof(nativeNodeMatrix{}))},
			{unsafe.SliceData(body.worlds), 2 * uint64(unsafe.Sizeof(nativeNodeMatrix{}))},
			{other, uint64(unsafe.Sizeof(*other))},
			{unsafe.SliceData(other.type3), 2 * uint64(unsafe.Sizeof(nodeHint{}))},
			{retry, uint64(unsafe.Sizeof(*retry))},
			{noBody, uint64(unsafe.Sizeof(*noBody))},
		}
		// 同型叶的起点相同而cap不同，仍沿原先到达的切片尺寸，不提升为最大cap。
		hints := make([]nodeHint, 0, 4)
		aliasState := &NodeHintState{type0: hints[:0:2], type3: hints}
		matrices := make([]nativeNodeMatrix, 0, 3)
		aliasBody := &nodePoseBody{globals: make([]uint32, 0, 4), stacks: matrices[:0:2], worlds: matrices}
		aliasPose := &NodePoseResult{body: aliasBody}
		aliasWant := []allocation{
			{aliasState, uint64(unsafe.Sizeof(*aliasState))},
			{unsafe.SliceData(hints), 2 * uint64(unsafe.Sizeof(nodeHint{}))},
			{aliasPose, uint64(unsafe.Sizeof(*aliasPose))},
			{aliasBody, uint64(unsafe.Sizeof(*aliasBody))},
			{unsafe.SliceData(aliasBody.globals), 4 * uint64(unsafe.Sizeof(uint32(0)))},
			{unsafe.SliceData(matrices), 2 * uint64(unsafe.Sizeof(nativeNodeMatrix{}))},
		}
		failure := errors.New("R115首错见证")
		for _, tc := range []struct {
			name  string
			roots []NodePoseBudgetRoot
			want  []allocation
		}{
			{"单根State", []NodePoseBudgetRoot{{State: state}}, want[:3]},
			{"单根Result", []NodePoseBudgetRoot{{Result: pose}}, want[3:8]},
			{"单根八身份", []NodePoseBudgetRoot{{State: state, Result: pose}}, want[:8]},
			{"单根同型叶别名与零长度", []NodePoseBudgetRoot{{State: aliasState, Result: aliasPose}}, aliasWant},
			{"多根重复与共享正文", roots, want},
			{"多根同型叶别名与零长度", []NodePoseBudgetRoot{{State: aliasState, Result: aliasPose}, {State: aliasState, Result: aliasPose}}, aliasWant},
			{"空目录", nil, nil},
			{"空根", []NodePoseBudgetRoot{{}}, nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var got []allocation
				err := VisitNodePoseAllocations(tc.roots, func(identity any, bytes uint64) error {
					got = append(got, allocation{identity, bytes})
					return nil
				})
				if err != nil || !slices.Equal(got, tc.want) {
					t.Fatal("typed身份、首次cap尺寸或回调顺序改变", got, tc.want, err)
				}
				for stop := range tc.want {
					got = nil
					err = VisitNodePoseAllocations(tc.roots, func(identity any, bytes uint64) error {
						got = append(got, allocation{identity, bytes})
						if len(got) == stop+1 {
							return failure
						}
						return nil
					})
					if err != failure || !slices.Equal(got, tc.want[:stop+1]) {
						t.Fatal("visitor没有在原回调首错处停止", stop, got, err)
					}
				}
			})
		}
		oneRoot := []NodePoseBudgetRoot{{State: state, Result: pose}}
		var total, expected uint64
		for _, row := range want[:8] {
			expected += row.bytes
		}
		if allocations := testing.AllocsPerRun(10, func() {
			total = 0
			err = VisitNodePoseAllocations(oneRoot, func(_ any, bytes uint64) error { total += bytes; return nil })
		}); err != nil || allocations != 0 || total != expected {
			t.Fatal("单根访问分配或真实字节改变", allocations, total, expected, err)
		}
	})
}
