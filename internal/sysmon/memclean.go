// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package sysmon

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"quanticobit.com/qbshield/internal/proc"
)

type CleanStep struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Note string `json:"note,omitempty"`
}

type CleanReport struct {
	Mode       string      `json:"mode"` // normal | forced
	Before     MemInfo     `json:"before"`
	After      MemInfo     `json:"after"`
	Freed      int64       `json:"freed"` // bytes a mais de memória livre/disponível (0 se nada mudou)
	Steps      []CleanStep `json:"steps"`
	NeedsAdmin bool        `json:"needs_admin"`
	Suggest    []ProcStat  `json:"suggest,omitempty"` // só na forçada: maiores consumidores que podem ser encerrados
}

// CleanMemory libera memória SEM fechar nenhum programa:
//   - normal: devolve ao sistema o que dá para devolver com segurança (cache de arquivos, memória "reservada"
//     por programas parados);
//   - forced: vai mais fundo (cache completo, páginas modificadas, swap) e lista os programas que mais usam
//     memória para VOCÊ decidir se encerra algum. Nunca fecha nada sozinho.
//
// allowPrompt só vale no macOS: permite mostrar a janela de senha do sistema (purge exige administrador).
func CleanMemory(mode string, allowPrompt bool) CleanReport {
	if mode != "forced" {
		mode = "normal"
	}
	r := CleanReport{Mode: mode, Before: GetMemInfo()}
	add := func(name string, ok bool, note string) { r.Steps = append(r.Steps, CleanStep{name, ok, note}) }
	forced := mode == "forced"

	switch runtime.GOOS {
	case "linux":
		out, err := proc.Command("sync").CombinedOutput()
		add("Gravar dados pendentes no disco (sync)", err == nil, strings.TrimSpace(string(out)))
		lvl := "1"
		if forced {
			lvl = "3"
		}
		if err := writeProc("/proc/sys/vm/drop_caches", lvl); err != nil {
			r.NeedsAdmin = true
			add("Devolver o cache de arquivos ao sistema", false, "precisa de administrador — abra o QuanticoShield como serviço ou rode: sudo qbshield mem clean")
		} else {
			add("Devolver o cache de arquivos ao sistema", true, map[string]string{"1": "cache de páginas", "3": "cache de páginas, diretórios e inodes"}[lvl])
			if forced {
				add("Compactar a memória fragmentada", writeProc("/proc/sys/vm/compact_memory", "1") == nil, "")
				if r.Before.SwapUsed > 0 && r.Before.Available > r.Before.SwapUsed+r.Before.SwapUsed/5 {
					// só mexe no swap se couber na RAM disponível (senão o sistema ficaria sem memória)
					o1, e1 := runT(90*time.Second, "swapoff", "-a")
					o2, e2 := runT(30*time.Second, "swapon", "-a")
					add("Esvaziar o swap de volta para a RAM", e1 == nil && e2 == nil, strings.TrimSpace(o1+o2))
				} else if r.Before.SwapUsed > 0 {
					add("Esvaziar o swap de volta para a RAM", false, "pulado: não há RAM disponível suficiente para receber o swap com segurança")
				}
			}
		}
	case "darwin":
		var err error
		var out string
		if os.Geteuid() == 0 {
			out, err = runT(60*time.Second, "/usr/sbin/purge")
		} else if allowPrompt {
			out, err = runT(120*time.Second, "osascript", "-e", `do shell script "/usr/sbin/purge" with administrator privileges with prompt "O QuanticoShield quer liberar a memória em cache."`)
		} else {
			r.NeedsAdmin = true
			add("Liberar memória em cache (purge)", false, "o macOS pede a senha de administrador; confirme na janela do QuanticoShield")
			err = errSkip
		}
		if err != errSkip {
			if err != nil {
				r.NeedsAdmin = true
				add("Liberar memória em cache (purge)", false, "não autorizado ou falhou: "+strings.TrimSpace(out))
			} else {
				add("Liberar memória em cache (purge)", true, "")
				if forced {
					time.Sleep(2 * time.Second)
					_, err2 := runT(60*time.Second, "osascript", "-e", `do shell script "/usr/sbin/purge" with administrator privileges`)
					add("Segunda passada (memória que liberou entre as passadas)", err2 == nil, "")
				}
			}
		}
	case "windows":
		o, err := runPS(winMemScript(forced))
		if err != nil {
			add("Reduzir a memória reservada pelos programas", false, strings.TrimSpace(o))
			break
		}
		var trim, stby, modf int
		fmt.Sscanf(strings.TrimSpace(o), "%d %d %d", &trim, &stby, &modf)
		add("Reduzir a memória reservada pelos programas", true, strconv.Itoa(trim)+" processos ajustados (nenhum foi fechado)")
		if forced {
			if stby == 0 {
				add("Limpar a lista de espera e as páginas modificadas", true, "")
			} else {
				r.NeedsAdmin = true
				add("Limpar a lista de espera e as páginas modificadas", false, "precisa de administrador — abra o QuanticoShield como administrador")
			}
			_ = modf
		}
	default:
		add("Liberar memória", false, "não suportado neste sistema")
	}

	time.Sleep(1500 * time.Millisecond)
	r.After = GetMemInfo()
	d1 := int64(r.After.Free) - int64(r.Before.Free)
	d2 := int64(r.After.Available) - int64(r.Before.Available)
	if d2 > d1 {
		d1 = d2
	}
	if d1 > 0 {
		r.Freed = d1
	}
	if forced {
		for _, p := range TopProcs("mem", 25) {
			if !p.Protected && p.Mem > 150<<20 {
				r.Suggest = append(r.Suggest, p)
			}
			if len(r.Suggest) >= 8 {
				break
			}
		}
	}
	return r
}

