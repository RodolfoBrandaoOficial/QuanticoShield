// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type hashEntry struct {
	name uint32
	size int64 // -1 = qualquer
}

// bodySig é uma assinatura de corpo (ndb do ClamAV) de segmentos literais com lacunas.
type bodySig struct {
	name   uint32
	offset int // -1 = qualquer; 0 = início do arquivo
	segs   []seg
}

type seg struct {
	gapMin, gapMax int // lacuna antes do literal (gapMax -1 = ilimitada)
	lit            []byte
}

type Stats struct {
	HashSigs        int       `json:"hash_sigs"`
	BodySigs        int       `json:"body_sigs"`
	YaraRules       int       `json:"yara_rules"`
	YaraUnsupported int       `json:"yara_unsupported"`
	ClamUnsupported int       `json:"clam_unsupported"`
	Allowlisted     int       `json:"allowlisted_hashes"`
	BadIPs          int       `json:"bad_ips"`
	Files           []string  `json:"files"`
	Loaded          time.Time `json:"loaded"`
}

type DB struct {
	names  []string
	nameIx map[string]uint32

	md5    map[[16]byte]hashEntry
	sha1   map[[20]byte]hashEntry
	sha256 map[[32]byte]hashEntry
	allow  map[[32]byte]struct{} // sha256 de arquivos aprovados (.fp/.sfp e allowlist)
	allowM map[[16]byte]struct{}

	pat    map[uint32][]*bodySig
	first2 [8192]byte

	yara []*YRule

	ips   map[string]string
	cidrs []cidrEntry

	Stats Stats
}

type cidrEntry struct {
	n    *net.IPNet
	list string
}

func newDB() *DB {
	return &DB{
		nameIx: map[string]uint32{},
		md5:    map[[16]byte]hashEntry{}, sha1: map[[20]byte]hashEntry{}, sha256: map[[32]byte]hashEntry{},
		allow: map[[32]byte]struct{}{}, allowM: map[[16]byte]struct{}{},
		pat: map[uint32][]*bodySig{}, ips: map[string]string{},
	}
}

func (d *DB) intern(s string) uint32 {
	if i, ok := d.nameIx[s]; ok {
		return i
	}
	i := uint32(len(d.names))
	d.names = append(d.names, s)
	d.nameIx[s] = i
	return i
}

func (d *DB) Name(i uint32) string { return d.names[i] }

// ---------------------------------------------------------------- carga

