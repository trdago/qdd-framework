package cmd

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Rule: Prohibido usar 'else'

// FND-338 (auditoría de las consolas, 2026-12-04): cada qdd doctor, también sin --fix, dejaba un report_*.md nuevo sin
// seguimiento en .qdd/project/evidence/doctor/ (136 en qdd, varios en otros dos proyectos). Nadie los lee, ensucian
// git status y cambian la huella del último audit. El reporte va fuera del proyecto, a <QDD_HOME>/doctor/<proyecto>/, y se
// guardan los últimos.
func TestDoctor_ElReporteQuedaFueraDelProyecto_FND338(t *testing.T) {
	home := t.TempDir()
	t.Setenv("QDD_HOME", home)
	proyecto := t.TempDir()
	gitEn(t, proyecto, "init", "-q")

	c := &Checklist{Groups: []*CheckGroup{{Name: "Uno", Items: []*CheckItem{{Name: "algo", Success: true}}}}}
	generateReport(proyecto, c)

	if _, err := os.Stat(filepath.Join(proyecto, ".qdd", "project", "evidence", "doctor")); !os.IsNotExist(err) {
		t.Fatalf("doctor escribió en el proyecto: %v", err)
	}
	reportes, _ := filepath.Glob(filepath.Join(home, "doctor", "*", "report_*.md"))
	if len(reportes) != 1 {
		t.Fatalf("el reporte va a QDD_HOME/doctor/<proyecto>: %v", reportes)
	}
}

func TestDoctor_GuardaSoloLosUltimosReportes_FND338(t *testing.T) {
	home := t.TempDir()
	t.Setenv("QDD_HOME", home)
	proyecto := t.TempDir()
	gitEn(t, proyecto, "init", "-q")
	carpeta := carpetaReportesDoctor(proyecto)
	if err := os.MkdirAll(carpeta, 0o700); err != nil {
		t.Fatal(err)
	}
	viejo := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < reportesDoctor+5; i++ {
		ruta := filepath.Join(carpeta, viejo.Add(time.Duration(i)*time.Minute).Format("report_2006-01-02_15-04-05.md"))
		if err := os.WriteFile(ruta, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	generateReport(proyecto, &Checklist{})

	reportes, _ := filepath.Glob(filepath.Join(carpeta, "report_*.md"))
	if len(reportes) != reportesDoctor {
		t.Fatalf("quedan %d reportes, se guardan los últimos %d", len(reportes), reportesDoctor)
	}
	if _, err := os.Stat(filepath.Join(carpeta, viejo.Format("report_2006-01-02_15-04-05.md"))); !os.IsNotExist(err) {
		t.Fatal("el más viejo se borra primero")
	}
}