var errSkip = fmt.Errorf("skip")

func writeProc(path, v string) error {
	if err := os.WriteFile(path, []byte(v), 0o200); err == nil {
		return nil
	}
	if os.Geteuid() != 0 { // sudo sem senha configurado? (não pede nada: -n)
		c := proc.Command("sudo", "-n", "tee", path)
		c.Stdin = strings.NewReader(v)
		if c.Run() == nil {
			return nil
		}
	}
	return os.ErrPermission
}

func runT(timeout time.Duration, name string, args ...string) (string, error) {
	return runCmd(timeout, name, args...)
}

func runCmd(timeout time.Duration, name string, args ...string) (string, error) {
	c := proc.Command(name, args...)
	var out strings.Builder
	c.Stdout, c.Stderr = &out, &out
	if err := c.Start(); err != nil {
		return "", err
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	select {
	case err := <-done:
		return out.String(), err
	case <-time.After(timeout):
		_ = c.Process.Kill()
		return out.String(), fmt.Errorf("tempo esgotado")
	}
}

func runPS(script string) (string, error) {
	f, err := os.CreateTemp("", "qsmem-*.ps1")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	_, _ = f.WriteString(script)
	f.Close()
	return runCmd(120*time.Second, "powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", f.Name())
}

func winMemScript(forced bool) string {
	body := `Add-Type -TypeDefinition @'
using System; using System.Runtime.InteropServices; using System.Diagnostics;
public static class QSMem {
  [DllImport("psapi.dll")] static extern bool EmptyWorkingSet(IntPtr h);
  [DllImport("kernel32.dll")] static extern IntPtr OpenProcess(uint a, bool i, int pid);
  [DllImport("kernel32.dll")] static extern bool CloseHandle(IntPtr h);
  [DllImport("ntdll.dll")] static extern int NtSetSystemInformation(int cls, ref int info, int len);
  [DllImport("advapi32.dll", SetLastError=true)] static extern bool OpenProcessToken(IntPtr p, uint acc, out IntPtr tok);
  [DllImport("advapi32.dll", SetLastError=true, CharSet=CharSet.Unicode)] static extern bool LookupPrivilegeValue(string sys, string name, out long luid);
  [StructLayout(LayoutKind.Sequential, Pack=1)] struct TP { public int Count; public long Luid; public int Attr; }
  [DllImport("advapi32.dll", SetLastError=true)] static extern bool AdjustTokenPrivileges(IntPtr tok, bool dis, ref TP n, int len, IntPtr p, IntPtr r);
  public static int TrimAll() {
    int n = 0;
    foreach (var p in Process.GetProcesses()) {
      try { IntPtr h = OpenProcess(0x0100 | 0x0400, false, p.Id); if (h != IntPtr.Zero) { if (EmptyWorkingSet(h)) n++; CloseHandle(h); } } catch { }
    }
    return n;
  }
  static int Mem(int cmd) {
    IntPtr tok; if (!OpenProcessToken(Process.GetCurrentProcess().Handle, 0x28, out tok)) return -1;
    TP tp = new TP(); tp.Count = 1; tp.Attr = 2;
    if (!LookupPrivilegeValue(null, "SeProfileSingleProcessPrivilege", out tp.Luid)) return -2;
    AdjustTokenPrivileges(tok, false, ref tp, 0, IntPtr.Zero, IntPtr.Zero);
    return NtSetSystemInformation(80, ref cmd, 4);
  }
  public static int FlushModified() { return Mem(3); }
  public static int PurgeStandby() { return Mem(4); }
}
'@
$t = [QSMem]::TrimAll()
`
	if forced {
		body += `$m = [QSMem]::FlushModified()
$s = [QSMem]::PurgeStandby()
$t = [QSMem]::TrimAll()
"$t $s $m"
`
	} else {
		body += `"$t 0 0"
`
	}
	return body
}

// ---------------------------------------------------------------- encerrar um programa (sempre por escolha do usuário)

func procIdentity(pid int) (name, user string) {
	switch runtime.GOOS {
	case "linux":
		if b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/comm"); err == nil {
			name = strings.TrimSpace(string(b))
		}
		if sb, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status"); err == nil {
			for _, ln := range strings.Split(string(sb), "\n") {
				if strings.HasPrefix(ln, "Uid:") {
					if f := strings.Fields(ln); len(f) > 1 {
						user = userName(f[1])
					}
				}
			}
		}
	case "windows":
		out := strings.TrimSpace(run(10*time.Second, "tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/FO", "CSV", "/NH"))
		if f := strings.Split(out, `","`); len(f) > 0 {
			name = strings.Trim(f[0], `"`)
		}
	default:
		f := strings.Fields(run(5*time.Second, "ps", "-p", strconv.Itoa(pid), "-o", "user=,comm="))
		if len(f) >= 2 {
			user = f[0]
			name = strings.Join(f[1:], " ")
			if i := strings.LastIndex(name, "/"); i >= 0 {
				name = name[i+1:]
			}
		}
	}
	return
}

// KillProc encerra um programa escolhido pelo usuário. Recusa processos do sistema, da sessão, de segurança e
// o próprio QuanticoShield. force=false pede para fechar normalmente (SIGTERM); force=true mata na hora.
func KillProc(pid int, force bool) error {
	if pid <= 0 {
		return fmt.Errorf("pid inválido")
	}
	name, user := procIdentity(pid)
	if name == "" {
		return fmt.Errorf("o processo %d não existe mais", pid)
	}
	if p, why := protectedProc(pid, name, user); p {
		return fmt.Errorf("%s não pode ser encerrado: %s", name, why)
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	if force || runtime.GOOS == "windows" {
		return p.Kill()
	}
	return p.Signal(syscall.SIGTERM)
}
