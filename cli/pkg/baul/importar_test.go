package baul

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

// Rule: Prohibido usar 'else'
// Auto-baúl (propuesta del 2026-11-13; el modo goal eligió las opciones recomendadas el 2026-11-26): qdd baul importar
// pasa los .env del proyecto al baúl, cada variable con su dirección estándar. El plan dice solo nombres y direcciones;
// el .env queda intacto y un .env sin sufijo es dev.

const (
	tokenGitHub = "ghp_VALOR-DE-PRUEBA-1234567890"
	claveBase   = "clave-de-la-base-987654"
	claveProd   = "sk_live_VALOR-PROD-555555"
)

func envDePrueba(t *testing.T, root string) {
	t.Helper()
	archivos := map[string]string{
		".env": "# comentario\nPORT=3000\nNODE_ENV=development\nGITHUB_TOKEN=" + tokenGitHub + "\nVACIA_TOKEN=\n" +
			"DATABASE_URL=postgres://app_user:" + claveBase + "@db.ejemplo.cl:5432/app\n",
		".env.production": "export STRIPE_SECRET_KEY=\"" + claveProd + "\" # la de producción\n",
		".env.example":    "GITHUB_TOKEN=pon-aqui-tu-token\n",
		".env.raro":       "OTRO_TOKEN=valor-de-un-ambiente-raro\n",
	}
	for nombre, texto := range archivos {
		if err := os.WriteFile(filepath.Join(root, nombre), []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func importeDe(t *testing.T, plan []Importe, archivo, variable string) Importe {
	t.Helper()
	for _, i := range plan {
		if i.Archivo == archivo && i.Variable == variable {
			return i
		}
	}
	t.Fatalf("el plan no tiene %s de %s: %+v", variable, archivo, plan)
	return Importe{}
}

// contrato: baul#46369f54
func TestImportar_ElPlanDaDireccionYTipoSinValores(t *testing.T) {
	root := entorno(t)
	envDePrueba(t, root)
	plan, err := PlanDeImportar(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	proyecto := filepath.Base(root)
	servicio := strings.ToLower(proyecto)
	gh := importeDe(t, plan, ".env", "GITHUB_TOKEN")
	if gh.Tipo != "github" || gh.Direccion != "dev/github.com/"+servicio+"/token/github-token" || gh.Estado != ImporteNuevo {
		t.Errorf("GITHUB_TOKEN de un .env sin sufijo es dev y de github: %+v", gh)
	}
	db := importeDe(t, plan, ".env", "DATABASE_URL")
	if db.Tipo != "otro" || db.Direccion != "dev/db.ejemplo.cl:5432/"+servicio+"/postgres/app_user" {
		t.Errorf("una URL con clave da su servidor, su clase y su usuario: %+v", db)
	}
	st := importeDe(t, plan, ".env.production", "STRIPE_SECRET_KEY")
	if st.Direccion != "prod/stripe.com/"+servicio+"/secret/stripe-secret-key" {
		t.Errorf(".env.production es prod y STRIPE_ va a stripe.com: %+v", st)
	}
	raro := importeDe(t, plan, ".env.raro", "OTRO_TOKEN")
	if raro.Estado != ImporteSeSalta || !strings.Contains(raro.Motivo, "ambiente") {
		t.Errorf("un sufijo que no es un ambiente se salta y dice por qué: %+v", raro)
	}
	for _, i := range plan {
		if i.Archivo == ".env.example" || i.Variable == "PORT" || i.Variable == "NODE_ENV" || i.Variable == "VACIA_TOKEN" {
			t.Errorf("ni los de ejemplo, ni lo que no es secreto, ni lo vacío entran al plan: %+v", i)
		}
	}
	texto := fmt.Sprintf("%+v", plan)
	for _, v := range []string{tokenGitHub, claveBase, claveProd} {
		if strings.Contains(texto, v) {
			t.Fatalf("el plan nunca lleva un valor: %s", texto)
		}
	}
}

// contrato: baul#cf8fd0a0
func TestImportar_GuardaEnElLlaveroDejaElEnvIgualYNoDuplica(t *testing.T) {
	root := entorno(t)
	latir(t)
	envDePrueba(t, root)
	antes, _ := os.ReadFile(filepath.Join(root, ".env"))
	plan, err := PlanDeImportar(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	n, err := Importar(root, plan, EnLlavero, ahora)
	if err != nil || n != 3 {
		t.Fatalf("importa los 3 nuevos: %d %v", n, err)
	}
	despues, _ := os.ReadFile(filepath.Join(root, ".env"))
	if string(antes) != string(despues) {
		t.Fatal("el .env queda intacto")
	}
	gh := importeDe(t, plan, ".env", "GITHUB_TOKEN")
	e, err := Buscar(gh.Nombre)
	if err != nil || e.Variable != "GITHUB_TOKEN" || e.Direccion != gh.Direccion || e.Ambiente != "dev" {
		t.Fatalf("la entrada guarda la variable original y su dirección: %+v %v", e, err)
	}
	valor, err := keyring.Get(servicioLlavero, gh.Nombre)
	if err != nil || valor != tokenGitHub {
		t.Fatalf("el valor va del archivo al llavero: %v", err)
	}
	st := importeDe(t, plan, ".env.production", "STRIPE_SECRET_KEY")
	if valor, _ := keyring.Get(servicioLlavero, st.Nombre); valor != claveProd {
		t.Fatal("un valor entre comillas y con comentario se guarda sin ellos")
	}
	otra, err := PlanDeImportar(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range otra {
		if i.Estado == ImporteNuevo {
			t.Errorf("lo que ya está en el baúl no se vuelve a importar: %+v", i)
		}
	}
	if n, _ := Importar(root, otra, EnLlavero, ahora); n != 0 {
		t.Fatalf("importar de nuevo no duplica: %d", n)
	}
}

func TestImportar_SoloLosArchivosNombrados(t *testing.T) {
	root := entorno(t)
	envDePrueba(t, root)
	plan, err := PlanDeImportar(root, []string{".env.production"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan) != 1 || plan[0].Variable != "STRIPE_SECRET_KEY" {
		t.Fatalf("con archivos nombrados, solo esos: %+v", plan)
	}
	if _, err := PlanDeImportar(root, []string{"../fuera.env"}); err == nil {
		t.Fatal("un archivo fuera del proyecto se rechaza")
	}
}