// LoadDB lê as regras embutidas e tudo que houver em <home>/sigs.
func LoadDB() (*DB, error) {
	d := newDB()
	if err := d.loadBuiltinYara(); err != nil {
		return nil, err
	}
	root := Dir("sigs")
	var files []string
	_ = filepath.WalkDir(root, func(p string, de os.DirEntry, err error) error {
		if err == nil && !de.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	for _, f := range files {
		l := strings.ToLower(f)
		var err error
		switch {
		case strings.HasSuffix(l, ".cvd") || strings.HasSuffix(l, ".cld"):
			err = d.loadCVD(f)
		case strings.HasSuffix(l, ".hdb") || strings.HasSuffix(l, ".hsb") || strings.HasSuffix(l, ".hdu") || strings.HasSuffix(l, ".hsu"):
			err = d.loadFileAs(f, filepath.Ext(l))
		case strings.HasSuffix(l, ".ndb") || strings.HasSuffix(l, ".ndu"):
			err = d.loadFileAs(f, ".ndb")
		case strings.HasSuffix(l, ".fp") || strings.HasSuffix(l, ".sfp"):
			err = d.loadFileAs(f, ".fp")
		case strings.HasSuffix(l, ".yar") || strings.HasSuffix(l, ".yara"):
			err = d.loadYaraFile(f)
		case strings.HasSuffix(l, ".hashes") || strings.HasSuffix(l, ".sha256") || strings.HasSuffix(l, ".md5"):
			err = d.loadHashList(f)
		case strings.HasSuffix(l, ".ips"):
			err = d.loadIPList(f)
		default:
			continue
		}
		if err != nil {
			d.Stats.Files = append(d.Stats.Files, filepath.Base(f)+" (ERRO: "+clean(err.Error(), 120)+")")
			continue
		}
		d.Stats.Files = append(d.Stats.Files, filepath.Base(f))
	}
	d.Stats.HashSigs = len(d.md5) + len(d.sha1) + len(d.sha256)
	d.Stats.Allowlisted = len(d.allow) + len(d.allowM)
	d.Stats.YaraRules = len(d.yara)
	d.Stats.BadIPs = len(d.ips) + len(d.cidrs)
	d.Stats.Loaded = time.Now()
	return d, nil
}

func clean(s string, n int) string {
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s) && len(b) < n; i++ {
		if s[i] >= 0x20 && s[i] < 0x7f {
			b = append(b, s[i])
		} else {
			b = append(b, '?')
		}
	}
	return string(b)
}

func (d *DB) loadFileAs(path, kind string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	d.parseClamLines(f, kind, filepath.Base(path))
	return nil
}

// loadCVD lê um .cvd/.cld do ClamAV: cabeçalho de 512 bytes + tar.gz.
// Verifica o MD5 do cabeçalho. (A assinatura digital DSA do ClamAV NÃO é verificada.)
func (d *DB) loadCVD(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	hdr := make([]byte, 512)
	if _, err := io.ReadFull(f, hdr); err != nil {
		return err
	}
	if !bytes.HasPrefix(hdr, []byte("ClamAV-VDB:")) {
		return fmt.Errorf("cabeçalho CVD inválido")
	}
	parts := strings.Split(strings.TrimRight(string(hdr), " \x00\n"), ":")
	if len(parts) >= 6 && strings.HasSuffix(strings.ToLower(path), ".cvd") {
		h := md5.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		if hex.EncodeToString(h.Sum(nil)) != strings.ToLower(parts[5]) {
			return fmt.Errorf("MD5 do CVD não confere (arquivo corrompido/adulterado)")
		}
		if _, err := f.Seek(512, io.SeekStart); err != nil {
			return err
		}
	}
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		n := strings.ToLower(h.Name)
		ext := filepath.Ext(n)
		switch ext {
		case ".hdb", ".hsb", ".hdu", ".hsu", ".ndb", ".ndu", ".fp", ".sfp":
			kind := ext
			if ext == ".ndu" {
				kind = ".ndb"
			}
			if ext == ".sfp" {
				kind = ".fp"
			}
			d.parseClamLines(io.LimitReader(tr, 1<<30), kind, filepath.Base(path))
		case ".ldb", ".ldu", ".cdb", ".mdb", ".msb", ".imp", ".crb", ".cbc", ".idb", ".wdb", ".ftm", ".pdb", ".gdb", ".yar", ".yara":
			if ext == ".yar" || ext == ".yara" {
				b, _ := io.ReadAll(io.LimitReader(tr, 16<<20))
				d.addYara(string(b), n)
				continue
			}
			c := countLines(io.LimitReader(tr, 1<<30))
			d.Stats.ClamUnsupported += c
		}
	}
	return nil
}

func countLines(r io.Reader) int {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	n := 0
	for sc.Scan() {
		n++
	}
	return n
}

func (d *DB) parseClamLines(r io.Reader, kind, listName string) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		f := strings.Split(line, ":")
		switch kind {
		case ".hdb", ".hsb", ".hdu", ".hsu":
			if len(f) < 3 {
				continue
			}
			size := int64(-1)
			if f[1] != "*" {
				s, err := strconv.ParseInt(f[1], 10, 64)
				if err != nil {
					continue
				}
				size = s
			}
			d.addHash(f[0], hashEntry{d.intern(f[2]), size})
		case ".fp":
			if len(f) < 2 {
				continue
			}
			h, err := hex.DecodeString(f[0])
			if err != nil {
				continue
			}
			switch len(h) {
			case 32:
				var k [32]byte
				copy(k[:], h)
				d.allow[k] = struct{}{}
			case 16:
				var k [16]byte
				copy(k[:], h)
				d.allowM[k] = struct{}{}
			}
		case ".ndb":
			if len(f) < 4 {
				continue
			}
			d.addBodySig(f[0], f[1], f[2], f[3])
		}
	}
}

