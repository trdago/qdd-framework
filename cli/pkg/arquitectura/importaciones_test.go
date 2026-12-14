package arquitectura

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Rule: Prohibido usar 'else'
// RFC 0033 (la persona, 2026-12-08: «lo mismo para clean architecture y estructura hexagonal»): las dependencias entre
// capas se leen de las importaciones, por principio y no por lenguaje.

func destinos(is []Importacion) []string {
	var out []string
	for _, i := range is {
		out = append(out, i.Destino)
	}
	return out
}

func TestImportaciones_PorLenguaje(t *testing.T) {
	casos := []struct {
		ruta, fuente string
		want         []string
	}{
		{"cobros/dominio/f.go", "package dominio\n\nimport (\n\t\"fmt\"\n\tsql \"database/sql\"\n)\n\nimport \"net/http\"\n", []string{"fmt", "database/sql", "net/http"}},
		{"cobros/dominio/f.py", "import os, json\nfrom sqlalchemy.orm import Session\nfrom . import modelo\n# import requests\n", []string{"os", "json", "sqlalchemy.orm", ".modelo"}},
		{"src/dominio/f.ts", "import { Pool } from 'pg'\nimport type { X } from \"../puertos/x\"\nconst fs = require('fs')\nexport { y } from './y'\n// import 'axios'\n", []string{"pg", "../puertos/x", "fs", "./y"}},
		{"src/Dominio.java", "package a;\nimport java.sql.Connection;\nimport static org.junit.Assert.*;\n", []string{"java.sql.Connection", "org.junit.Assert.*"}},
		{"lib/dominio/f.dart", "import 'package:http/http.dart' as http;\nimport '../puertos/repo.dart';\n", []string{"package:http/http.dart", "../puertos/repo.dart"}},
		{"src/dominio.rs", "use sqlx::PgPool;\nuse crate::puertos::Repo;\n", []string{"sqlx::PgPool", "crate::puertos::Repo"}},
		{"src/Dominio.php", "<?php\nuse Illuminate\\Support\\Facades\\DB;\n", []string{"Illuminate\\Support\\Facades\\DB"}},
		{"README.md", "import os\n", nil},
	}
	for _, c := range casos {
		if got := destinos(Importaciones(c.ruta, c.fuente)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %q want %q", c.ruta, got, c.want)
		}
	}
	if l := Importaciones("a.py", "\n\nimport requests\n")[0].Linea; l != 3 {
		t.Errorf("la línea es la de la importación: %d", l)
	}
}

// CERT-032 solo conocía database/sql, net/http, gorm y echo, y solo en Go: ARQ-02 conoce la infraestructura de cada
// lenguaje (base de datos, HTTP, ORM, colas, disco y entorno).
func TestEsInfraestructura_PorLenguaje(t *testing.T) {
	si := map[string]string{
		"a.go": "database/sql", "b.go": "github.com/jackc/pgx/v5", "c.go": "os",
		"a.py": "sqlalchemy.orm", "b.py": "requests", "c.py": "django.db", "d.py": "boto3",
		"a.ts": "pg", "b.ts": "axios", "c.ts": "@prisma/client", "d.ts": "fs", "e.ts": "node:fs/promises", "f.ts": "express",
		"A.java": "java.sql.Connection", "B.java": "org.springframework.web.bind.annotation.GetMapping", "C.kt": "javax.persistence.Entity",
		"a.dart": "package:http/http.dart", "b.dart": "package:sqflite/sqflite.dart", "c.dart": "dart:io",
		"a.rs": "sqlx::PgPool", "b.rs": "reqwest::Client", "c.rs": "std::fs",
		"A.php": "Illuminate\\Support\\Facades\\DB", "B.php": "PDO",
	}
	for ruta, destino := range si {
		if !EsInfraestructura(ruta, destino) {
			t.Errorf("%s: %q es infraestructura", ruta, destino)
		}
	}
	no := map[string]string{"a.go": "fmt", "b.go": "github.com/x/cobros/dominio", "a.py": "dataclasses", "b.py": "requestsx", "a.ts": "../puertos/x", "b.ts": "pgx-helper", "A.java": "java.util.List", "a.dart": "package:meta/meta.dart", "a.rs": "std::collections::HashMap"}
	for ruta, destino := range no {
		if EsInfraestructura(ruta, destino) {
			t.Errorf("%s: %q no es infraestructura", ruta, destino)
		}
	}
}

