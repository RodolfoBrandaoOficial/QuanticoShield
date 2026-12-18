// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package main

import (
	"embed"
	"encoding/json"
	"os/exec"
	"path/filepath"

	"os"
	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/proc"
)

// Ícones da bandeja (fundo branco + bolinha de estado). Embutidos: nada é baixado.
//
//go:embed trayicons/*.ico
var trayIcons embed.FS

// trayState resume a proteção em UMA palavra — a mesma regra vale no Windows, no macOS e na CLI:
//
//	ok   (verde)    protegido: tempo real ligado e nada pendente
//	warn (amarelo)  atenção: tempo real desligado
//	crit (vermelho) crítico: ameaça pendente da última análise ou achado CRÍTICO na auditoria
//	off  (cinza)    o QuanticoShield em segundo plano não está respondendo
func trayState(addr, tok string) (state string, realtime bool) {
	b, code, err := apiCall(addr, tok, "GET", "/api/status", "")
	if err != nil || code != 200 {
		return "off", false
	}
	var s struct {
		Realtime  bool `json:"realtime"`
		AuditCrit int  `json:"audit_crit"`
		LastScan  *struct {
			Threats []json.RawMessage `json:"threats"`
		} `json:"last_scan"`
	}
	if json.Unmarshal(b, &s) != nil {
		return "off", false
	}
	switch {
	case s.AuditCrit > 0 || (s.LastScan != nil && len(s.LastScan.Threats) > 0):
		return "crit", s.Realtime
	case !s.Realtime:
		return "warn", s.Realtime
	}
	return "ok", s.Realtime
}

// windowsTrayCmd grava os ícones e o script e devolve o comando que abre a bandeja (PowerShell/WinForms,
// já incluso no Windows). O script fala direto com a API local — não depende da saída de nenhum .exe.
func windowsTrayCmd(exe string) *exec.Cmd {
	cfg, err := core.LoadConfig()
	if err != nil {
		cfg = core.DefaultConfig()
	}
	dir := core.Dir("tray")
	for _, n := range []string{"ok", "warn", "crit", "off"} {
		b, err := trayIcons.ReadFile("trayicons/tray-" + n + ".ico")
		if err != nil || os.WriteFile(filepath.Join(dir, "tray-"+n+".ico"), b, 0o600) != nil {
			return nil
		}
	}
	p := filepath.Join(dir, "tray.ps1")
	// BOM UTF-8: sem ele o PowerShell 5 lê os acentos como ANSI e mostra caracteres quebrados.
	if os.WriteFile(p, append([]byte("\xef\xbb\xbf"), trayPS1...), 0o600) != nil {
		return nil
	}
	return proc.Command("powershell", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-ExecutionPolicy", "Bypass",
		"-File", p, "-Exe", exe, "-Addr", cfg.WebAddr, "-TokFile", filepath.Join(core.Home(), "web.token"), "-IconDir", dir)
}

func macTrayCmd(exe string) *exec.Cmd {
	p := filepath.Join(core.Dir("tray"), "tray.js")
	if os.WriteFile(p, []byte(trayJXA), 0o600) != nil {
		return nil
	}
	cfg, err := core.LoadConfig()
	if err != nil {
		cfg = core.DefaultConfig()
	}
	return proc.Command("osascript", "-l", "JavaScript", p, exe, cfg.WebAddr, filepath.Join(core.Home(), "web.token"))
}

