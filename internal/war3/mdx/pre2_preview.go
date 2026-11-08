package mdx

// DeferModelUpdate将模型发射器记为本轮已处理，下一次全局推进消费该标记。
func (s *PRE2System) DeferModelUpdate(key PRE2ModelKey) error {
	if s == nil {
		return p2err("系统未构造")
	}
	m := s.getModel(key)
	if m == nil || m.retired {
		return p2err("发布模型不在实际目录")
	}
	// 驻留只按真实pose更新，延期无需为CPU全局步写标记。
	if m.resident {
		return nil
	}
	for _, id := range m.emitters {
		e := s.writableEmitter(id)
		if e == nil {
			return p2err("模型物理slot已释放")
		}
		e.flags |= 0x40
	}
	return nil
}
