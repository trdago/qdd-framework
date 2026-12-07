package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qdd-framework/qdd/pkg/blueprints"
)

// Rule: Prohibido usar 'else'
// MEJ-115 (encuesta a las consolas, 2026-11-28): «qdd blueprint certify» corrido desde la carpeta del aporte paraba en
// «[🛑 GATEKEEPER] Este proyecto aún no usa QDD». La carpeta del aporte vive fuera de todo proyecto y certify con una
// carpeta no necesita ninguno: corre ahí. Con un id, que sí necesita el proyecto, el gatekeeper dice cómo seguir.
func TestGatekeeper_CertifyConLaCarpetaDelAporteNoPideProyecto_MEJ115(t *testing.T) {
	aporte := t.TempDir()
	if err := os.WriteFile(filepath.Join(aporte, blueprints.ManifestName), []byte("id: whatsapp-web\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !sinProyectoQueExigir(blueprintCertifyCmd, []string{aporte}) {
		t.Fatal("certify con la carpeta de un aporte corre fuera del proyecto")
	}
	if sinProyectoQueExigir(blueprintCertifyCmd, []string{"whatsapp-web"}) {
		t.Fatal("certify con un id busca el aporte desde el proyecto: el gatekeeper sigue")
	}
	if sinProyectoQueExigir(blueprintCertifyCmd, []string{t.TempDir()}) {
		t.Fatal("una carpeta sin blueprint no es un aporte")
	}
	if sinProyectoQueExigir(auditCmd, []string{aporte}) {
		t.Fatal("solo certify se libera")
	}
	pista := pistaDelGatekeeper(blueprintCertifyCmd)
	if !strings.Contains(pista, "desde el proyecto") || !strings.Contains(pista, "qdd blueprint certify <carpeta>") {
		t.Fatalf("con un id, el gatekeeper dice cómo seguir: %q", pista)
	}
	if pistaDelGatekeeper(auditCmd) != "" {
		t.Fatal("los demás comandos siguen con el mensaje de siempre")
	}
}
