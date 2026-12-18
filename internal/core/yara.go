// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Subconjunto de YARA suficiente para a maioria das regras públicas baseadas em strings:
// strings de texto (nocase/wide/ascii/fullword), hex com ?? e [n-m], regex (RE2), e condições com
// and/or/not, $x, #x, @-less "at", "N of them", "any/all of ($a*)", filesize, uintN(), comparações e + - *.
// Regras que usam módulos (pe., math., hash.), for/xor/base64 etc. são contadas como "não suportadas" e ignoradas.

type ystr struct {
	id       string
	kind     byte // t, h, r
	text     []byte
	nocase   bool
	wide     bool
	ascii    bool
	fullword bool
	segs     []seg
	re       *regexp.Regexp
}

type YRule struct {
	Name     string
	Tags     []string
	Meta     map[string]string
	strs     []*ystr
	cond     func(*yctx) int64
	Severity Severity
	Source   string
}

type yctx struct {
	r     *YRule
	buf   []byte
	lower []byte
	size  int64
	pos   [][]int
	done  []bool
}

var errUnsupported = errors.New("recurso YARA não suportado")

// ---------------------------------------------------------------- avaliação

func (c *yctx) positions(i int) []int {
	if c.done[i] {
		return c.pos[i]
	}
	c.done[i] = true
	s := c.r.strs[i]
	const maxHits = 256
	var out []int
	switch s.kind {
	case 't':
		var pats [][]byte
		if s.ascii {
			pats = append(pats, s.text)
		}
		if s.wide {
			pats = append(pats, wideBytes(s.text))
		}
		hay := c.buf
		if s.nocase {
			if c.lower == nil {
				c.lower = asciiLower(c.buf)
			}
			hay = c.lower
		}
		for _, p := range pats {
			if s.nocase {
				p = asciiLower(p)
			}
			off := 0
			for len(out) < maxHits {
				j := bytes.Index(hay[off:], p)
				if j < 0 {
					break
				}
				at := off + j
				if !s.fullword || fullWordAt(c.buf, at, len(p), s.wide) {
					out = append(out, at)
				}
				off = at + 1
			}
		}
	case 'h':
		lit := s.segs[0].lit
		off := 0
		for len(out) < maxHits {
			j := bytes.Index(c.buf[off:], lit)
			if j < 0 {
				break
			}
			at := off + j
			if (&bodySig{segs: s.segs}).verify(c.buf, at) {
				out = append(out, at)
			}
			off = at + 1
		}
	case 'r':
		hay := c.buf
		if len(hay) > 8<<20 {
			hay = hay[:8<<20]
		}
		for _, m := range s.re.FindAllIndex(hay, maxHits) {
			out = append(out, m[0])
		}
	}
	c.pos[i] = out
	return out
}

// asciiLower converte só A-Z, preservando o tamanho (bytes.ToLower pode mudar o tamanho em UTF-8
// inválido e deslocar os offsets — causava "index out of range" em arquivos binários).
func asciiLower(b []byte) []byte {
	o := make([]byte, len(b))
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		o[i] = c
	}
	return o
}

func wideBytes(b []byte) []byte {
	out := make([]byte, 0, len(b)*2)
	for _, c := range b {
		out = append(out, c, 0)
	}
	return out
}

func fullWordAt(buf []byte, at, n int, wide bool) bool {
	isW := func(b byte) bool {
		return b == '_' || (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
	}
	if at < 0 || at > len(buf) {
		return false
	}
	if at > 0 && isW(buf[at-1]) {
		return false
	}
	if at+n < len(buf) && isW(buf[at+n]) {
		return false
	}
	return true
}

func (c *yctx) matched(i int) bool { return len(c.positions(i)) > 0 }

func (r *YRule) Match(buf []byte, size int64) bool {
	c := &yctx{r: r, buf: buf, size: size, pos: make([][]int, len(r.strs)), done: make([]bool, len(r.strs))}
	return r.cond(c) != 0
}

// ---------------------------------------------------------------- parser de arquivo

type yparser struct {
	s string
	p int
}

func (y *yparser) skip() {
	for y.p < len(y.s) {
		c := y.s[y.p]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			y.p++
		} else if strings.HasPrefix(y.s[y.p:], "//") {
			for y.p < len(y.s) && y.s[y.p] != '\n' {
				y.p++
			}
		} else if strings.HasPrefix(y.s[y.p:], "/*") {
			e := strings.Index(y.s[y.p+2:], "*/")
			if e < 0 {
				y.p = len(y.s)
			} else {
				y.p += e + 4
			}
		} else {
			return
		}
	}
}

