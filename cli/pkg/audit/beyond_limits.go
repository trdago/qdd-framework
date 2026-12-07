package audit

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// RunBeyondLimitsCheck evalúa el cumplimiento de certificaciones nivel 4 (NASA/Netflix-Grade)
func RunBeyondLimitsCheck(cwd string) []Violation {
	var violations []Violation
	fset := token.NewFileSet()
	conBase := map[string]bool{}

	walkProject(cwd, func(path string, d os.DirEntry, err error) error {
		if shouldSkipBeyondLimitsPath(path, d, err) {
			return nil
		}

		node, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil
		}

		dir := filepath.Dir(path)
		usa, visto := conBase[dir]
		if !visto {
			usa = paqueteUsaBase(dir)
			conBase[dir] = usa
		}
		checkBeyondLimitsNode(path, node, fset, usa, &violations)
		return nil
	})

	return violations
}

func shouldSkipBeyondLimitsPath(path string, d os.DirEntry, err error) bool {
	if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
		return true
	}
	return strings.Contains(path, "node_modules") || strings.Contains(path, ".git")
}

func checkBeyondLimitsNode(path string, node *ast.File, fset *token.FileSet, usaBase bool, violations *[]Violation) {
	ast.Inspect(node, func(n ast.Node) bool {
		callExpr, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		checkPanicUsage(path, callExpr, fset, violations)
		if usaBase {
			checkContextlessDBQuery(path, callExpr, fset, violations)
		}

		return true
	})
}

func checkPanicUsage(path string, callExpr *ast.CallExpr, fset *token.FileSet, violations *[]Violation) {
	ident, ok := callExpr.Fun.(*ast.Ident)
	if !ok {
		return
	}

	if ident.Name == "panic" {
		pos := fset.Position(ident.Pos())
		*violations = append(*violations, Violation{
			Category:    "RELIABILITY",
			RuleID:      "CERT-020-ZERO-PANIC",
			Description: "NASA-Grade: Uso de panic() está estrictamente prohibido. Maneje el error matemáticamente (Graceful Degradation).",
			File:        path,
			Line:        pos.Line,
		})
	}
}

func checkContextlessDBQuery(path string, callExpr *ast.CallExpr, fset *token.FileSet, violations *[]Violation) {
	selExpr, ok := callExpr.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}

	method := selExpr.Sel.Name
	// Query() sin argumentos lee la query string de una URL (net/url); una consulta a la base lleva su SQL (FND-134).
	if method == "Query" && len(callExpr.Args) == 0 {
		return
	}
	// pgx y similares piden el contexto como primer argumento: ya lo lleva (MEJ-118).
	if len(callExpr.Args) > 0 && esContexto(callExpr.Args[0]) {
		return
	}
	if method == "Query" || method == "QueryRow" || method == "Exec" {
		pos := fset.Position(selExpr.Pos())
		*violations = append(*violations, Violation{
			Category:    "SECURITY",
			RuleID:      "CERT-021-CHAOS-TOLERANCE",
			Description: "Netflix-Grade: " + method + " sin Context detectado. Vulnerable a saturación de red. Use " + method + "Context.",
			File:        path,
			Line:        pos.Line,
		})
	}
}

// bibliotecasDeBase son los prefijos de importación que hacen consultas a una base. Sin tipos, que el paquete importe
// una es la evidencia de que su Query, QueryRow o Exec va a la base; sin ninguna, el método es de dominio (MEJ-118).
var bibliotecasDeBase = []string{
	"database/sql", "github.com/jmoiron/sqlx", "github.com/jackc/pgx", "github.com/lib/pq", "gorm.io/gorm",
	"github.com/jinzhu/gorm", "github.com/uptrace/bun", "github.com/go-pg/pg", "github.com/go-sql-driver/mysql",
	"github.com/mattn/go-sqlite3", "modernc.org/sqlite", "entgo.io/ent", "xorm.io/xorm",
}

// paqueteUsaBase: algún .go de la carpeta (el paquete, con sus pruebas) importa una biblioteca de base de datos.
func paqueteUsaBase(dir string) bool {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return true
	}
	fset := token.NewFileSet()
	for _, e := range entradas {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, parser.ImportsOnly)
		if err != nil {
			continue
		}
		if importaBase(f) {
			return true
		}
	}
	return false
}

func importaBase(f *ast.File) bool {
	for _, imp := range f.Imports {
		ruta, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		for _, b := range bibliotecasDeBase {
			if ruta == b || strings.HasPrefix(ruta, b+"/") {
				return true
			}
		}
	}
	return false
}

// esContexto reconoce un contexto por su forma: ctx (o algo que termina en ctx o Ctx), context.X() o x.Context().
func esContexto(arg ast.Expr) bool {
	if id, ok := arg.(*ast.Ident); ok {
		nombre := strings.ToLower(id.Name)
		return nombre == "ctx" || strings.HasSuffix(nombre, "ctx")
	}
	llamada, ok := arg.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := llamada.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if paquete, ok := sel.X.(*ast.Ident); ok && paquete.Name == "context" {
		return true
	}
	return sel.Sel.Name == "Context"
}
