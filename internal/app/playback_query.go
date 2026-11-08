package app

import (
	"errors"
	"sort"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func playbackPageBounds(offset, limit, total int) (int, int, error) {
	if offset < 0 || limit < 1 || limit > 128 || offset > total {
		return 0, 0, errors.New("播放分页要求offset有效、limit为1..128")
	}
	return offset, min(total, offset+limit), nil
}

func (c *Controller) ReadPlayback(docID string, expectedRevision, expectedSimulationRevision uint64, offset, limit int) (PlaybackPage, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed {
		return PlaybackPage{}, editdoc.ErrClosed
	}
	clock := c.playback
	if c.doc == nil || clock == nil {
		return PlaybackPage{}, errors.New("没有已安装模型时钟")
	}
	state := c.doc.State()
	if docID == "" || docID != clock.docID || state.DocID != docID || state.Revision != expectedRevision || c.mirrorRevision != expectedRevision || clock.revision != expectedSimulationRevision {
		return PlaybackPage{}, editdoc.ErrRevisionConflict
	}
	ids := make([]render.ObjectID, 0, len(clock.objects))
	for id := range clock.objects {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool {
		if ids[a].Slot != ids[b].Slot {
			return ids[a].Slot < ids[b].Slot
		}
		return ids[a].Generation < ids[b].Generation
	})
	lo, hi, err := playbackPageBounds(offset, limit, len(ids))
	if err != nil {
		return PlaybackPage{}, err
	}
	page := PlaybackPage{State: clock.snapshot(c.renderBlocked || clock.readyRevision != clock.revision || clock.dirty), Revision: state.Revision, Offset: offset, Total: len(ids)}
	for _, id := range ids[lo:hi] {
		a := clock.objects[id]
		d := clock.assets[a.asset]
		t, err := resolveAnchor(a, d, clock.timelineMS(), clock.globalMS())
		if published, ok := clock.ribbonPublished[id]; ok {
			t.Sequence, t.FrameMS = published.Sequence, published.FrameMS
		}
		if err != nil {
			return PlaybackPage{}, err
		}
		s, err := sequenceByID(d, t.Sequence)
		if err != nil {
			return PlaybackPage{}, err
		}
		page.Objects = append(page.Objects, PlaybackObject{Handle: editdoc.Handle{Slot: id.Slot, Generation: id.Generation}, Asset: a.asset.key, SourceKey: a.asset.source, Sequence: t.Sequence, FrameMS: t.FrameMS, NonLooping: s.Flags&1 != 0 && !a.previewLoop, UnitItem: unitItemPlayback(c.prepared, id)})
		value, ok, err := clock.scalarPublished.lookup(id)
		if err != nil {
			return PlaybackPage{}, err
		}
		if ok {
			page.Objects[len(page.Objects)-1].Scalar = &value
		}
	}
	return page, nil
}

func (c *Controller) ReadModelSequences(docID string, asset render.AssetKey, source render.LogicalSourceKey, offset, limit int) (ModelSequencePage, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed {
		return ModelSequencePage{}, editdoc.ErrClosed
	}
	if c.playback == nil || docID == "" || c.playback.docID != docID {
		return ModelSequencePage{}, editdoc.ErrRevisionConflict
	}
	d, ok := c.playback.assets[playbackAsset{asset, source}]
	if !ok {
		return ModelSequencePage{}, errors.New("序列查询的冷资源身份不存在")
	}
	lo, hi, err := playbackPageBounds(offset, limit, len(d.sequences))
	if err != nil {
		return ModelSequencePage{}, err
	}
	p := ModelSequencePage{DocID: docID, Asset: asset, SourceKey: source, DefaultSequence: d.defaultSequence, Offset: offset, Total: len(d.sequences)}
	p.Sequences = append(p.Sequences, d.sequences[lo:hi]...)
	return p, nil
}

// GUI只读当前选择及其冷动作表，不枚举/复制整图对象播放目录。
func (c *Controller) SelectedPlayback() (PlaybackObject, []mdx.ClassicSequenceInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed {
		return PlaybackObject{}, nil, editdoc.ErrClosed
	}
	if c.selectedObject == nil || c.playback == nil {
		return PlaybackObject{}, nil, errors.New("请先选择一个已显示的主网格对象")
	}
	clock := c.playback
	if c.doc == nil || c.doc.State().Revision != c.mirrorRevision {
		return PlaybackObject{}, nil, editdoc.ErrBusy
	}
	id := render.ObjectID{Slot: c.selectedObject.Slot, Generation: c.selectedObject.Generation}
	a, ok := clock.objects[id]
	if !ok {
		return PlaybackObject{}, nil, errors.New("所选对象没有本批可播放主网格")
	}
	d := clock.assets[a.asset]
	t, err := resolveAnchor(a, d, clock.timelineMS(), clock.globalMS())
	if published, ok := clock.ribbonPublished[id]; ok {
		t.Sequence, t.FrameMS = published.Sequence, published.FrameMS
	}
	if err != nil {
		return PlaybackObject{}, nil, err
	}
	s, err := sequenceByID(d, t.Sequence)
	if err != nil {
		return PlaybackObject{}, nil, err
	}
	value := PlaybackObject{Handle: *c.selectedObject, Asset: a.asset.key, SourceKey: a.asset.source, Sequence: t.Sequence, FrameMS: t.FrameMS, NonLooping: s.Flags&1 != 0 && !a.previewLoop}
	observed, ok, err := clock.scalarPublished.lookup(id)
	if err != nil {
		return PlaybackObject{}, nil, err
	}
	if ok {
		value.Scalar = &observed
	}
	return value, append([]mdx.ClassicSequenceInfo(nil), d.sequences...), nil
}
