// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"bytes"
	"debug/elf"
	"debug/pe"
	"math"
	"path/filepath"
	"regexp"
	"strings"
)

type heur struct {
	name   string
	sev    Severity
	detail string
}

var (
	reYuca   = regexp.MustCompile(`^(yuca_[a-z0-9]+\.php|cfg[0-9a-f]{6,}\.php)$`)
	reBadTop = regexp.MustCompile(`(?i)^(moddofuns|filefuns)\.php$`)
	reWebDir = regexp.MustCompile(`(?i)(^|[/\\])(uploads?|media|backups?|temp|images|public[/\\]storage)([/\\])`)
	reRandPl = regexp.MustCompile(`(?i)^[a-z0-9]{2,4}_[0-9a-f]{12,14}\.(zip|wav|mp[234]|flv|m4v|wma|3gp|jpx|tif|swf|png|gif|ico|jp2|jpeg)$`)
	phpExt   = regexp.MustCompile(`(?i)\.(php[0-9]?|phtml|pht|phar|phps)$`)
)

func shannon(b []byte) float64 {
	if len(b) == 0 {
		return 0
	}
	var c [256]int
	for _, x := range b {
		c[x]++
	}
	var h float64
	n := float64(len(b))
	for _, v := range c {
		if v > 0 {
			p := float64(v) / n
			h -= p * math.Log2(p)
		}
	}
	return h
}

func heuristics(path string, buf []byte, kind string, size int64) []heur {
	var out []heur
	base := strings.ToLower(filepath.Base(path))
	slash := filepath.ToSlash(path)
	if reYuca.MatchString(base) || reBadTop.MatchString(base) {
		out = append(out, heur{"Heur.Webshell.KnownName", SevMalware, "nome de arquivo típico de webshell"})
	}
	if reRandPl.MatchString(base) && kind != "zip" && kind != "gzip" && (kind == "text" || bytes.Contains(buf[:min(len(buf), 4096)], []byte("<?php"))) {
		out = append(out, heur{"Heur.Dropper.DisguisedPayload", SevMalware, "payload com extensão de mídia/zip"})
	}
	if phpExt.MatchString(base) && reWebDir.MatchString(slash+"/") && kind == "text" && bytes.Contains(buf[:min(len(buf), 4096)], []byte("<?")) {
		out = append(out, heur{"Heur.PHP.InDataDir", SevSuspicious, "PHP dentro de pasta de dados (uploads/media/cache)"})
	}
	if !phpExt.MatchString(base) && kind != "zip" && kind != "gzip" {
		head := buf[:min(len(buf), 64)]
		ext := strings.ToLower(filepath.Ext(base))
		if bytes.Contains(head, []byte("<?php")) && ext != "" && !isTextExt(ext) {
			if binaryExt[ext] {
				out = append(out, heur{"Heur.PHP.HiddenInMedia", SevMalware, "código PHP escondido em arquivo de mídia/zip (" + ext + ")"})
			} else if !inVendor(slash) {
				out = append(out, heur{"Heur.PHP.UnusualExt", SevSuspicious, "PHP em arquivo " + ext + " (backup/cópia? tire da pasta web)"})
			}
		}
	}
	if (strings.HasPrefix(slash, "/tmp/") || strings.HasPrefix(slash, "/dev/shm/") || strings.HasPrefix(slash, "/var/tmp/")) && kind == "elf" {
		out = append(out, heur{"Heur.ELF.InTempDir", SevSuspicious, "executável ELF em pasta temporária"})
	}
	switch kind {
	case "pe":
		out = append(out, peHeur(buf)...)
	case "elf":
		out = append(out, elfHeur(buf)...)
	}
	return out
}

func inVendor(slash string) bool {
	return strings.Contains(slash, "/vendor/") || strings.Contains(slash, "/node_modules/")
}

var binaryExt = map[string]bool{}

