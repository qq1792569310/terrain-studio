package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"unsafe"
)

type NativeTileQueryRepresentation uint8

const (
	NativeTileQueryUnknown NativeTileQueryRepresentation = iota
	NativeTileQueryKnownUniform00
)

type NativeTileQueryInfo struct {
	DocID                                               string
	SourceSHA                                           [32]byte
	LayoutKey, SourceProfileKey, StateKey               Key
	TargetRoleKey, QueryRoleKey                         Key
	ProducerTraceKey, ConsumeTraceKey, Pending8Key      Key
	EditorTerrainMode                                   uint32
	RulesAbsent                                         bool
	Representation                                      NativeTileQueryRepresentation
	TargetValue, QueryValue                             byte
	Width, Height, RowStride                            uint32
	Pending8Count, LastProducedCount, LastConsumedCount uint32
	Order, LastProducerOrder, LastConsumeOrder          uint64
	ValueBufferBytes, DescriptorBytes                   uint64
}

const (
	ScheduleTileQueryProduce ScheduleActionKind = 12
	ScheduleTileQueryConsume ScheduleActionKind = 13
)

func (s *State) NativeTileQueryInfo() NativeTileQueryInfo {
	if !s.Scheduled() {
		return NativeTileQueryInfo{}
	}
	return s.schedule.tileQuery
}

func newNativeTileQuery(s *State) NativeTileQueryInfo {
	if s.profile.EditorTerrainMode != 1 {
		return NativeTileQueryInfo{}
	}
	q := NativeTileQueryInfo{DocID: s.stamp.DocumentID, SourceSHA: s.stamp.SourceSHA, LayoutKey: s.layout.info.Key, EditorTerrainMode: 1, RulesAbsent: true, Representation: NativeTileQueryKnownUniform00, Width: s.layout.info.Width - 1, Height: s.layout.info.Height - 1, DescriptorBytes: uint64(unsafe.Sizeof(NativeTileQueryInfo{}))}
	q.RowStride = q.Width
	q.SourceProfileKey = Key(sha256.Sum256([]byte("R25/KKWEEditorPreview/Mode1/RulesAbsent/Uniform00/1")))
	q.TargetRoleKey = Key(sha256.Sum256([]byte("R25/this621/target00/1")))
	q.QueryRoleKey = Key(sha256.Sum256([]byte("R25/this625/query00/1")))
	sealNativeTileQuery(&q)
	return q
}

func sealNativeTileQuery(q *NativeTileQueryInfo) {
	if q.Representation == NativeTileQueryUnknown {
		return
	}
	var b [256]byte
	o := 0
	for _, k := range [7]Key{q.LayoutKey, q.SourceProfileKey, q.TargetRoleKey, q.QueryRoleKey, q.ProducerTraceKey, q.ConsumeTraceKey, q.Pending8Key} {
		copy(b[o:], k[:])
		o += 32
	}
	binary.LittleEndian.PutUint64(b[o:], q.Order)
	o += 8
	binary.LittleEndian.PutUint32(b[o:], q.Pending8Count)
	o += 4
	binary.LittleEndian.PutUint32(b[o:], q.Width)
	o += 4
	binary.LittleEndian.PutUint32(b[o:], q.Height)
	o += 4
	q.StateKey = Key(sha256.Sum256(b[:o]))
}

func produceNativeTileQuery(r *scheduleRoot, id ChunkID, trace Key) {
	q := &r.tileQuery
	if q.Representation != NativeTileQueryKnownUniform00 {
		return
	}
	q.Order = r.order
	q.LastProducerOrder = r.order
	q.LastProducedCount++
	var b [76]byte
	copy(b[:32], q.ProducerTraceKey[:])
	copy(b[32:64], trace[:])
	binary.LittleEndian.PutUint32(b[64:], uint32(id))
	binary.LittleEndian.PutUint64(b[68:], r.order)
	q.ProducerTraceKey = Key(sha256.Sum256(b[:]))
	q.Pending8Key = q.ProducerTraceKey
	sealNativeTileQuery(q)
}

func consumeNativeTileQuery(r *scheduleRoot, id ChunkID) {
	q := &r.tileQuery
	if q.Representation != NativeTileQueryKnownUniform00 {
		return
	}
	q.Order = r.order
	q.LastConsumeOrder = r.order
	q.LastConsumedCount++
	var b [76]byte
	copy(b[:32], q.ConsumeTraceKey[:])
	copy(b[32:64], q.ProducerTraceKey[:])
	binary.LittleEndian.PutUint32(b[64:], uint32(id))
	binary.LittleEndian.PutUint64(b[68:], r.order)
	q.ConsumeTraceKey = Key(sha256.Sum256(b[:]))
	sealNativeTileQuery(q)
}