func (d *DB) addHash(hx string, e hashEntry) {
	h, err := hex.DecodeString(strings.ToLower(hx))
	if err != nil {
		return
	}
	switch len(h) {
	case 16:
		var k [16]byte
		copy(k[:], h)
		d.md5[k] = e
	case 20:
		var k [20]byte
		copy(k[:], h)
		d.sha1[k] = e
	case 32:
		var k [32]byte
		copy(k[:], h)
		d.sha256[k] = e
	}
}

// parseHexSig converte "aabb??cc*dd{2-4}ee" em segmentos. Suporta ??, *, {n}, {n-m}, {-m}, {n-}.
// Alternativas "(a|b)", nibbles "a?" e "!" não são suportados (retorna ok=false).
func parseHexSig(s string) ([]seg, bool) {
	var segs []seg
	var cur []byte
	gmin, gmax := 0, 0
	flush := func() {
		if len(cur) > 0 {
			segs = append(segs, seg{gapMin: gmin, gapMax: gmax, lit: cur})
			cur = nil
			gmin, gmax = 0, 0
		}
	}
	grow := func(mn, mx int) {
		gmin += mn
		if gmax < 0 || mx < 0 {
			gmax = -1
		} else {
			gmax += mx
		}
	}
	s = strings.ToLower(strings.TrimSpace(s))
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '?':
			if i+1 < len(s) && s[i+1] == '?' {
				flush()
				grow(1, 1)
				i += 2
			} else {
				return nil, false
			}
		case c == '*':
			flush()
			grow(0, -1)
			i++
		case c == '{':
			j := strings.IndexByte(s[i:], '}')
			if j < 0 {
				return nil, false
			}
			body := s[i+1 : i+j]
			flush()
			if k := strings.IndexByte(body, '-'); k >= 0 {
				a, b := body[:k], body[k+1:]
				mn, mx := 0, -1
				var err error
				if a != "" {
					if mn, err = strconv.Atoi(a); err != nil {
						return nil, false
					}
				}
				if b != "" {
					if mx, err = strconv.Atoi(b); err != nil {
						return nil, false
					}
				}
				grow(mn, mx)
			} else {
				n, err := strconv.Atoi(body)
				if err != nil {
					return nil, false
				}
				grow(n, n)
			}
			i += j + 1
		case isHex(c):
			if i+1 >= len(s) || !isHex(s[i+1]) {
				return nil, false
			}
			v, _ := strconv.ParseUint(s[i:i+2], 16, 8)
			cur = append(cur, byte(v))
			i += 2
		default:
			return nil, false
		}
	}
	flush()
	if len(segs) == 0 || segs[0].gapMin != 0 || segs[0].gapMax != 0 {
		return nil, false
	}
	return segs, true
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')
}

func (d *DB) addBodySig(name, target, off, hexs string) {
	segs, ok := parseHexSig(hexs)
	if !ok || len(segs[0].lit) < 4 {
		d.Stats.ClamUnsupported++
		return
	}
	offset := -1
	switch {
	case off == "*":
	case off == "0":
		offset = 0
	default:
		d.Stats.ClamUnsupported++
		return
	}
	// alvos: 0 genérico, 1 PE, 2 OLE2, 3 HTML, 4 e-mail, 5 imagem, 6 ELF, 7 texto ASCII, 9 Mach-O.
	// Para segurança contra falso positivo exigimos alvo 0/1/6/7/9 e confirmamos o tipo no scan.
	if target != "0" && target != "1" && target != "6" && target != "7" && target != "9" {
		d.Stats.ClamUnsupported++
		return
	}
	bs := &bodySig{name: d.intern(name + "|t" + target), offset: offset, segs: segs}
	k := uint32(segs[0].lit[0])<<24 | uint32(segs[0].lit[1])<<16 | uint32(segs[0].lit[2])<<8 | uint32(segs[0].lit[3])
	d.pat[k] = append(d.pat[k], bs)
	f2 := int(segs[0].lit[0])<<8 | int(segs[0].lit[1])
	d.first2[f2>>3] |= 1 << (uint(f2) & 7)
	d.Stats.BodySigs++
}