func init() {
	for _, e := range strings.Fields(".mkv .mpeg .mpg .ogv .ogg .oga .m4a .aac .flac .webm .wbmp .midi .mid .tga .psd .jpg .jpeg .png .gif .ico .webp .bmp .wav .mp3 .mp4 .mp2 .m4v .wma .flv .3gp .jpx .jp2 .tif .tiff .swf .zip .rar .7z .gz .pdf .avi .mov .woff .woff2 .ttf .eot") {
		binaryExt[e] = true
	}
}

func isTextExt(e string) bool {
	switch e {
	case ".fixed", ".plex", ".mustache", ".template", ".tmpl", ".hbs", ".ejs", ".skel", ".phtml", ".latte", ".volt", ".dtpl", ".txt", ".md", ".html", ".htm", ".js", ".css", ".json", ".xml", ".inc", ".tpl", ".yml", ".yaml", ".log", ".sql", ".ini", ".conf", ".sample", ".dist", ".twig", ".blade", ".stub", ".lock", ".map", ".csv", ".in", ".py", ".sh", ".rb", ".pl", ".go", ".java", ".c", ".h", ".cpp":
		return true
	}
	return false
}

var peApis = map[string]int{
	"VirtualAllocEx": 1, "WriteProcessMemory": 1, "CreateRemoteThread": 1, "NtCreateThreadEx": 1, "QueueUserAPC": 1, "SetThreadContext": 1,
	"SetWindowsHookExA": 2, "SetWindowsHookExW": 2, "GetAsyncKeyState": 2, "GetKeyboardState": 2,
	"CryptEncrypt": 3, "CryptGenKey": 3, "BCryptEncrypt": 3, "FindFirstFileW": 3, "MoveFileExW": 3,
}

func peHeur(buf []byte) []heur {
	f, err := pe.NewFile(bytes.NewReader(buf))
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []heur
	score := 0
	var why []string
	packerNames := map[string]bool{"upx0": true, "upx1": true, ".aspack": true, ".adata": true, ".themida": true, ".vmp0": true, ".vmp1": true, ".petite": true, ".mpress1": true, ".nsp0": true}
	hi := 0
	for _, s := range f.Sections {
		n := strings.ToLower(strings.TrimRight(s.Name, "\x00"))
		if packerNames[n] {
			score++
			why = append(why, "seção de empacotador "+n)
		}
		if s.Characteristics&0x20000000 != 0 { // executável
			if d, err := s.Data(); err == nil && len(d) > 4096 && shannon(d) > 7.4 {
				hi++
			}
		}
	}
	if hi > 0 {
		score++
		why = append(why, "seção executável com entropia muito alta")
	}
	syms, _ := f.ImportedSymbols()
	if len(syms) <= 3 && len(buf) > 50_000 {
		score++
		why = append(why, "quase sem imports")
	}
	cats := map[int]int{}
	for _, s := range syms {
		name := s
		if i := strings.IndexByte(s, ':'); i >= 0 {
			name = s[:i]
		}
		if c, ok := peApis[name]; ok {
			cats[c]++
		}
	}
	if cats[1] >= 3 {
		score += 2
		why = append(why, "combinação de injeção de processo (VirtualAllocEx/WriteProcessMemory/CreateRemoteThread)")
	}
	if cats[2] >= 2 {
		score += 2
		why = append(why, "hook de teclado + leitura de teclas (keylogger)")
	}
	if score >= 3 {
		out = append(out, heur{"Heur.PE.Suspicious", SevSuspicious, strings.Join(why, "; ")})
	}
	return out
}

func elfHeur(buf []byte) []heur {
	f, err := elf.NewFile(bytes.NewReader(buf))
	if err != nil {
		return nil
	}
	defer f.Close()
	if len(f.Sections) == 0 && len(buf) > 20_000 && shannon(buf) > 7.2 {
		return []heur{{"Heur.ELF.PackedNoSections", SevSuspicious, "ELF sem seções e com entropia alta (empacotado/criptografado)"}}
	}
	return nil
}
