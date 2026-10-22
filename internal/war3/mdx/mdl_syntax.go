package mdx

import "fmt"

// mdlEntry保留全部经典子块和键顺序；编码器逐字段验证，不静默丢未知视觉内容。
type mdlEntry struct {
	token    mdlToken
	static   bool
	head     []mdlToken
	children []*mdlEntry
	block    bool
	key      bool
	warnings []string
}
type mdlSyntax struct {
	scanner *mdlScanner
	entries int
}

var mdlWordValues = map[string]bool{"FilterMode": true, "GeosetId": true, "GeosetAnimId": true}

func parseMDLSyntax(data []byte) ([]*mdlEntry, error) {
	s, e := newMDLScanner(data)
	if e != nil {
		return nil, e
	}
	p := &mdlSyntax{scanner: s}
	return p.sequence(0, false)
}
func (p *mdlSyntax) sequence(depth int, braced bool) ([]*mdlEntry, error) {
	if depth > 64 {
		return nil, fmt.Errorf("mdl: 块嵌套超过64层预算")
	}
	var out []*mdlEntry
	for {
		t, e := p.scanner.peek()
		if e != nil {
			return nil, e
		}
		if t.kind == 0 {
			if braced {
				return nil, p.scanner.err(t, "块未闭合")
			}
			return out, nil
		}
		if t.kind == '}' {
			if !braced {
				return nil, p.scanner.err(t, "额外闭合括号")
			}
			p.scanner.next()
			return out, nil
		}
		if t.kind == ',' {
			p.scanner.next()
			continue
		}
		entry, e := p.entry(depth)
		if e != nil {
			return nil, e
		}
		out = append(out, entry)
		p.entries++
		if p.entries > mdlMaxTokens/2 {
			return nil, p.scanner.err(t, "语法项超过预算")
		}
	}
}
func (p *mdlSyntax) entry(depth int) (*mdlEntry, error) {
	first, e := p.scanner.next()
	if e != nil {
		return nil, e
	}
	r := &mdlEntry{token: first}
	if first.kind == 'w' && first.text == "static" {
		r.static = true
		first, e = p.scanner.next()
		if e != nil {
			return nil, e
		}
		r.token = first
		if first.kind != 'w' {
			return nil, p.scanner.err(first, "static后应为属性关键字")
		}
	}
	if first.kind == '{' {
		r.block = true
		r.token.kind = 0
		r.token.text = ""
		r.children, e = p.sequence(depth+1, true)
		return r, e
	}
	if first.kind != 'w' && first.kind != 'n' {
		return nil, p.scanner.err(first, "应为关键字、数值或向量")
	}
	if first.kind == 'n' {
		r.head = append(r.head, first)
	}
	for {
		next, e := p.scanner.peek()
		if e != nil {
			return nil, e
		}
		if next.kind == ':' {
			if first.kind != 'n' || len(r.head) != 1 || r.key {
				return nil, p.scanner.err(next, "关键帧冒号位置非法")
			}
			p.scanner.next()
			r.key = true
			continue
		}
		if next.kind == '{' {
			p.scanner.next()
			r.block = true
			r.children, e = p.sequence(depth+1, true)
			return r, e
		}
		if next.kind == 'n' || next.kind == 's' || next.kind == 'w' && len(r.head) == 0 && mdlWordValues[first.text] {
			p.scanner.next()
			r.head = append(r.head, next)
			continue
		}
		if next.kind == ',' {
			p.scanner.next()
			return r, nil
		}
		if next.kind == 'w' || next.kind == '}' || next.kind == 0 {
			return r, nil
		}
		return nil, p.scanner.err(next, "属性或块的分隔非法")
	}
}