// loadHashList lê listas simples (um hash por linha; aceita CSV com aspas e comentários).
func (d *DB) loadHashList(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	list := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	id := d.intern("Malware.List." + clean(list, 40))
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 4<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		tok := strings.Trim(strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' })[0], `"`)
		if n := len(tok); n == 32 || n == 40 || n == 64 {
			d.addHash(tok, hashEntry{id, -1})
		}
	}
	return nil
}

func (d *DB) loadIPList(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	list := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if i := strings.IndexAny(line, "#;"); i >= 0 {
			line = line[:i]
		}
		fs := strings.Fields(line)
		if len(fs) == 0 {
			continue
		}
		tok := fs[0]
		if strings.Contains(tok, "/") {
			if _, n, err := net.ParseCIDR(tok); err == nil {
				d.cidrs = append(d.cidrs, cidrEntry{n, list})
			}
		} else if ip := net.ParseIP(tok); ip != nil {
			d.ips[ip.String()] = list
		}
	}
	return nil
}

// BadIP informa se o IP consta em alguma lista de reputação.
func (d *DB) BadIP(ip net.IP) (string, bool) {
	if d == nil || ip == nil {
		return "", false
	}
	if l, ok := d.ips[ip.String()]; ok {
		return l, true
	}
	for _, c := range d.cidrs {
		if c.n.Contains(ip) {
			return c.list, true
		}
	}
	return "", false
}

// matchBody procura assinaturas de corpo em buf. typeOK(t) filtra pelo tipo do alvo.
func (d *DB) matchBody(buf []byte, typeOK func(t string) bool, max int) []string {
	if len(d.pat) == 0 || len(buf) < 4 {
		return nil
	}
	var hits []string
	for i := 0; i+4 <= len(buf); i++ {
		f2 := int(buf[i])<<8 | int(buf[i+1])
		if d.first2[f2>>3]&(1<<(uint(f2)&7)) == 0 {
			continue
		}
		k := uint32(buf[i])<<24 | uint32(buf[i+1])<<16 | uint32(buf[i+2])<<8 | uint32(buf[i+3])
		for _, s := range d.pat[k] {
			if s.offset == 0 && i != 0 {
				continue
			}
			nm := d.names[s.name]
			t := strings.TrimPrefix(nm[strings.LastIndexByte(nm, '|')+1:], "t")
			if !typeOK(t) || !s.verify(buf, i) {
				continue
			}
			hits = append(hits, nm[:strings.LastIndexByte(nm, '|')])
			if len(hits) >= max {
				return hits
			}
		}
	}
	return hits
}

func (s *bodySig) verify(buf []byte, pos int) bool {
	if !bytes.HasPrefix(buf[pos:], s.segs[0].lit) {
		return false
	}
	p := pos + len(s.segs[0].lit)
	for _, sg := range s.segs[1:] {
		start := p + sg.gapMin
		if start > len(buf) {
			return false
		}
		end := len(buf)
		if sg.gapMax >= 0 {
			if e := p + sg.gapMax + len(sg.lit); e < end {
				end = e
			}
		}
		if start >= end {
			return false
		}
		idx := bytes.Index(buf[start:end], sg.lit)
		if idx < 0 {
			return false
		}
		p = start + idx + len(sg.lit)
	}
	return true
}

func parseIP(s string) net.IP { return net.ParseIP(s) }
