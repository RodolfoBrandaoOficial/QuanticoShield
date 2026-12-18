// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package core

import (
	"path/filepath"
	"runtime"
	"strings"
)

// Redução de falsos positivos do YARA. Regras de ASSINATURA (hashes, ClamAV) nunca são afetadas por nada daqui.

// Arquivos que nunca são executados como código malicioso: código-fonte de Go, regras YARA e texto de
// documentação. Ferramentas de segurança (como este próprio projeto) têm exemplos de malware nesses arquivos.
var yaraSkipExt = setOf(".go", ".yar", ".yara", ".rules", ".md", ".mdx", ".rst", ".sig")

// Mídia e dados binários: só as regras próprias (webshell escondida em imagem) valem; as regras genéricas da
// comunidade casam por acaso em bytes aleatórios de vídeo/imagem/modelo.
var yaraMediaExt = setOf(".jpg", ".jpeg", ".png", ".gif", ".webp", ".heic", ".bmp", ".tif", ".tiff", ".ico",
	".mov", ".m4v", ".mp4", ".mkv", ".avi", ".webm", ".mp3", ".m4a", ".wav", ".aif", ".aiff", ".flac", ".ogg",
	".strings", ".stringsdict", ".nib", ".car", ".icns", ".ttf", ".otf", ".woff", ".woff2", ".weights", ".mlmodel", ".bin")

// Imagens de disco e instaladores contêm o binário de outros programas (e as regras do próprio antivírus):
// um casamento de YARA aqui é só "suspeito", nunca "malware" confirmado.
var yaraContainerExt = setOf(".dmg", ".iso", ".img", ".pkg", ".msi", ".deb", ".rpm")

func setOf(xs ...string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// weakYaraRule: regras que só identificam o TIPO do arquivo ou indícios fracos (ex.: "is__osx" = "é um executável
// de macOS", "possible_includes_base64_packed_functions"). Não são detecção de malware e não devem ser mostradas.
func weakYaraRule(name string) bool {
	n := strings.ToLower(name)
	return strings.HasPrefix(n, "is__") || strings.HasPrefix(n, "is_") && strings.Contains(n, "_file") ||
		strings.HasPrefix(n, "possible_") || strings.HasPrefix(n, "maybe_") || strings.HasPrefix(n, "contains_")
}

// osManaged: pastas de programas instalados pelo sistema/fabricante, onde as regras genéricas da comunidade
// quase só geram alarme falso (ex.: Final Cut Pro em /Applications). O que vale ali é hash/ClamAV e as regras próprias.
func osManaged(path string) bool {
	p := filepath.ToSlash(path)
	switch runtime.GOOS {
	case "darwin":
		return strings.HasPrefix(p, "/System/") || strings.HasPrefix(p, "/Library/Apple/") ||
			(strings.HasPrefix(p, "/Applications/") && strings.Contains(p, ".app/Contents/")) ||
			strings.HasPrefix(p, "/usr/libexec/") || strings.HasPrefix(p, "/usr/lib/")
	case "windows":
		lp := strings.ToLower(p)
		return strings.Contains(lp, ":/windows/") || strings.Contains(lp, ":/program files/") || strings.Contains(lp, ":/program files (x86)/")
	}
	return false
}

// yaraAllowed decide se a regra r pode gerar achado em name e com qual gravidade.
func yaraAllowed(r *YRule, name string, sev Severity) (Severity, bool) {
	ext := strings.ToLower(filepath.Ext(name))
	if yaraSkipExt[ext] {
		return sev, false
	}
	builtin := r.Source == "builtin"
	if weakYaraRule(r.Name) {
		return sev, false
	}
	if !builtin && (yaraMediaExt[ext] || osManaged(name)) {
		return sev, false
	}
	if yaraContainerExt[ext] && sev == SevMalware {
		sev = SevSuspicious
	}
	return sev, true
}
