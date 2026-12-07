package cmd

import (
	"os"
	"testing"
)

// qdd audit --cambios-desde <rama> es lo que corre el CI de un PR: solo las suites de lo que cambió, más lo estructural.
func TestAudit_CambiosDesdePasaLaBaseAlMotor(t *testing.T) {
	t.Setenv("QDD_CAMBIOS_DESDE", "")
	f := auditCmd.Flags().Lookup("cambios-desde")
	if f == nil {
		t.Fatal("qdd audit no tiene --cambios-desde")
	}
	t.Cleanup(func() { f.Changed = false; f.Value.Set("") })
	if err := auditCmd.Flags().Set("cambios-desde", "origin/main"); err != nil {
		t.Fatal(err)
	}
	pedirCambiosDesde(auditCmd)
	if got := os.Getenv("QDD_CAMBIOS_DESDE"); got != "origin/main" {
		t.Fatalf("el motor recibe la base por QDD_CAMBIOS_DESDE: %q", got)
	}
}
