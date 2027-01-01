package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/qdd-framework/qdd/pkg/puertas"
)

// Rule: Prohibido usar 'else'
// FND-414 (MEJ-158, reportado desde otra instalación, 2026-12-26): con git lento, la puerta audit gastaba el tope
// que compartía con las demás y el comando pasaba entero y sin aviso, aunque la puerta finding sí podía decidir.

// conGitLentoAlArmarLaHuella pone primero en el PATH un git cuyo «add -A» (la huella de la puerta audit) tarda 3 s.
func conGitLentoAlArmarLaHuella(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("el git lento es un script de sh")
	}
	gitReal, err := exec.LookPath("git")
	if err != nil {
		t.Skip("sin git")
	}
	lento := t.TempDir()
	script := "#!/bin/sh\ncase \" $* \" in *\" add -A \"*) sleep 3; exec " + gitReal + " \"$@\" ;; *\" write-tree \"*) " + gitReal + " \"$@\"; r=$?; touch " + lento + "/listo.$$; exit $r ;; esac\nexec " + gitReal + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(lento, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", lento+string(os.PathListSeparator)+os.Getenv("PATH"))
	viejo := topePuertas
	topePuertas = 300 * time.Millisecond
	t.Cleanup(func() { topePuertas = viejo })
	// La huella abandonada sigue en segundo plano: se espera su write-tree antes de borrar el repositorio (FND-380).
	t.Cleanup(func() {
		for limite := time.Now().Add(15 * time.Second); time.Now().Before(limite); time.Sleep(20 * time.Millisecond) {
			if listos, _ := filepath.Glob(filepath.Join(lento, "listo.*")); len(listos) >= 1 {
				return
			}
		}
	})
}

func resultadosPorPuerta(t *testing.T, home, repo string) map[string]string {
	t.Helper()
	regs, _, err := puertas.LeerRegistro(home, filepath.Base(repo))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, r := range regs {
		out[r.Puerta] = r.Resultado
	}
	return out
}

func TestPuertas_UnaPuertaLentaNoLeQuitaElTurnoALaQueSiDecide_FND414(t *testing.T) {
	home, repo := proyectoConPuertas(t, "puertas: {}\n")
	t.Setenv("CLAUDECODE", "")
	if err := puertas.GuardarMarca(repo, "abc"); err != nil {
		t.Fatal(err)
	}
	conGitLentoAlArmarLaHuella(t)

	codigo, msg, avisos := revisarConAvisos(repo, "s-1", `git commit -m "fix: mul"`)
	if codigo != codigoRechazo || !strings.Contains(msg, "un fix nombra su finding") {
		t.Fatalf("la puerta finding decide aunque audit no alcance: %d %q", codigo, msg)
	}
	por := resultadosPorPuerta(t, home, repo)
	if por[puertas.PuertaAudit] != puertas.Error || por[puertas.PuertaFinding] != puertas.Rechaza {
		t.Fatalf("audit queda como error y finding como rechazo: %v", por)
	}
	if len(avisos) != 1 || !strings.Contains(avisos[0], "audit") {
		t.Fatalf("y el aviso nombra la puerta que no decidió: %q", avisos)
	}
}

func TestPuertas_LaQueNoAlcanzaADecidirLoAvisa_FND414(t *testing.T) {
	_, repo := proyectoConPuertas(t, "puertas: {}\n")
	t.Setenv("CLAUDECODE", "")
	if err := puertas.GuardarMarca(repo, "abc"); err != nil {
		t.Fatal(err)
	}
	conGitLentoAlArmarLaHuella(t)

	codigo, msg, avisos := revisarConAvisos(repo, "s-1", "git commit -m x")
	if codigo != 0 || msg != "" {
		t.Fatalf("sin decidir a tiempo sigue dejando pasar: %d %q", codigo, msg)
	}
	if len(avisos) != 1 || !strings.Contains(avisos[0], "audit") || !strings.Contains(avisos[0], "dejó pasar") || !strings.Contains(avisos[0], "qdd audit") {
		t.Fatalf("pero lo dice, con la puerta y qué correr: %q", avisos)
	}
}

func TestPuertas_UnErrorPropioTambienLoAvisa_FND414(t *testing.T) {
	_, repo := proyectoConPuertas(t, "puertas: {}\n")
	t.Setenv("CLAUDECODE", "")
	if err := os.MkdirAll(filepath.Join(repo, ".git", "qdd-audit-marca"), 0o755); err != nil {
		t.Fatal(err)
	}
	codigo, msg, avisos := revisarConAvisos(repo, "s-1", "git commit -m x")
	if codigo != 0 || msg != "" || len(avisos) != 1 || !strings.Contains(avisos[0], "audit") {
		t.Fatalf("un error propio deja pasar y lo avisa: %d %q %q", codigo, msg, avisos)
	}
}

func TestPuertas_LaQuePasaNoAvisaNada_FND414(t *testing.T) {
	_, repo := proyectoConPuertas(t, "puertas: {}\n")
	t.Setenv("CLAUDECODE", "")
	codigo, msg, avisos := revisarConAvisos(repo, "s-1", "git status")
	if codigo != 0 || msg != "" || len(avisos) != 0 {
		t.Fatalf("un comando sin puerta no avisa: %d %q %q", codigo, msg, avisos)
	}
}

func TestPuertasInforme_DestacaLasQueDejaronPasarSinDecidir_FND414(t *testing.T) {
	home, repo := proyectoConPuertas(t, "puertas: {}\n")
	t.Setenv("CLAUDECODE", "")
	if err := os.MkdirAll(filepath.Join(repo, ".git", "qdd-audit-marca"), 0o755); err != nil {
		t.Fatal(err)
	}
	revisarPuertas(repo, "s-1", "git commit -m x")
	_ = home
	var b strings.Builder
	if err := informePuertas(&b, repo, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "1 de 1 decisiones no se pudo tomar y dejó pasar la acción (audit 1)") {
		t.Fatalf("el informe lo destaca:\n%s", b.String())
	}
}

func TestPuertasHook_ElDeGitTambienAvisa_FND414(t *testing.T) {
	_, repo := proyectoConPuertas(t, "puertas: {}\n")
	t.Setenv("CLAUDECODE", "")
	if err := os.MkdirAll(filepath.Join(repo, ".git", "qdd-audit-marca"), 0o755); err != nil {
		t.Fatal(err)
	}
	codigo, msg, aviso := hookConAviso(repo, "pre-commit", "")
	if codigo != 0 || msg != "" || !strings.Contains(aviso, "la puerta audit no pudo decidir") {
		t.Fatalf("el hook deja pasar y lo avisa: %d %q %q", codigo, msg, aviso)
	}
	gitEn(t, repo, "commit", "-q", "--allow-empty", "-m", "x")
	if _, _, aviso := hookConAviso(repo, "commit-msg", filepath.Join(repo, ".git", "COMMIT_EDITMSG")); aviso != "" {
		t.Fatalf("una puerta que decide no avisa: %q", aviso)
	}
}