const trayPS1 = `param([string]$Exe, [string]$Addr, [string]$TokFile, [string]$IconDir)
$ErrorActionPreference = 'SilentlyContinue'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type -TypeDefinition @'
using System; using System.Text; using System.Collections.Generic; using System.Runtime.InteropServices;
public static class QSWin {
  delegate bool EnumProc(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] static extern bool EnumWindows(EnumProc p, IntPtr l);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetClassName(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] static extern bool IsIconic(IntPtr h);
  [DllImport("user32.dll")] static extern bool ShowWindow(IntPtr h, int c);
  [DllImport("user32.dll")] static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  [DllImport("user32.dll")] static extern IntPtr SendMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  // janelinha do painel rápido (título "QuanticoShield · Painel rápido")
  public static long FindPopover() {
    long found = 0;
    EnumWindows((h, l) => {
      if (!IsWindowVisible(h)) return true;
      var t = new StringBuilder(256); GetWindowText(h, t, 256);
      var c = new StringBuilder(64); GetClassName(h, c, 64);
      if (t.ToString().StartsWith("QuanticoShield \u00b7 Painel") && c.ToString() == "Chrome_WidgetWin_1") { found = h.ToInt64(); return false; }
      return true;
    }, IntPtr.Zero);
    return found;
  }
  public static void CloseWin(long h) { SendMessage(new IntPtr(h), 0x0010, IntPtr.Zero, IntPtr.Zero); }
  // janelas do app (Chromium --app, título "QuanticoShield...") que o usuário minimizou
  public static List<long> Minimized() {
    var r = new List<long>();
    EnumWindows((h, l) => {
      if (!IsWindowVisible(h) || !IsIconic(h)) return true;
      var t = new StringBuilder(256); GetWindowText(h, t, 256);
      var c = new StringBuilder(64); GetClassName(h, c, 64);
      if (t.ToString().StartsWith("QuanticoShield") && !t.ToString().StartsWith("QuanticoShield \u00b7 Painel") && c.ToString() == "Chrome_WidgetWin_1") r.Add(h.ToInt64());
      return true;
    }, IntPtr.Zero);
    return r;
  }
  public static void Hide(long h) { ShowWindow(new IntPtr(h), 0); }
  public static void Show(long h) { ShowWindow(new IntPtr(h), 9); SetForegroundWindow(new IntPtr(h)); }
}
'@
[void][QSWin]::SetProcessDPIAware()
$created = $false
$mutex = New-Object System.Threading.Mutex($true, 'Local\QuanticoShieldTray', [ref]$created)
if (-not $created) { exit }

$icons = @{}
foreach ($k in 'ok','warn','crit','off') {
  $icons[$k] = New-Object System.Drawing.Icon((Join-Path $IconDir "tray-$k.ico"), [System.Windows.Forms.SystemInformation]::SmallIconSize)
}
$texts = @{
  ok   = 'QuanticoShield - protegido'
  warn = 'QuanticoShield - atenção: proteção em tempo real desligada'
  crit = 'QuanticoShield - ATENÇÃO: ameaça pendente'
  off  = 'QuanticoShield - parado'
}
$script:state = 'off'; $script:rt = $false; $script:hidden = New-Object System.Collections.ArrayList

function Api($method, $path, $body) {
  $tok = (Get-Content -Raw -LiteralPath $TokFile).Trim()
  $h = @{ 'X-QB-Token' = $tok; 'Origin' = "http://$Addr" }
  if ($method -eq 'POST') { return Invoke-RestMethod -Method Post -Uri "http://$Addr$path" -Headers $h -ContentType 'application/json' -Body $body -TimeoutSec 20 }
  return Invoke-RestMethod -Method Get -Uri "http://$Addr$path" -Headers $h -TimeoutSec 4
}

$ni = New-Object System.Windows.Forms.NotifyIcon
$ni.Icon = $icons['off']; $ni.Text = $texts['off']
$menu = New-Object System.Windows.Forms.ContextMenuStrip
$head = $menu.Items.Add($texts['off']); $head.Enabled = $false
$null = $menu.Items.Add('-')
$open  = $menu.Items.Add('Abrir QuanticoShield')
$flash = $menu.Items.Add('Análise rápida agora')
$memItem = $menu.Items.Add('Limpar memória')
$rtItem = $menu.Items.Add('Proteção em tempo real'); $rtItem.CheckOnClick = $false
$rep   = $menu.Items.Add('Salvar relatório (.log) em Downloads')
$null = $menu.Items.Add('-')
$about = $menu.Items.Add('Sobre: QuanticoBit · Rodolfo Brandão')
$null = $menu.Items.Add('-')
$quit  = $menu.Items.Add('Encerrar proteção e sair')

function Refresh-State {
  $old = $script:state
  try {
    $s = Api 'GET' '/api/status' $null
    $threats = 0; if ($s.last_scan -and $s.last_scan.threats) { $threats = @($s.last_scan.threats).Count }
    $script:rt = [bool]$s.realtime
    if (($s.audit_crit -gt 0) -or ($threats -gt 0)) { $script:state = 'crit' }
    elseif (-not $script:rt) { $script:state = 'warn' }
    else { $script:state = 'ok' }
  } catch { $script:state = 'off'; $script:rt = $false }
  $ni.Icon = $icons[$script:state]; $ni.Text = $texts[$script:state]; $head.Text = $texts[$script:state]
  $rtItem.Checked = $script:rt
  if ($script:state -eq 'crit' -and $old -ne 'crit') {
    $ni.ShowBalloonTip(6000, 'QuanticoShield', 'Há uma ameaça pendente. Abra o aplicativo para ver e resolver.', 'Warning')
  }
}

function Open-App {
  if ($script:hidden.Count -gt 0) {
    foreach ($h in @($script:hidden)) { [QSWin]::Show([long]$h) }
    $script:hidden.Clear()
  } else {
    Start-Process -FilePath $Exe -ArgumentList 'app','--no-tray' -WindowStyle Hidden
  }
}

# Painel rápido (estilo CleanMyMac): clique esquerdo no ícone abre/fecha a janelinha perto do relógio.
function Toggle-Pop {
  $w = [QSWin]::FindPopover()
  if ($w -ne 0) { [QSWin]::CloseWin($w); return }
  $wa = [System.Windows.Forms.Screen]::PrimaryScreen.WorkingArea
  $g = [System.Drawing.Graphics]::FromHwnd([IntPtr]::Zero); $sc = $g.DpiX / 96.0; $g.Dispose()
  if ($sc -lt 1) { $sc = 1 }
  $x = [int](($wa.Right / $sc) - 430 - 10); $y = [int](($wa.Bottom / $sc) - 640 - 10)
  if ($x -lt 0) { $x = 0 }; if ($y -lt 0) { $y = 0 }
  Start-Process -FilePath $Exe -ArgumentList 'app','--no-tray','--popover','--pos',"$x,$y" -WindowStyle Hidden
}
$open.add_Click({ Open-App })
$null = $menu.Items.Insert(2, (New-Object System.Windows.Forms.ToolStripMenuItem('Painel rápido')))
$menu.Items[2].add_Click({ Toggle-Pop })
$ni.add_MouseUp({ param($s, $e) if ($e.Button -eq [System.Windows.Forms.MouseButtons]::Left) { Toggle-Pop } })
$ni.add_DoubleClick({ })
$flash.add_Click({
  try { $null = Api 'POST' '/api/scan/start' '{"mode":"flash"}'; $ni.ShowBalloonTip(3000, 'QuanticoShield', 'Análise rápida iniciada.', 'Info'); Open-App }
  catch { $ni.ShowBalloonTip(4000, 'QuanticoShield', 'Não consegui iniciar a análise.', 'Error') }
})
$memItem.add_Click({
  try {
    $r = Api 'POST' '/api/mem/clean' '{"mode":"normal","prompt":false}' | ConvertFrom-Json
    $mb = [math]::Round($r.freed / 1MB)
    $ni.ShowBalloonTip(3500, 'QuanticoShield', "Memória liberada: $mb MB", 'Info')
  } catch { $ni.ShowBalloonTip(4000, 'QuanticoShield', 'Não consegui limpar a memória.', 'Error') }
})
$rtItem.add_Click({
  try {
    $on = -not $script:rt
    $null = Api 'POST' '/api/realtime' ('{"On":' + $on.ToString().ToLower() + '}')
    Refresh-State
    if ($script:rt) { $ni.ShowBalloonTip(3000, 'QuanticoShield', 'Proteção em tempo real LIGADA.', 'Info') } else { $ni.ShowBalloonTip(3000, 'QuanticoShield', 'Proteção em tempo real DESLIGADA.', 'Warning') }
  } catch { $ni.ShowBalloonTip(4000, 'QuanticoShield', 'Não consegui alterar o tempo real.', 'Error') }
})
$rep.add_Click({
  try {
    $dir = Join-Path $env:USERPROFILE 'Downloads'; if (-not (Test-Path $dir)) { $dir = $env:USERPROFILE }
    $f = Join-Path $dir ('QuanticoShield-relatorio-' + (Get-Date -Format 'yyyyMMdd-HHmmss') + '.log')
    $tok = (Get-Content -Raw -LiteralPath $TokFile).Trim()
    Invoke-WebRequest -UseBasicParsing -Uri "http://$Addr/api/report" -Headers @{ 'X-QB-Token' = $tok; 'Origin' = "http://$Addr" } -OutFile $f -TimeoutSec 60
    $ni.ShowBalloonTip(4000, 'QuanticoShield', 'Relatório salvo em Downloads.', 'Info')
    Start-Process explorer.exe "/select,$f"
  } catch { $ni.ShowBalloonTip(4000, 'QuanticoShield', 'Não consegui gerar o relatório.', 'Error') }
})
$about.add_Click({ Start-Process 'https://shield.quanticobit.com' })
$quit.add_Click({
  Start-Process -FilePath $Exe -ArgumentList 'app','--stop' -WindowStyle Hidden -Wait
  $ni.Visible = $false; [System.Windows.Forms.Application]::Exit()
})
$ni.ContextMenuStrip = $menu
$ni.Visible = $true

# Relógio: a cada 1,5 s esconde a janela do app se o usuário a minimizou (vai para a bandeja);
# a cada ~6 s atualiza a cor do ícone.
$script:tick = 0
$timer = New-Object System.Windows.Forms.Timer
$timer.Interval = 1500
$timer.add_Tick({
  foreach ($h in [QSWin]::Minimized()) { [QSWin]::Hide($h); [void]$script:hidden.Add($h) }
  $script:tick++
  if ($script:tick % 4 -eq 1) { Refresh-State }
})
Refresh-State
$timer.Start()
[System.Windows.Forms.Application]::Run()
$timer.Stop(); $ni.Dispose()
`