func isIdent(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func (y *yparser) ident() string {
	y.skip()
	st := y.p
	for y.p < len(y.s) && isIdent(y.s[y.p]) {
		y.p++
	}
	return y.s[st:y.p]
}

func (y *yparser) peekIdent() string {
	p := y.p
	id := y.ident()
	y.p = p
	return id
}

func (y *yparser) expect(c byte) error {
	y.skip()
	if y.p >= len(y.s) || y.s[y.p] != c {
		return fmt.Errorf("esperado %q na posição %d", c, y.p)
	}
	y.p++
	return nil
}

func (y *yparser) quoted() ([]byte, error) {
	if y.p >= len(y.s) || y.s[y.p] != '"' {
		return nil, errors.New("string esperada")
	}
	y.p++
	var out []byte
	for y.p < len(y.s) {
		c := y.s[y.p]
		switch c {
		case '"':
			y.p++
			return out, nil
		case '\\':
			y.p++
			if y.p >= len(y.s) {
				return nil, errors.New("escape incompleto")
			}
			e := y.s[y.p]
			switch e {
			case 'n':
				out = append(out, '\n')
			case 't':
				out = append(out, '\t')
			case 'r':
				out = append(out, '\r')
			case '\\', '"':
				out = append(out, e)
			case 'x':
				if y.p+2 >= len(y.s) {
					return nil, errors.New("\\x incompleto")
				}
				v, err := strconv.ParseUint(y.s[y.p+1:y.p+3], 16, 8)
				if err != nil {
					return nil, err
				}
				out = append(out, byte(v))
				y.p += 2
			default:
				return nil, errUnsupported
			}
			y.p++
		case '\n':
			return nil, errors.New("string sem fechamento")
		default:
			out = append(out, c)
			y.p++
		}
	}
	return nil, errors.New("string sem fechamento")
}

// ParseYara devolve as regras suportadas e quantas foram ignoradas.
func ParseYara(src, origin string) (rules []*YRule, unsupported int) {
	y := &yparser{s: src}
	for {
		y.skip()
		if y.p >= len(y.s) {
			return
		}
		start := y.p
		kw := y.ident()
		switch kw {
		case "import", "include":
			y.skip()
			if _, err := y.quoted(); err != nil {
				return rules, unsupported + 1
			}
			continue
		case "private", "global":
			continue
		case "rule":
		default:
			_ = start
			return rules, unsupported + 1 // arquivo mal formado; para aqui
		}
		r, err := y.parseRule(origin)
		if err != nil {
			unsupported++
			if err == errAbort {
				return
			}
			continue
		}
		rules = append(rules, r)
	}
}

var errAbort = errors.New("abortado")

// parseRule lê uma regra a partir do nome. Sempre avança até o fim da regra, mesmo com erro.
func (y *yparser) parseRule(origin string) (*YRule, error) {
	name := y.ident()
	if name == "" {
		return nil, errAbort
	}
	r := &YRule{Name: name, Meta: map[string]string{}, Source: origin, Severity: SevMalware}
	y.skip()
	if y.p < len(y.s) && y.s[y.p] == ':' {
		y.p++
		for {
			t := y.peekIdent()
			if t == "" {
				break
			}
			y.ident()
			r.Tags = append(r.Tags, t)
		}
	}
	if err := y.expect('{'); err != nil {
		return nil, errAbort
	}
	var rerr error
	condText := ""
	for {
		y.skip()
		if y.p >= len(y.s) {
			return nil, errAbort
		}
		if y.s[y.p] == '}' {
			y.p++
			break
		}
		sec := y.ident()
		y.skip()
		if sec == "" || y.p >= len(y.s) || y.s[y.p] != ':' {
			return nil, errAbort
		}
		y.p++
		switch sec {
		case "meta":
			y.parseMeta(r)
		case "strings":
			if err := y.parseStrings(r); err != nil && rerr == nil {
				rerr = err
			}
		case "condition":
			st := y.p
			depth := 0
			for y.p < len(y.s) {
				c := y.s[y.p]
				if c == '"' {
					y.p++
					for y.p < len(y.s) && y.s[y.p] != '"' && y.s[y.p] != '\n' {
						if y.s[y.p] == '\\' {
							y.p++
						}
						y.p++
					}
				} else if strings.HasPrefix(y.s[y.p:], "//") {
					for y.p < len(y.s) && y.s[y.p] != '\n' {
						y.p++
					}
					continue
				} else if strings.HasPrefix(y.s[y.p:], "/*") {
					e := strings.Index(y.s[y.p+2:], "*/")
					if e < 0 {
						y.p = len(y.s)
					} else {
						y.p += e + 3
					}
				} else if c == '{' {
					depth++
				} else if c == '}' {
					if depth == 0 {
						break
					}
					depth--
				}
				y.p++
			}
			condText = y.s[st:y.p]
		default:
			return nil, errAbort
		}
	}
	if rerr != nil {
		return nil, rerr
	}
	if v := strings.ToLower(r.Meta["severity"]); v == "suspicious" || v == "suspeito" {
		r.Severity = SevSuspicious
	}
	cond, err := compileCond(condText, r)
	if err != nil {
		return nil, err
	}
	r.cond = cond
	return r, nil
}

func (y *yparser) parseMeta(r *YRule) {
	for {
		y.skip()
		save := y.p
		id := y.ident()
		if id == "" || id == "strings" || id == "condition" {
			y.p = save
			return
		}
		y.skip()
		if y.p >= len(y.s) || y.s[y.p] != '=' {
			y.p = save
			return
		}
		y.p++
		y.skip()
		if y.p < len(y.s) && y.s[y.p] == '"' {
			v, err := y.quoted()
			if err != nil {
				return
			}
			r.Meta[id] = string(v)
		} else {
			st := y.p
			for y.p < len(y.s) && !strings.ContainsRune(" \t\r\n", rune(y.s[y.p])) {
				y.p++
			}
			r.Meta[id] = y.s[st:y.p]
		}
	}
}

func (y *yparser) parseStrings(r *YRule) error {
	var first error
	for {
		y.skip()
		if y.p >= len(y.s) || y.s[y.p] != '$' {
			return first
		}
		y.p++
		id := "$" + y.ident()
		if err := y.expect('='); err != nil {
			return err
		}
		y.skip()
		s := &ystr{id: id, ascii: true}
		var err error
		switch {
		case y.p < len(y.s) && y.s[y.p] == '"':
			s.kind = 't'
			s.text, err = y.quoted()
		case y.p < len(y.s) && y.s[y.p] == '{':
			s.kind = 'h'
			e := strings.IndexByte(y.s[y.p:], '}')
			if e < 0 {
				return errAbort
			}
			body := y.s[y.p+1 : y.p+e]
			y.p += e + 1
			s.segs, err = parseYaraHex(body)
		case y.p < len(y.s) && y.s[y.p] == '/':
			s.kind = 'r'
			y.p++
			st := y.p
			for y.p < len(y.s) && y.s[y.p] != '\n' {
				if y.s[y.p] == '\\' {
					y.p += 2
					continue
				}
				if y.s[y.p] == '/' {
					break
				}
				y.p++
			}
			if y.p >= len(y.s) || y.s[y.p] != '/' {
				return errAbort
			}
			pat := y.s[st:y.p]
			y.p++
			flags := ""
			for y.p < len(y.s) && (y.s[y.p] == 'i' || y.s[y.p] == 's') {
				flags += string(y.s[y.p])
				y.p++
			}
			pre := "(?s)"
			if strings.Contains(flags, "i") {
				pre += "(?i)"
			}
			s.re, err = regexp.Compile(pre + pat)
			if err != nil {
				err = errUnsupported
			}
		default:
			return errAbort
		}
		if err != nil && first == nil {
			first = err
		}
		// modificadores
		for {
			y.skip()
			save := y.p
			m := y.ident()
			switch m {
			case "nocase":
				s.nocase = true
			case "wide":
				s.wide = true
				s.ascii = false
			case "ascii":
				s.ascii = true
			case "fullword":
				s.fullword = true
			case "private":
			case "xor", "base64", "base64wide":
				if first == nil {
					first = errUnsupported
				}
				y.skip()
				if y.p < len(y.s) && y.s[y.p] == '(' {
					for y.p < len(y.s) && y.s[y.p] != ')' {
						y.p++
					}
					y.p++
				}
			default:
				y.p = save
				goto doneMods
			}
		}
	doneMods:
		if s.kind == 't' && s.wide && !containsAscii(s) {
			s.ascii = false
		}
		r.strs = append(r.strs, s)
	}
}

func containsAscii(s *ystr) bool { return s.ascii }

// parseYaraHex converte o corpo de uma hex string YARA. Suporta ?? e [n-m]; alternativas e nibbles não.
func parseYaraHex(body string) ([]seg, error) {
	var b strings.Builder
	body = strings.ToLower(body)
	for i := 0; i < len(body); {
		c := body[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			i++
		case c == '[':
			e := strings.IndexByte(body[i:], ']')
			if e < 0 {
				return nil, errUnsupported
			}
			b.WriteString("{" + strings.ReplaceAll(body[i+1:i+e], " ", "") + "}")
			i += e + 1
		case c == '(' || c == '|' || c == ')' || c == '~':
			return nil, errUnsupported
		case c == '/' && i+1 < len(body) && (body[i+1] == '/' || body[i+1] == '*'):
			return nil, errUnsupported
		default:
			b.WriteByte(c)
			i++
		}
	}
	segs, ok := parseHexSig(b.String())
	if !ok {
		return nil, errUnsupported
	}
	return segs, nil
}

// ---------------------------------------------------------------- condição

type ctok struct {
	kind byte // i ident, n number, s string, o op, $ strref, # countref, @ offref
	s    string
	n    int64
}

func tokenizeCond(s string) ([]ctok, error) {
	var out []ctok
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			i++
		case strings.HasPrefix(s[i:], "//"):
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case strings.HasPrefix(s[i:], "/*"):
			e := strings.Index(s[i+2:], "*/")
			if e < 0 {
				return nil, errUnsupported
			}
			i += e + 4
		case c == '$' || c == '#' || c == '@' || c == '!':
			j := i + 1
			for j < len(s) && isIdent(s[j]) {
				j++
			}
			star := false
			if j < len(s) && s[j] == '*' && c == '$' {
				star = true
				j++
			}
			id := s[i:j]
			k := c
			if c == '!' {
				return nil, errUnsupported
			}
			if star {
				id = strings.TrimSuffix(id, "*") + "*"
			}
			out = append(out, ctok{kind: k, s: id})
			i = j
		case c >= '0' && c <= '9':
			j := i
			for j < len(s) && (isIdent(s[j])) {
				j++
			}
			lit := s[i:j]
			mult := int64(1)
			if strings.HasSuffix(lit, "KB") {
				mult, lit = 1024, strings.TrimSuffix(lit, "KB")
			} else if strings.HasSuffix(lit, "MB") {
				mult, lit = 1<<20, strings.TrimSuffix(lit, "MB")
			}
			v, err := strconv.ParseInt(lit, 0, 64)
			if err != nil {
				return nil, errUnsupported
			}
			out = append(out, ctok{kind: 'n', n: v * mult})
			i = j
		case isIdent(c):
			j := i
			for j < len(s) && (isIdent(s[j]) || s[j] == '.') {
				j++
			}
			out = append(out, ctok{kind: 'i', s: s[i:j]})
			i = j
		case c == '"':
			return nil, errUnsupported // strings em condição (contains/matches) não suportado
		default:
			ops := []string{"==", "!=", "<=", ">=", "<<", ">>", "(", ")", ",", "<", ">", "+", "-", "*", "\\", "%", "&", "|", "^", "~", "[", "]", ".."}
			found := ""
			for _, o := range ops {
				if strings.HasPrefix(s[i:], o) {
					found = o
					break
				}
			}
			if found == "" {
				return nil, errUnsupported
			}
			out = append(out, ctok{kind: 'o', s: found})
			i += len(found)
		}
	}
	return out, nil
}

