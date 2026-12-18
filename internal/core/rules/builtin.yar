// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
// Regras embutidas do QuanticoShield (originais, baseadas em técnicas observadas em ataques reais a servidores web/Linux).
// meta severity = "suspicious" marca achados que merecem revisão humana.

rule QB_PHP_Eval_Decoded
{
  meta: vendor_soft = "1"
  meta: description = "eval/assert de conteudo decodificado (webshell)"
  strings:
    $a = /\b(eval|assert)\s*\(\s*(base64_decode|gzinflate|gzuncompress|str_rot13|rawurldecode)\s*\(/
    $b = "<?php"
  condition: $a and $b
}

rule QB_PHP_Command_From_Request
{
  meta: vendor_soft = "1"
  meta: description = "execucao de comando com entrada do usuario"
  strings:
    $a = /\b(system|passthru|shell_exec|exec|popen|proc_open|pcntl_exec)\s*\(\s*\$_(GET|POST|REQUEST|COOKIE)/
  condition: $a
}

rule QB_PHP_Write_From_Request
{
  meta: description = "gravacao de arquivo a partir de parametro HTTP"
  strings:
    $a = /file_put_contents\s*\(\s*(base64_decode\s*\()?\s*\$_(GET|POST|REQUEST)/
    $b = "<?php"
  condition: $a and $b
}

rule QB_PHP_CookieJar_Webshell
{
  meta: description = "webshell em arquivo cookie-jar JSON ([{\"Name\":\"<?php)"
  strings:
    $a = "[{\"Name\":\"<?php"
  condition: $a at 0
}

rule QB_PHP_Goto_Obfuscation
{
  meta: description = "ofuscacao por goto (familia moddofuns/filefuns)"
  strings:
    $a = /goto [A-Za-z0-9_]+; [A-Za-z0-9_]+:/
    $b = "<?php"
  condition: $b and #a > 5
}

rule QB_PHP_Remote_Eval
{
  meta: vendor_soft = "1"
  meta: description = "carrega e executa codigo remoto (eval + file_get_contents/curl)"
  strings:
    $a = /eval\s*\(\s*["']\?>["']\s*\.\s*(file_get_contents|\$)/
    $b = /@eval\s*\(/
    $c = "<?php"
  condition: $c and ($a or $b) and filesize < 3MB
}

rule QB_PHP_Require_Base64
{
  meta: description = "require/include de base64_decode"
  strings:
    $a = /\b(require|include)(_once)?\s*\(?\s*base64_decode\s*\(/
  condition: $a
}

rule QB_PHP_Zip_Wrapper_Loader
{
  meta: vendor_soft = "1"
  meta: description = "carrega payload via zip:// (dropper)"
  strings:
    $a = /zip:\/\/[^"'\s]+\.zip#/
    $b = "<?php"
  condition: $a and $b
}

rule QB_Encoded_Payload_Marker
{
  meta: description = "marcador de payload codificado do malware PHP"
  strings:
    $a = "|{-.-!!!}|"
  condition: $a at 0 or ($a in (0..200))
}

rule QB_Webshell_Known_Names
{
  meta: description = "webshell conhecida"
  strings:
    $p = "<?php"
    $a = "c99shell" nocase
    $b = "r57shell" nocase
    $c = "b374k" nocase
    $d = "FilesMan"
    $e = "IndoXploit" nocase
    $f = "WSO " fullword
    $g = "Weevely" nocase
  condition: $p and any of ($a,$b,$c,$d,$e,$f,$g)
}

rule QB_JSP_ASP_Webshell
{
  meta: description = "webshell JSP/ASP (execucao de comando a partir da requisicao)"
  strings:
    $j = /Runtime\.getRuntime\(\)\.exec\s*\(\s*request\.getParameter/
    $a = /\b(eval|Execute)\s*\(\s*Request(\.Form)?\s*[\(\[]/ nocase
  condition: any of them
}

rule QB_CryptoMiner_Config
{
  meta: vendor_soft = "1"
  meta: description = "software/configuracao de mineracao de criptomoeda"
  strings:
    $a = "stratum+tcp://"
    $b = "stratum+ssl://"
    $c = "xmrig" nocase
    $d = "cryptonight" nocase
    $e = "--donate-level"
    $f = "randomx" nocase
    $g = "pool.minexmr.com"
    $h = "nanopool.org"
    $i = "supportxmr.com"
  condition: 2 of them and filesize < 30MB
}

rule QB_Linux_Kinsing_Kdevtmpfsi
{
  meta: description = "malware Linux Kinsing/kdevtmpfsi"
  strings:
    $a = "kdevtmpfsi"
    $b = "kinsing"
    $c = "/tmp/kdevtmpfsi"
  condition: any of them and filesize < 40MB
}

rule QB_Bash_Reverse_Shell
{
  meta: description = "reverse shell em bash"
  strings:
    $a = /bash\s+-i\s*>&\s*\/dev\/tcp\/[0-9a-zA-Z\.\-]+\/[0-9]+/
    $b = /exec\s+[0-9]+<>\/dev\/tcp\//
    $c = /nc(at)?\s+(-[a-z]+\s+)*-e\s+\/bin\/(ba)?sh/
    $d = /mkfifo\s+\S+;\s*(cat|nc)\s/
  condition: any of them
}

rule QB_Python_Perl_Reverse_Shell
{
  meta: description = "reverse shell em python/perl"
  strings:
    $p1 = "socket.socket("
    $p2 = ".connect(("
    $p3 = /(os\.dup2|pty\.spawn|subprocess\.(call|Popen))/
    $q1 = "use Socket;"
    $q2 = /exec\s*\(?\s*["']\/bin\/(ba)?sh/
  condition: ($p1 and $p2 and $p3) or ($q1 and $q2)
}

rule QB_PowerShell_Reverse_Shell
{
  meta: description = "reverse shell em PowerShell"
  strings:
    $a = "New-Object System.Net.Sockets.TCPClient" nocase
    $b = "GetStream()" nocase
    $c = "iex" nocase fullword
  condition: $a and $b
}

rule QB_PowerShell_Downloader
{
  meta: description = "PowerShell baixando e executando codigo"
  meta: severity = "suspicious"
  strings:
    $a = /(IEX|Invoke-Expression)\s*\(?\s*\(?\s*New-Object\s+(System\.)?Net\.WebClient/ nocase
    $b = /\.DownloadString\s*\(\s*['"]https?:\/\// nocase
    $c = /-(enc|encodedcommand)\s+[A-Za-z0-9+\/=]{80,}/ nocase
    $d = "FromBase64String" nocase
    $e = /\[Reflection\.Assembly\]::Load/ nocase
  condition: ($a and $b) or $c or ($d and $e)
}

rule QB_JS_Browser_Miner
{
  meta: description = "minerador em JavaScript"
  strings:
    $a = "CoinHive.Anonymous"
    $b = "coinhive.min.js"
    $c = "cryptonight.wasm"
    $d = "CryptoLoot.Anonymous"
    $e = "new CoinImp.Anonymous"
  condition: any of them
}

rule QB_JS_Obfuscated_Redirect
{
  meta: description = "JS ofuscado de redirecionamento/injeção (eval(function(p,a,c,k,e,d)) em página web"
  meta: severity = "suspicious"
  strings:
    $a = "eval(function(p,a,c,k,e,"
    $b = /document\.write\(unescape\(['"](%[0-9A-Fa-f]{2}){40,}/
  condition: any of them and filesize < 2MB
}

rule QB_ELF_UPX_Packed
{
  meta: description = "executavel ELF empacotado com UPX"
  meta: severity = "suspicious"
  strings:
    $a = "UPX!"
  condition: uint32(0) == 0x464c457f and $a and filesize < 20MB
}

rule QB_Htaccess_Autoprepend_Hijack
{
  meta: description = "diretiva que injeta codigo em todas as paginas PHP"
  meta: severity = "suspicious"
  strings:
    $a = /auto_(prepend|append)_file\s*[=\s]\s*["']?[\/\w\.\-]+\.(php|jpg|png|txt|ico|gif)/ nocase
  condition: $a and filesize < 64KB
}

rule QB_PHP_Range_CharTable_Backdoor
{
  meta: description = "backdoor PHP com tabela de caracteres range() e trava md5 aninhada (familia index.php dropper)"
  strings:
    $a = "\"r\".\"a\".\"n\".\"g\".\"e\""
    $b = "md5(md5(md5(md5("
    $p = "<?php"
  condition: $p and ($a or $b)
}

rule QB_PHP_Disable_Functions_Bypass
{
  meta: description = "exploit PHP de fuga do disable_functions / sandbox escape com parametro cmd (ex.: TimeAfterFree)"
  strings:
    $p   = "<?php"
    $t1  = "Sandbox Escape" nocase
    $t2  = "disable_functions bypass" nocase
    $t3  = "TimeAfterFree" nocase
    $cmd = /\$_(GET|POST|REQUEST)\[['"]cmd['"]\]/
    $m1  = "zend_string_header"
    $m2  = "ptr2str"
    $m3  = "zif_handler_offset"
    $m4  = "dateinterval_handlers_offset"
    $m5  = "FFI::cdef" nocase
    $m6  = "gc_collect_cycles"
    $m7  = "str_shuffle(str_repeat("
  condition: $p and ( $t3 or (any of ($t1,$t2) and $cmd) or (3 of ($m1,$m2,$m3,$m4,$m7)) or ($m5 and $m6 and $cmd) )
}
