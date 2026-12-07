package audit

import (
	"os"
	"path/filepath"
	"testing"
)

// Rule: Prohibido usar 'else'
// MEJ-118 (encuesta a las consolas, 2026-11-28): CERT-021 marcó un método de dominio Query(after time.Time) como
// consulta sin contexto: no tocaba red ni base y hubo que renombrarlo a Search. Sin tipos, la evidencia de que una
// llamada va a la base es que el paquete importa una biblioteca de base de datos.

// contrato: reglas-go#eac91429
func TestCert021_UnQueryDeDominioEnUnPaqueteSinBaseNoSeMarca_MEJ118(t *testing.T) {
	for _, cuerpo := range []string{
		`eventos := repo.Query(after)`,
		`_ = agenda.Exec(tarea)`,
		`r := indice.QueryRow(clave)`,
	} {
		if n := lineasCert021Con(t, `import "time"`, cuerpo); n != 0 {
			t.Errorf("%q en un paquete sin biblioteca de base no es una consulta y se marcó %d veces", cuerpo, n)
		}
	}
}

// contrato: reglas-go#d80d6f33
func TestCert021_ConUnaBibliotecaDeBaseSeSigueMarcando_MEJ118(t *testing.T) {
	for _, importa := range []string{`import "database/sql"`, `import "github.com/jmoiron/sqlx"`, `import "gorm.io/gorm"`} {
		if n := lineasCert021Con(t, importa, `filas, err := db.Query("select 1")`); n != 1 {
			t.Errorf("con %s, db.Query sin contexto se marca: %d", importa, n)
		}
	}
}

// La importación puede estar en otro archivo del mismo paquete: el repositorio declara el *sql.DB en uno y consulta
// en otro.
// contrato: reglas-go#d80d6f33
func TestCert021_LaBibliotecaEnOtroArchivoDelPaqueteCuenta_MEJ118(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "repo.go"), []byte("package p\n\nimport \"database/sql\"\n\ntype Repo struct{ db *sql.DB }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "consultas.go"), []byte("package p\n\nfunc (r Repo) f() {\n\tr.db.Query(\"select 1\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, v := range RunBeyondLimitsCheck(dir) {
		if v.RuleID == "CERT-021-CHAOS-TOLERANCE" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("la consulta del paquete que importa database/sql en otro archivo se marca: %d", n)
	}
}

// pgx pide el contexto como primer argumento: conn.Query(ctx, sql) ya lo lleva.
// contrato: reglas-go#d80d6f33
func TestCert021_UnaConsultaQueYaRecibeElContextoNoSeMarca_MEJ118(t *testing.T) {
	for _, cuerpo := range []string{
		`filas, err := conn.Query(ctx, "select 1")`,
		`fila := pool.QueryRow(context.Background(), "select 1")`,
		`_, err := tx.Exec(r.Context(), "delete from t")`,
	} {
		if n := lineasCert021Con(t, "import (\n\t\"context\"\n\t\"github.com/jackc/pgx/v5\"\n)", cuerpo); n != 0 {
			t.Errorf("%q ya recibe el contexto y se marcó %d veces", cuerpo, n)
		}
	}
}