func TestInfraestructura_LaListaSeLee(t *testing.T) {
	for _, l := range []string{"go", "python", "js", "java", "dart", "rust", "php"} {
		if len(infraestructura[l].Entradas) == 0 || infraestructura[l].Sep == "" {
			t.Errorf("infraestructura.yaml no trae %s", l)
		}
	}
}

func TestResolver_LoDelProyectoYNoLasLibrerias(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/x/tienda\n\ngo 1.22\n"), 0o644)
	os.WriteFile(filepath.Join(root, "pubspec.yaml"), []byte("name: tienda\n"), 0o644)
	casos := []struct{ archivo, destino, want string }{
		{"cobros/dominio/f.py", "cobros.adaptadores.db", "cobros/adaptadores/db"},
		{"cobros/dominio/f.py", ".modelo", "cobros/dominio/modelo"},
		{"cobros/dominio/f.py", "..adaptadores", "cobros/adaptadores"},
		{"src/dominio/f.ts", "../adaptadores/db", "src/adaptadores/db"},
		{"internal/dominio/f.go", "github.com/x/tienda/internal/adaptadores", "internal/adaptadores"},
		{"lib/dominio/f.dart", "package:tienda/adaptadores/db.dart", "lib/adaptadores/db.dart"},
		{"src/dominio.rs", "crate::adaptadores::Db", "src/adaptadores/Db"},
	}
	for _, c := range casos {
		if got, ok := Resolver(root, c.archivo, c.destino); !ok || got != c.want {
			t.Errorf("%s importa %s: got %q %v, want %q", c.archivo, c.destino, got, ok, c.want)
		}
	}
	for _, c := range [][2]string{{"src/f.ts", "pg"}, {"internal/f.go", "database/sql"}, {"lib/f.dart", "package:http/http.dart"}, {"src/f.ts", "../../../fuera"}} {
		if got, ok := Resolver(root, c[0], c[1]); ok {
			t.Errorf("%s importa %s: es de afuera, no %q", c[0], c[1], got)
		}
	}
}

// FND-395: en Go, syscall y golang.org/x/sys tocan el sistema operativo (procesos, archivos, señales) y no estaban en
// la lista: un archivo de dominio podía usarlos sin que ARQ-02 lo frenara.
func TestEsInfraestructura_GoConElSistemaOperativo_FND395(t *testing.T) {
	for _, destino := range []string{"syscall", "golang.org/x/sys/windows", "golang.org/x/sys/unix"} {
		if !EsInfraestructura("pkg/x/vivo.go", destino) {
			t.Errorf("%s toca el sistema operativo: es infraestructura", destino)
		}
	}
	if EsInfraestructura("pkg/x/vivo.go", "golang.org/x/sync/errgroup") {
		t.Error("golang.org/x/sync no toca el sistema operativo")
	}
}

// contrato: cobertura-auditoria#266696bc
// FND-401: en Python, pathlib, tempfile y glob leen y escriben el disco y no estaban en la lista: un modelo de dominio
// que se guardaba solo con Path(...).write_text pasaba ARQ-02 (lo vio la tanda de capas del RFC 0033, 2026-12-14).
func TestEsInfraestructura_PythonConElDisco_FND401(t *testing.T) {
	for _, destino := range []string{"pathlib", "tempfile", "glob"} {
		if !EsInfraestructura("cobros/modelo.py", destino) {
			t.Errorf("%s toca el disco: es infraestructura", destino)
		}
	}
	if EsInfraestructura("cobros/modelo.py", "globals") {
		t.Error("globals no es glob")
	}
}