type cparser struct {
	t []ctok
	p int
	r *YRule
}

func compileCond(text string, r *YRule) (cond func(*yctx) int64, err error) {
	defer func() {
		if x := recover(); x != nil {
			cond, err = nil, errUnsupported
		}
	}()
	toks, err := tokenizeCond(text)
	if err != nil || len(toks) == 0 {
		return nil, errUnsupported
	}
	p := &cparser{t: toks, r: r}
	f := p.or()
	if p.p != len(p.t) {
		return nil, errUnsupported
	}
	return f, nil
}

func (p *cparser) peek() *ctok {
	if p.p < len(p.t) {
		return &p.t[p.p]
	}
	return nil
}
func (p *cparser) isOp(o string) bool {
	t := p.peek()
	return t != nil && t.kind == 'o' && t.s == o
}
func (p *cparser) isKw(k string) bool {
	t := p.peek()
	return t != nil && t.kind == 'i' && t.s == k
}
func (p *cparser) fail() { panic(errUnsupported) }

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func (p *cparser) or() func(*yctx) int64 {
	l := p.and()
	for p.isKw("or") {
		p.p++
		r := p.and()
		a, b := l, r
		l = func(c *yctx) int64 { return b2i(a(c) != 0 || b(c) != 0) }
	}
	return l
}
func (p *cparser) and() func(*yctx) int64 {
	l := p.not()
	for p.isKw("and") {
		p.p++
		r := p.not()
		a, b := l, r
		l = func(c *yctx) int64 { return b2i(a(c) != 0 && b(c) != 0) }
	}
	return l
}
func (p *cparser) not() func(*yctx) int64 {
	if p.isKw("not") {
		p.p++
		f := p.not()
		return func(c *yctx) int64 { return b2i(f(c) == 0) }
	}
	return p.cmp()
}
func (p *cparser) cmp() func(*yctx) int64 {
	l := p.add()
	t := p.peek()
	if t != nil && t.kind == 'o' {
		switch t.s {
		case "==", "!=", "<", ">", "<=", ">=":
			p.p++
			r := p.add()
			a, b, op := l, r, t.s
			return func(c *yctx) int64 {
				x, y := a(c), b(c)
				switch op {
				case "==":
					return b2i(x == y)
				case "!=":
					return b2i(x != y)
				case "<":
					return b2i(x < y)
				case ">":
					return b2i(x > y)
				case "<=":
					return b2i(x <= y)
				}
				return b2i(x >= y)
			}
		}
	}
	return l
}
func (p *cparser) add() func(*yctx) int64 {
	l := p.mul()
	for p.isOp("+") || p.isOp("-") {
		op := p.peek().s
		p.p++
		r := p.mul()
		a, b := l, r
		if op == "+" {
			l = func(c *yctx) int64 { return a(c) + b(c) }
		} else {
			l = func(c *yctx) int64 { return a(c) - b(c) }
		}
	}
	return l
}
func (p *cparser) mul() func(*yctx) int64 {
	l := p.unary()
	for p.isOp("*") || p.isOp("\\") || p.isOp("%") {
		op := p.peek().s
		p.p++
		r := p.unary()
		a, b := l, r
		l = func(c *yctx) int64 {
			x, y := a(c), b(c)
			switch op {
			case "*":
				return x * y
			case "\\":
				if y == 0 {
					return 0
				}
				return x / y
			}
			if y == 0 {
				return 0
			}
			return x % y
		}
	}
	return l
}
func (p *cparser) unary() func(*yctx) int64 {
	if p.isOp("-") {
		p.p++
		f := p.unary()
		return func(c *yctx) int64 { return -f(c) }
	}
	return p.primary()
}

