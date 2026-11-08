package mdx

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// MDL词法保留位置、注释与字符串原文，给全部经典块共用；不是正则提取几何。
type mdlToken struct {
	kind         byte
	text         string
	line, column int
	stringOffset int
}
type mdlScanner struct {
	data              []byte
	pos, line, column int
	peeked            *mdlToken
	tokens            int
}

const mdlMaxSourceBytes = 64 << 20
const mdlMaxTokens = 8 << 20

func newMDLScanner(data []byte) (*mdlScanner, error) {
	if len(data) > mdlMaxSourceBytes {
		return nil, fmt.Errorf("mdl: 文本超过64 MiB输入预算")
	}
	s := &mdlScanner{data: data, line: 1, column: 1}
	if len(data) >= 3 && string(data[:3]) == "\xef\xbb\xbf" {
		s.pos = 3
	}
	return s, nil
}
func (s *mdlScanner) err(t mdlToken, message string) error {
	return fmt.Errorf("mdl: 第%d行第%d列：%s（%q）", t.line, t.column, message, t.text)
}
func (s *mdlScanner) advance() byte {
	b := s.data[s.pos]
	s.pos++
	if b == '\n' {
		s.line++
		s.column = 1
	} else {
		s.column++
	}
	return b
}
func (s *mdlScanner) skip() error {
	for s.pos < len(s.data) {
		b := s.data[s.pos]
		if b == ' ' || b == '\t' || b == '\r' || b == '\n' {
			s.advance()
			continue
		}
		if b == '/' && s.pos+1 < len(s.data) && s.data[s.pos+1] == '/' {
			for s.pos < len(s.data) && s.advance() != '\n' {
			}
			continue
		}
		if b == '/' && s.pos+1 < len(s.data) && s.data[s.pos+1] == '*' {
			begin := mdlToken{line: s.line, column: s.column, text: "/*"}
			s.advance()
			s.advance()
			closed := false
			for s.pos < len(s.data) {
				if s.data[s.pos] == '*' && s.pos+1 < len(s.data) && s.data[s.pos+1] == '/' {
					s.advance()
					s.advance()
					closed = true
					break
				}
				s.advance()
			}
			if !closed {
				return s.err(begin, "块注释未闭合")
			}
			continue
		}
		break
	}
	return nil
}
func (s *mdlScanner) next() (mdlToken, error) {
	if s.peeked != nil {
		t := *s.peeked
		s.peeked = nil
		return t, nil
	}
	if err := s.skip(); err != nil {
		return mdlToken{}, err
	}
	t := mdlToken{line: s.line, column: s.column}
	if s.pos == len(s.data) {
		return t, nil
	}
	s.tokens++
	if s.tokens > mdlMaxTokens {
		return t, s.err(t, "词法token超过输入预算")
	}
	b := s.data[s.pos]
	if strings.ContainsRune("{},:", rune(b)) {
		t.kind = b
		t.text = string(s.advance())
		return t, nil
	}
	if b == '"' {
		t.kind = 's'
		s.advance()
		start := s.pos
		t.stringOffset = start
		for s.pos < len(s.data) && s.data[s.pos] != '"' {
			if s.data[s.pos] == 0 {
				return t, s.err(t, "字符串含NUL")
			}
			s.advance()
		}
		if s.pos == len(s.data) {
			return t, s.err(t, "字符串未闭合")
		}
		t.text = string(s.data[start:s.pos])
		s.advance()
		return t, nil
	}
	if b == '+' || b == '-' || b == '.' || b >= '0' && b <= '9' {
		t.kind = 'n'
		start := s.pos
		for s.pos < len(s.data) {
			c := s.data[s.pos]
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' || c == 'x' || c == 'X' || c == '.' || c == '+' || c == '-') {
				break
			}
			s.advance()
		}
		t.text = string(s.data[start:s.pos])
		if _, err := t.numeric(); err != nil {
			return t, s.err(t, "数值字面量非法")
		}
		return t, nil
	}
	if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_' {
		t.kind = 'w'
		start := s.pos
		for s.pos < len(s.data) {
			c := s.data[s.pos]
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
				break
			}
			s.advance()
		}
		t.text = string(s.data[start:s.pos])
		return t, nil
	}
	_, size := utf8.DecodeRune(s.data[s.pos:])
	if size == 0 {
		size = 1
	}
	t.text = string(s.data[s.pos : s.pos+size])
	return t, s.err(t, "不支持的词法字符")
}
func (s *mdlScanner) peek() (mdlToken, error) {
	if s.peeked != nil {
		return *s.peeked, nil
	}
	t, e := s.next()
	if e == nil {
		s.peeked = &t
	}
	return t, e
}
func (t mdlToken) numeric() (float64, error) {
	sign, body := float64(1), t.text
	if len(body) > 0 && (body[0] == '-' || body[0] == '+') {
		if body[0] == '-' {
			sign = -1
		}
		body = body[1:]
	}
	if len(body) > 2 && (strings.HasPrefix(body, "0x") || strings.HasPrefix(body, "0X")) {
		v, e := strconv.ParseUint(body[2:], 16, 64)
		return sign * float64(v), e
	}
	// 原DFA单列八进制；小数/指数仍交十进制浮点，含8/9的整串按十进制规则消费。
	if len(body) > 1 && body[0] == '0' && strings.Trim(body, "01234567") == "" {
		v, e := strconv.ParseUint(body, 8, 64)
		return sign * float64(v), e
	}
	return strconv.ParseFloat(t.text, 64)
}