const trayJXA = `ObjC.import('Cocoa');
ObjC.import('WebKit');
function run(argv) {
  var exe = argv[0], addr = argv[1], tokFile = argv[2];
  var app = $.NSApplication.sharedApplication;
  app.setActivationPolicy($.NSApplicationActivationPolicyAccessory);
  var dots = { ok: '🟢', warn: '🟡', crit: '🔴', off: '⚪' };
  var tips = {
    ok: 'QuanticoShield - protegido',
    warn: 'QuanticoShield - atenção: tempo real desligado',
    crit: 'QuanticoShield - ATENÇÃO: ameaça pendente',
    off: 'QuanticoShield - parado'
  };
  function launch(args) { var t = $.NSTask.alloc.init; t.launchPath = exe; t.arguments = args; t.launch; return t; }
  var item = $.NSStatusBar.systemStatusBar.statusItemWithLength(-1);
  var head = null;
  function status() {
    var t = $.NSTask.alloc.init, p = $.NSPipe.pipe;
    t.launchPath = exe; t.arguments = ['app', '--no-tray', '--action', 'status']; t.standardOutput = p; t.standardError = $.NSPipe.pipe;
    try { t.launch; var d = p.fileHandleForReading.readDataToEndOfFile; t.waitUntilExit;
      var s = ObjC.unwrap($.NSString.alloc.initWithDataEncoding(d, 4)).trim();
      return dots[s] ? s : 'off';
    } catch (e) { return 'off'; }
  }
  ObjC.registerSubclass({
    name: 'QBTrayDelegate',
    methods: {
      'clicou:': { types: ['void', ['id']], implementation: function (s) {
        var ev = $.NSApplication.sharedApplication.currentEvent;
        var right = ev.type == 4 /* NSEventTypeRightMouseUp */ || (ev.modifierFlags & (1 << 18)) != 0 /* ctrl */;
        if (right) { item.menu = menu; item.button.performClick(null); item.menu = null; }
        else showPop();
      } },
      'painel:': { types: ['void', ['id']], implementation: function (s) { showPop(); } },
      'abrir:': { types: ['void', ['id']], implementation: function (s) { launch(['app', '--no-tray']); } },
      'flash:': { types: ['void', ['id']], implementation: function (s) { launch(['app', '--no-tray', '--action', 'flash']); } },
      'mem:': { types: ['void', ['id']], implementation: function (s) { launch(['app', '--no-tray', '--action', 'cleanmem']); } },
      'rt:': { types: ['void', ['id']], implementation: function (s) { launch(['app', '--no-tray', '--action', 'realtime']); } },
      'rep:': { types: ['void', ['id']], implementation: function (s) { launch(['app', '--no-tray', '--action', 'report']); } },
      'sobre:': { types: ['void', ['id']], implementation: function (s) { var t = $.NSTask.alloc.init; t.launchPath = '/usr/bin/open'; t.arguments = ['https://shield.quanticobit.com']; t.launch; } },
      'tick:': { types: ['void', ['id']], implementation: function (s) {
        var st = status();
        item.button.title = $(dots[st] + ' QS');
        item.button.toolTip = $(tips[st]);
        head.title = $(dots[st] + ' ' + tips[st]);
      } },
      'sair:': { types: ['void', ['id']], implementation: function (s) {
        var t = launch(['app', '--stop']); t.waitUntilExit;
        $.NSApplication.sharedApplication.terminate(null);
      } }
    }
  });
  var d = $.QBTrayDelegate.alloc.init;
  var menu = $.NSMenu.alloc.init;
  // Painel rápido: popover preso ao ícone da barra de menus (WKWebView carregando a página local /tray.html)
  var pop = $.NSPopover.alloc.init;
  pop.behavior = 1; // NSPopoverBehaviorTransient: fecha ao clicar fora
  pop.contentSize = $.NSMakeSize(430, 640);
  var vc = $.NSViewController.alloc.init;
  var wv = $.WKWebView.alloc.initWithFrameConfiguration($.NSMakeRect(0, 0, 430, 640), $.WKWebViewConfiguration.alloc.init);
  vc.view = wv; pop.contentViewController = vc;
  function loadPop() {
    var tok = '';
    try { tok = ObjC.unwrap($.NSString.stringWithContentsOfFileEncodingError($(tokFile), 4, null)).trim(); } catch (e) { return; }
    wv.loadRequest($.NSURLRequest.requestWithURL($.NSURL.URLWithString($('http://' + addr + '/?t=' + tok + '&tray=1'))));
  }
  function showPop() {
    if (pop.shown) { pop.close; return; }
    loadPop();
    app.activateIgnoringOtherApps(true);
    pop.showRelativeToRectOfViewPreferredEdge(item.button.bounds, item.button, 1);
  }
  head = menu.addItemWithTitleActionKeyEquivalent($(tips.off), null, $(''));
  head.enabled = false;
  menu.addItem($.NSMenuItem.separatorItem);
  function add(title, sel) { var m = menu.addItemWithTitleActionKeyEquivalent($(title), sel, $('')); m.target = d; return m; }
  add('Painel rápido', 'painel:');
  add('Abrir QuanticoShield', 'abrir:');
  add('Análise rápida agora', 'flash:');
  add('Limpar memória', 'mem:');
  add('Ligar/desligar tempo real', 'rt:');
  add('Salvar relatório (.log)', 'rep:');
  add('Sobre: QuanticoBit · Rodolfo Brandão', 'sobre:');
  menu.addItem($.NSMenuItem.separatorItem);
  add('Encerrar proteção e sair', 'sair:');
  try {
    item.button.target = d;
    item.button.action = 'clicou:';
    item.button.sendActionOn(4 | 16); // soltar o botão esquerdo ou o direito
  } catch (e) { item.menu = menu; } // se o macOS recusar, ao menos o menu continua funcionando
  d.tick(null);
  $.NSTimer.scheduledTimerWithTimeIntervalTargetSelectorUserInfoRepeats(6, d, 'tick:', null, true);
  app.run;
}
`