func (p *cparser) strIdx(id string) int {
	for i, s := range p.r.strs {
		if s.id == id {
			return i
		}
	}
	p.fail()
	return -1
}

func (p *cparser) strSet() []int {
	// them | ( $a, $b*, ... )
	if p.isKw("them") {
		p.p++
		all := make([]int, len(p.r.strs))
		for i := range all {
			all[i] = i
		}
		return all
	}
	if !p.isOp("(") {
		p.fail()
	}
	p.p++
	var idx []int
	for {
		t := p.peek()
		if t == nil || t.kind != '$' {
			p.fail()
		}
		p.p++
		if strings.HasSuffix(t.s, "*") {
			pre := strings.TrimSuffix(t.s, "*")
			for i, s := range p.r.strs {
				if strings.HasPrefix(s.id, pre) {
					idx = append(idx, i)
				}
			}
		} else {
			idx = append(idx, p.strIdx(t.s))
		}
		if p.isOp(",") {
			p.p++
			continue
		}
		break
	}
	if !p.isOp(")") {
		p.fail()
	}
	p.p++
	return idx
}

func (p *cparser) primary() func(*yctx) int64 {
	t := p.peek()
	if t == nil {
		p.fail()
	}
	switch t.kind {
	case 'n':
		p.p++
		// "N of ..."
		if p.isKw("of") {
			p.p++
			set := p.strSet()
			need := t.n
			return func(c *yctx) int64 {
				n := int64(0)
				for _, i := range set {
					if c.matched(i) {
						n++
						if n >= need {
							return 1
						}
					}
				}
				return b2i(n >= need)
			}
		}
		v := t.n
		return func(*yctx) int64 { return v }
	case '$':
		p.p++
		i := p.strIdx(t.s)
		if p.isKw("at") {
			p.p++
			off := p.add()
			return func(c *yctx) int64 {
				o := off(c)
				for _, q := range c.positions(i) {
					if int64(q) == o {
						return 1
					}
				}
				return 0
			}
		}
		if p.isKw("in") {
			p.p++
			if !p.isOp("(") {
				p.fail()
			}
			p.p++
			lo := p.add()
			if !p.isOp("..") {
				p.fail()
			}
			p.p++
			hi := p.add()
			if !p.isOp(")") {
				p.fail()
			}
			p.p++
			return func(c *yctx) int64 {
				l, h := lo(c), hi(c)
				for _, q := range c.positions(i) {
					if int64(q) >= l && int64(q) <= h {
						return 1
					}
				}
				return 0
			}
		}
		return func(c *yctx) int64 { return b2i(c.matched(i)) }
	case '#':
		p.p++
		i := p.strIdx("$" + t.s[1:])
		return func(c *yctx) int64 { return int64(len(c.positions(i))) }
	case 'o':
		if t.s == "(" {
			p.p++
			f := p.or()
			if !p.isOp(")") {
				p.fail()
			}
			p.p++
			return f
		}
	case 'i':
		switch t.s {
		case "true":
			p.p++
			return func(*yctx) int64 { return 1 }
		case "false":
			p.p++
			return func(*yctx) int64 { return 0 }
		case "filesize":
			p.p++
			return func(c *yctx) int64 { return c.size }
		case "any", "all", "none":
			p.p++
			if !p.isKw("of") {
				p.fail()
			}
			p.p++
			set := p.strSet()
			kind := t.s
			return func(c *yctx) int64 {
				n := 0
				for _, i := range set {
					if c.matched(i) {
						n++
					}
				}
				switch kind {
				case "any":
					return b2i(n > 0)
				case "all":
					return b2i(n == len(set) && len(set) > 0)
				}
				return b2i(n == 0)
			}
		case "uint8", "uint16", "uint32", "uint16be", "uint32be", "int8", "int16", "int32":
			p.p++
			if !p.isOp("(") {
				p.fail()
			}
			p.p++
			off := p.add()
			if !p.isOp(")") {
				p.fail()
			}
			p.p++
			name := t.s
			return func(c *yctx) int64 {
				o := off(c)
				size := map[string]int{"uint8": 1, "int8": 1, "uint16": 2, "uint16be": 2, "int16": 2, "uint32": 4, "uint32be": 4, "int32": 4}[name]
				if o < 0 || o+int64(size) > int64(len(c.buf)) {
					return -1 << 40 // indefinido: comparações falham
				}
				b := c.buf[o : o+int64(size)]
				var v uint64
				if strings.HasSuffix(name, "be") {
					for _, x := range b {
						v = v<<8 | uint64(x)
					}
				} else {
					for i := size - 1; i >= 0; i-- {
						v = v<<8 | uint64(b[i])
					}
				}
				switch name {
				case "int8":
					return int64(int8(v))
				case "int16":
					return int64(int16(v))
				case "int32":
					return int64(int32(v))
				}
				return int64(v)
			}
		}
	}
	p.fail()
	return nil
}

var _ = utf16.Encode

// ---------------------------------------------------------------- carga no DB

//go:embed rules/builtin.yar
var builtinYar string

func (d *DB) loadBuiltinYara() error {
	d.addYara(builtinYar, "builtin")
	if len(d.yara) == 0 {
		return errors.New("regras embutidas não carregaram")
	}
	return nil
}

func (d *DB) loadYaraFile(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(b) > 16<<20 {
		return errors.New("arquivo YARA grande demais")
	}
	d.addYara(string(b), pathBase(path))
	return nil
}

func pathBase(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

func (d *DB) addYara(src, origin string) {
	rules, un := ParseYara(src, origin)
	d.yara = append(d.yara, rules...)
	d.Stats.YaraUnsupported += un
}
