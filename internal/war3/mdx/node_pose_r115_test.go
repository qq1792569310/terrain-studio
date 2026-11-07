package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

// 参照冻结自379b729的逐word流，独立于产品的新分块写法。
func r115NodePoseOldWordKey(r *NodePoseResult) [32]byte {
	h := sha256.New()
	var b [4]byte
	put := func(v float32) { binary.LittleEndian.PutUint32(b[:], math.Float32bits(v)); h.Write(b[:]) }
	for _, v := range r.body.instanceWorld {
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
				pose.body.instanceWorld = [16]float32(r115NodeMatrix(world))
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
				// 第十六批摘要可缓存；元数据排除断言必须另建未缓存正文，不能借旧key掩盖计算。
				metadata := &NodePoseResult{info: pose.info, body: &nodePoseBody{globals: slices.Clone(pose.body.globals), stacks: pose.body.stacks, worlds: pose.body.worlds, instanceWorld: pose.body.instanceWorld}}
				metadata.body.globals[0]++
				metadata.body.inputKey[0]++
				metadata.body.hasInputKey = true
				metadata.info.PreF = true
				if got := metadata.bodyKey(); got != want {
					t.Fatal("非矩阵元数据进入BodyKey", got, want)
				}
			})
		}
	})

	t.Run("lazy_key_concurrency_and_shared_roots", func(t *testing.T) {
		measure := func(roots []NodePoseBudgetRoot) (uint64, uint64) {
			var exact, upper uint64
			if err := VisitNodePoseAllocations(roots, func(_ any, bytes uint64) error { exact += bytes; return nil }); err != nil {
				t.Fatal(err)
			}
			if err := VisitNodePoseAllocationsUpper(roots, func(bytes uint64) error { upper += bytes; return nil }); err != nil {
				t.Fatal(err)
			}
			return exact, upper
		}
		definitions, _ := r77CompileAttachments(t, []byte(r86axStaticNodeSource), ClassicTextMDL)
		d := definitions.NodePose
		cold, err := d.NewState()
		if err != nil {
			t.Fatal(err)
		}
		state, first := r86axPrepareNode(t, d, cold, r86axNodeInput(0, 1))
		in := r86axNodeInput(50, 2)
		static, err := first.ReuseStatic(in.Stamp, in.Time, r49Camera())
		if err != nil || static.body != first.body || first.body.bodyKey.Load() != nil || first.ClassicInput(73).Time != r86axNodeInput(0, 1).Time {
			t.Fatal("Prepare、静态重封或轻读面提前计算摘要", err)
		}
		roots := []NodePoseBudgetRoot{{State: state, Result: first}}
		before, upperBefore := measure(roots)
		quote, err := d.Quote()
		if err != nil || before != upperBefore || before+32 != quote.StateBytes+quote.ResultBytes || first.body.bodyKey.Load() != nil {
			t.Fatal("未请求摘要的真实占用或32字节预留错误", before, upperBefore, quote, err)
		}
		want := r115NodePoseOldWordKey(first)
		start, values := make(chan struct{}), make(chan [32]byte, 16)
		for i := range 16 {
			go func() {
				<-start
				pose := first
				if i%2 != 0 {
					pose = static
				}
				values <- pose.Info().BodyKey
			}()
		}
		close(start)
		for range 16 {
			if got := <-values; got != want {
				t.Fatal("并发Info未返回原字流摘要", got, want)
			}
		}
		key := first.body.bodyKey.Load()
		after, upperAfter := measure(roots)
		if key == nil || *key != want || static.body.bodyKey.Load() != key || after-before != 32 || upperAfter-upperBefore != 32 || after != quote.StateBytes+quote.ResultBytes {
			t.Fatal("并发缓存、静态共享或实际32字节归账错误", before, after, upperBefore, upperAfter)
		}

		source := strings.Replace(r86axStaticNodeSource, `Helper "middle" { ObjectId 1, Parent 0, }`, `Helper "middle" { ObjectId 1, Parent 0, Translation 1 { DontInterp, 0:{3,4,5}, } }`, 1)
		dynamicDefinitions, _ := r77CompileAttachments(t, []byte(source), ClassicTextMDL)
		dynamic := dynamicDefinitions.NodePose
		dynamicCold, err := dynamic.NewState()
		if err != nil {
			t.Fatal(err)
		}
		dynamicState, original := r86axPrepareNode(t, dynamic, dynamicCold, r86axNodeInput(0, 1))
		in = r86axNodeInput(50, 2)
		in.Previous = original
		_, uncached := r86axPrepareNode(t, dynamic, dynamicState, in)
		if uncached.body == original.body || unsafe.SliceData(uncached.body.stacks) != unsafe.SliceData(original.body.stacks) || unsafe.SliceData(uncached.body.worlds) != unsafe.SliceData(original.body.worlds) || uncached.body.bodyKey.Load() != nil || original.body.bodyKey.Load() != nil {
			t.Fatal("动态复用没有保独立外壳或提前请求摘要")
		}
		originalInfo := original.Info()
		originalKey := original.body.bodyKey.Load()
		_, cached := r86axPrepareNode(t, dynamic, dynamicState, in)
		if cached.body == original.body || cached.body.bodyKey.Load() != originalKey || uncached.body.bodyKey.Load() != nil {
			t.Fatal("动态复用未分享已有值或旧候选持有回链")
		}
		one, _ := measure([]NodePoseBudgetRoot{{Result: original}})
		two, upperTwo := measure([]NodePoseBudgetRoot{{Result: original}, {Result: cached}})
		cachedOnly, _ := measure([]NodePoseBudgetRoot{{Result: cached}})
		if two-one != uint64(unsafe.Sizeof(NodePoseResult{})+unsafe.Sizeof(nodePoseBody{})) || upperTwo != one+cachedOnly {
			t.Fatal("多根共享矩阵和摘要没有按真实身份去重", one, two, upperTwo, cachedOnly)
		}
		in.InstanceWorld[12]++
		_, changed := r86axPrepareNode(t, dynamic, dynamicState, in)
		if changed.body.bodyKey.Load() != nil || changed.body.instanceWorld != in.InstanceWorld {
			t.Fatal("不同World错误继承摘要")
		}
		if changed.Info().BodyKey != r115NodePoseOldWordKey(changed) || changed.Info().BodyKey == originalInfo.BodyKey || changed.body.bodyKey.Load() == originalKey || original.Info() != originalInfo {
			t.Fatal("不同World摘要未独立或覆盖旧正文")
		}
		if uncached.Info().BodyKey != originalInfo.BodyKey || uncached.body.bodyKey.Load() == originalKey {
			t.Fatal("未继承缓存的独立正文没有自行计算同值")
		}

		ribbonSource := r37Source(r46Translation, 200, true)
		ribbon := r16New(t, r16Compile(t, ribbonSource))
		pre2 := r13System(t)
		pre2Key := PRE2ModelKey{"r16", 1, 1}
		r13Construct(t, pre2, r16PRE2Definition(t, ribbonSource), pre2Key)
		pre2 = r16PRE2Candidate(t, pre2, r16Stamp(1))
		candidate := r16Candidate(t, ribbon, 1, 1)
		pose := r16Pose(0)
		pose.NodeDomain = ClassicNodeGameArithmetic
		if err := candidate.Publish(pose, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 1, nil }, PublishPRE2Node: func(node *ModelNodePublication) error { return pre2.PublishModelNode(pre2Key, node) }}); err != nil {
			t.Fatal(err)
		}
		ribbon, publication, err := candidate.Freeze()
		if err != nil {
			t.Fatal(err)
		}
		unrequestedClone, err := ribbon.CloneNative(RibbonModelKey{"r16", 2, 1}, 100, r16Budget())
		if err != nil || publication.nodePose.body.bodyKey.Load() != nil || unrequestedClone.publication.nodePose.body.bodyKey.Load() != nil {
			t.Fatal("显式Clone提前计算未请求摘要", err)
		}
		publishedInfo := publication.nodePose.Info()
		cachedClone, err := ribbon.CloneNative(RibbonModelKey{"r16", 3, 1}, 100, r16Budget())
		if err != nil {
			t.Fatal(err)
		}
		cloneBody := cachedClone.publication.nodePose.body
		if cloneBody == publication.nodePose.body || cloneBody.bodyKey.Load() != publication.nodePose.body.bodyKey.Load() || cloneBody.hasInputKey || cloneBody.inputKey != ([32]byte{}) || unsafe.SliceData(cloneBody.stacks) == unsafe.SliceData(publication.nodePose.body.stacks) || unsafe.SliceData(cloneBody.worlds) == unsafe.SliceData(publication.nodePose.body.worlds) || cachedClone.publication.nodePose.Info().BodyKey != publishedInfo.BodyKey || unrequestedClone.publication.nodePose.body.bodyKey.Load() != nil {
			t.Fatal("显式Clone没有保持深复制正文及仅已有摘要共享")
		}
	})

	t.Run("allocation_identity_order_and_first_error", func(t *testing.T) {
		state := &NodeHintState{type0: make([]nodeHint, 1, 3), type3: make([]nodeHint, 2, 4)}
		other := &NodeHintState{type0: state.type0, type3: make([]nodeHint, 1, 2)}
		body := &nodePoseBody{globals: make([]uint32, 2, 4), stacks: make([]nativeNodeMatrix, 2, 3), worlds: make([]nativeNodeMatrix, 1, 2)}
		pose := &NodePoseResult{body: body}
		pose.info.Published = true
		pose.info.RibbonFrameStamp = RibbonFrameStamp{DocID: "r115", PosePublishSerial: 1, SampleSerial: 1}
		pose.bodyKey()
		cachedKey := body.bodyKey.Load()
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
		// 字面顺序来自原State→两bank→Result→body→globals→两矩阵访问合同；第十六批已请求摘要追加末尾。
		want := []allocation{
			{state, uint64(unsafe.Sizeof(*state))},
			{unsafe.SliceData(state.type0), 3 * uint64(unsafe.Sizeof(nodeHint{}))},
			{unsafe.SliceData(state.type3), 4 * uint64(unsafe.Sizeof(nodeHint{}))},
			{pose, uint64(unsafe.Sizeof(*pose))},
			{body, uint64(unsafe.Sizeof(*body))},
			{unsafe.SliceData(body.globals), 4 * uint64(unsafe.Sizeof(uint32(0)))},
			{unsafe.SliceData(body.stacks), 3 * uint64(unsafe.Sizeof(nativeNodeMatrix{}))},
			{unsafe.SliceData(body.worlds), 2 * uint64(unsafe.Sizeof(nativeNodeMatrix{}))},
			{cachedKey, 32},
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
			{"单根Result", []NodePoseBudgetRoot{{Result: pose}}, want[3:9]},
			{"单根九身份", []NodePoseBudgetRoot{{State: state, Result: pose}}, want[:9]},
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
		for _, row := range want[:9] {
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
