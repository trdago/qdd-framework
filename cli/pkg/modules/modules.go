// Package modules gestiona las fichas de módulo de QDD: el "corazón" de cada
// módulo (objetivo operativo, objetivo tecnológico, invariantes y cómo se
// prueba) guardado de forma estándar en .qdd/project/modules/<id>.yaml, para
// que cualquier IA pueda seguir desarrollando el proyecto sin perder su intención.
package modules

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Dir es la carpeta de fichas, relativa a la raíz del proyecto.
const Dir = ".qdd/project/modules"

const (
	EstadoBorrador = "borrador"
	EstadoAprobado = "aprobado"
)

type ObjetivoOperativo struct {
	Problema        string `yaml:"problema"`
	Usuarios        string `yaml:"usuarios,omitempty"`
	CriterioDeExito string `yaml:"criterio_de_exito"`
	CasoReal        string `yaml:"caso_real,omitempty"`
}

type ObjetivoTecnologico struct {
	Arquitectura string   `yaml:"arquitectura"`
	Decisiones   []string `yaml:"decisiones,omitempty"`
	Invariantes  []string `yaml:"invariantes,omitempty"`
	// Contratos de datos (RFC 0032): lo que el módulo escribe o lee fuera del programa, con su forma y su clave.
	Contratos []ContratoDeDatos `yaml:"contratos,omitempty"`
	// Capas (RFC 0033): de adentro hacia afuera; una capa depende solo de las de más adentro.
	Capas []Capa `yaml:"capas,omitempty"`
}

type Pruebas struct {
	Comandos   []string `yaml:"comandos"`
	Goldensets []string `yaml:"goldensets,omitempty"`
}

// Module es una ficha de módulo.
// Implementacion dice qué blueprint implementa un módulo. Sin respuestas, es la implementación de origen y cubre
// todas las opciones que el blueprint ofrece; con respuestas, solo esa variante (qdd blueprint conformance).
type Implementacion struct {
	Blueprint  string            `yaml:"blueprint"`
	Respuestas map[string]string `yaml:"respuestas,omitempty"`
	Fuera      map[string]string `yaml:"fuera,omitempty"` // escenario → por qué no lo cumple este código (lo hace otro)
}

type Module struct {
	ID                  string              `yaml:"id"`
	Nombre              string              `yaml:"nombre"`
	Estado              string              `yaml:"estado"`
	Rutas               []string            `yaml:"rutas"`
	Blueprint           string              `yaml:"blueprint,omitempty"`  // p. ej. "auth@1.2.0", si se generó desde un blueprint
	Implementa          []Implementacion    `yaml:"implementa,omitempty"` // blueprints de los que este módulo es la implementación de origen
	Fuera               map[string]string   `yaml:"fuera,omitempty"`      // del blueprint que aplica: escenario → por qué no lo cumple este código (FND-121)
	ObjetivoOperativo   ObjetivoOperativo   `yaml:"objetivo_operativo"`
	ObjetivoTecnologico ObjetivoTecnologico `yaml:"objetivo_tecnologico"`
	Pruebas             Pruebas             `yaml:"pruebas"`
	ADRs                []string            `yaml:"adrs,omitempty"`
	Findings            []string            `yaml:"findings,omitempty"`
	Mejoras             []Mejora            `yaml:"mejoras,omitempty"` // mejoras medidas (RFC 0034)
	Fuentes             []string            `yaml:"fuentes,omitempty"`
	UltimaRevision      string              `yaml:"ultima_revision,omitempty"`
	RevisadoEnCommit    string              `yaml:"revisado_en_commit,omitempty"`

	File string `yaml:"-"`
}

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// Parse lee una ficha desde YAML.
func Parse(data []byte) (Module, error) {
	var m Module
	if err := yaml.Unmarshal(data, &m); err != nil {
		return Module{}, fmt.Errorf("YAML inválido: %w", err)
	}
	return m, nil
}

// Validate devuelve los problemas de la ficha; vacío significa ficha válida. Exige que cada ruta exista: lo usa qdd audit
// (HEART-01), que corre cuando el código ya tiene que estar.
func (m Module) Validate(root string) []string {
	return append(m.validarCampos(), m.validateRutas(root, true)...)
}

// validarParaGuardar es Validate sin exigir que las rutas existan todavía (FND-340): el método pide la ficha y las
// pruebas antes del código, así que guardar y aprobar aceptan una ruta futura.
func (m Module) validarParaGuardar(root string) []string {
	return append(m.validarCampos(), m.validateRutas(root, false)...)
}

func (m Module) validarCampos() []string {
	var problems []string
	if !idPattern.MatchString(m.ID) {
		problems = append(problems, "id: obligatorio, en minúsculas, solo letras, números, '-' y '_' (p. ej. 'validador-ofertas')")
	}
	if strings.TrimSpace(m.Nombre) == "" {
		problems = append(problems, "nombre: obligatorio")
	}
	if m.Estado != EstadoBorrador && m.Estado != EstadoAprobado {
		problems = append(problems, "estado: debe ser 'borrador' o 'aprobado'")
	}
	if strings.TrimSpace(m.ObjetivoOperativo.Problema) == "" {
		problems = append(problems, "objetivo_operativo.problema: obligatorio (qué problema de negocio u operación resuelve el módulo)")
	}
	if strings.TrimSpace(m.ObjetivoOperativo.CriterioDeExito) == "" {
		problems = append(problems, "objetivo_operativo.criterio_de_exito: obligatorio (cómo se sabe que el módulo cumple)")
	}
	if strings.TrimSpace(m.ObjetivoTecnologico.Arquitectura) == "" {
		problems = append(problems, "objetivo_tecnologico.arquitectura: obligatorio (cómo está construido y por qué)")
	}
	problems = append(problems, problemasDeContratos(m.ObjetivoTecnologico.Contratos)...)
	problems = append(problems, problemasDeCapas(m.ObjetivoTecnologico.Capas)...)
	if len(m.Pruebas.Comandos) == 0 && len(m.Pruebas.Goldensets) == 0 {
		problems = append(problems, "pruebas: declara al menos un comando o un goldenset (cómo se verifica el módulo)")
	}
	return problems
}

// DatosDeQDD son los archivos de .qdd que pertenecen a un módulo del proyecto porque QDD los escribe por él: el estado
// por tareas, que crea 'qdd estado init'. Pueden ser ruta de una ficha aunque estén en .qdd y aunque todavía no
// existan (su comando necesita la ficha para crearlos). Nada más de .qdd es ruta de un módulo (FND-084), salvo las
// carpetas de AreasDeDatos.
var DatosDeQDD = map[string]bool{".qdd/project/estado.yaml": true}

// AreasDeDatos son las carpetas de .qdd donde un blueprint guarda los datos de su módulo: .qdd/project/tutor/, la del
// tutor de ciclo-de-vida-agentico, cuyas invariantes exigen escribir ahí (FND-108). Lo que hay dentro se crea al
// aplicar la receta, así que tampoco tiene que existir antes.
var AreasDeDatos = []string{".qdd/project/tutor/"}

// EsDatoDeQDD dice si una ruta (relativa, con / o \) es un dato de QDD que puede ser ruta de una ficha.
func EsDatoDeQDD(ruta string) bool {
	clean := filepath.ToSlash(filepath.Clean(ruta))
	if DatosDeQDD[clean] {
		return true
	}
	for _, area := range AreasDeDatos {
		if clean+"/" == area || strings.HasPrefix(clean, area) {
			return true
		}
	}
	return false
}

func (m Module) validateRutas(root string, exigirQueExistan bool) []string {
	if len(m.Rutas) == 0 {
		return []string{"rutas: declara al menos una carpeta o archivo del módulo"}
	}
	var problems []string
	for _, r := range m.Rutas {
		clean := filepath.Clean(r)
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			problems = append(problems, fmt.Sprintf("rutas: '%s' debe ser relativa a la raíz del proyecto", r))
			continue
		}
		if !exigirQueExistan || EsDatoDeQDD(clean) {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, clean)); err != nil {
			problems = append(problems, fmt.Sprintf("rutas: '%s' no existe en el proyecto", r))
		}
	}
	return problems
}

// Load lee todas las fichas del proyecto. Devuelve también los errores de
// lectura o parseo (una ficha rota no impide leer las demás).
func Load(root string) ([]Module, []error) {
	files, _ := filepath.Glob(filepath.Join(root, Dir, "*.yaml"))
	sort.Strings(files)
	var mods []Module
	var errs []error
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f, err))
			continue
		}
		m, err := Parse(data)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f, err))
			continue
		}
		m.File = f
		mods = append(mods, m)
	}
	return mods, errs
}

// Save valida y escribe la ficha como BORRADOR: una IA puede proponer o
// actualizar el corazón de un módulo, pero solo un humano lo aprueba
// (qdd modules approve <id>).
func Save(root string, m Module) (string, []string) {
	m.Estado = EstadoBorrador
	m.UltimaRevision = ""
	m.RevisadoEnCommit = ""
	if problems := m.validarParaGuardar(root); len(problems) > 0 {
		return "", problems
	}
	return write(root, m)
}

// TextoAprobada es el aviso de una ficha recién aprobada. Sin commits en el repositorio no hay commit que citar: se
// dice así en vez de dejar «(revisada en )».
func TextoAprobada(m Module) string {
	if m.RevisadoEnCommit == "" {
		return fmt.Sprintf("[+] Ficha '%s' aprobada (sin commit de referencia: el repositorio aún no tiene commits).", m.ID)
	}
	return fmt.Sprintf("[+] Ficha '%s' aprobada (revisada en %s).", m.ID, m.RevisadoEnCommit)
}

// Approve marca la ficha como aprobada y revisada en el commit actual.
func Approve(root, id string) (Module, []string) {
	m, ok := Find(root, id)
	if !ok {
		return Module{}, []string{noEncontrada(root, id)}
	}
	m.Estado = EstadoAprobado
	m.UltimaRevision = time.Now().Format("2006-01-02")
	m.RevisadoEnCommit = headCommit(root)
	if problems := m.validarParaGuardar(root); len(problems) > 0 {
		return Module{}, problems
	}
	if _, problems := write(root, m); len(problems) > 0 {
		return Module{}, problems
	}
	return m, nil
}

// noEncontrada explica por qué no se encontró una ficha: si su archivo existe pero el YAML no se puede leer, dice la
// línea rota en vez de «no existe» (MEJ-130).
func noEncontrada(root, id string) string {
	path := filepath.Join(root, Dir, id+".yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("no existe la ficha '%s' en %s", id, Dir)
	}
	if _, err := Parse(data); err != nil {
		return fmt.Sprintf("la ficha '%s' existe pero %s no se puede leer: %v. Corrígela (un «:» dentro de un texto va entre comillas) y vuelve a intentarlo", id, filepath.Join(Dir, id+".yaml"), err)
	}
	return fmt.Sprintf("no existe la ficha '%s' en %s (el archivo %s.yaml declara otro id)", id, Dir, id)
}

// Find busca una ficha por id.
func Find(root, id string) (Module, bool) {
	mods, _ := Load(root)
	for _, m := range mods {
		if m.ID == id {
			return m, true
		}
	}
	return Module{}, false
}

// conCamposDesconocidos serializa la ficha conservando los campos de la que ya está en disco que este qdd no conoce
// (FND-099): un qdd más viejo, al aprobar o guardar, nunca borra lo que escribió uno más nuevo.
func conCamposDesconocidos(m Module, path string) ([]byte, error) {
	var nueva yaml.Node
	if err := nueva.Encode(m); err != nil {
		return nil, err
	}
	anterior, err := os.ReadFile(path)
	if err != nil {
		return yaml.Marshal(&nueva)
	}
	var vieja yaml.Node
	if yaml.Unmarshal(anterior, &vieja) != nil || len(vieja.Content) == 0 || vieja.Content[0].Kind != yaml.MappingNode {
		return yaml.Marshal(&nueva)
	}
	conocidos := map[string]bool{}
	for i := 0; i+1 < len(nueva.Content); i += 2 {
		conocidos[nueva.Content[i].Value] = true
	}
	campos := vieja.Content[0].Content
	for i := 0; i+1 < len(campos); i += 2 {
		if !conocidos[campos[i].Value] && !campoDeModule(campos[i].Value) {
			nueva.Content = append(nueva.Content, campos[i], campos[i+1])
		}
	}
	return yaml.Marshal(&nueva)
}

// campoDeModule: la clave es de Module (vacía en la ficha nueva, omitempty): no se conserva, se quitó a propósito.
func campoDeModule(clave string) bool {
	t := reflect.TypeOf(Module{})
	for i := 0; i < t.NumField(); i++ {
		if strings.Split(t.Field(i).Tag.Get("yaml"), ",")[0] == clave {
			return true
		}
	}
	return false
}

func write(root string, m Module) (string, []string) {
	dir := filepath.Join(root, Dir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", []string{err.Error()}
	}
	path := filepath.Join(dir, m.ID+".yaml")
	data, err := conCamposDesconocidos(m, path)
	if err != nil {
		return "", []string{err.Error()}
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", []string{err.Error()}
	}
	return path, nil
}

// Covering devuelve las fichas cuyas rutas contienen la ruta dada.
func Covering(mods []Module, path string) []Module {
	p := filepath.ToSlash(filepath.Clean(path))
	var out []Module
	for _, m := range mods {
		if m.covers(p) {
			out = append(out, m)
		}
	}
	return out
}

func (m Module) covers(p string) bool {
	for _, r := range m.Rutas {
		ruta := strings.TrimSuffix(filepath.ToSlash(filepath.Clean(r)), "/")
		if p == ruta || strings.HasPrefix(p, ruta+"/") {
			return true
		}
	}
	return false
}

// Drift cuenta los commits que tocaron las rutas del módulo después de su
// última revisión aprobada. Devuelve -1 si la ficha nunca fue revisada o si
// no se puede calcular (sin git, commit inexistente).
func Drift(root string, m Module) int {
	if m.RevisadoEnCommit == "" {
		return -1
	}
	rutas := rutasDeCodigo(m.Rutas)
	if len(rutas) == 0 {
		return 0
	}
	// FND-381: el commit que trae la aprobación de la ficha (cambia su revisado_en_commit) ya está revisado.
	// FND-410: también una mezcla (su diff contra el primer padre), y con ella lo que trajo su otra rama: ^<mezcla>^2
	// lo saca de la cuenta. Lo de su primer padre no: pudo cambiar después de aprobar.
	porFicha := []string{"--no-patch", "--diff-merges=first-parent", "-G^revisado_en_commit:", m.RevisadoEnCommit + "..HEAD", "--", rutaDeFicha(root, m)}
	aprobados, _ := commitsEn(root, porFicha...)
	mezclas, _ := commitsEn(root, append([]string{"--merges"}, porFicha...)...)
	n := sinRevisarHasta(root, m.RevisadoEnCommit, "HEAD", aprobados, mezclas, rutas)
	if n < 0 {
		return -1
	}
	// FND-404: si el código quedó igual al de un commit que trajo la aprobación, lo que la historia trae además (la
	// mezcla de un PR sobre main, con commits que solo viven en main) no es un cambio: cuenta solo lo que llevó a ese
	// commit.
	for c := range aprobados {
		if n > 0 && mismoCodigo(root, c, rutas) {
			n = min(n, max(0, sinRevisarHasta(root, m.RevisadoEnCommit, c, aprobados, mezclas, rutas)))
		}
	}
	// FND-392: el audit corre antes del commit; lo que falta commitear cuenta, salvo que la ficha se haya aprobado
	// sobre el HEAD actual (entonces ya revisó ese cambio).
	// FND-415: en medio de una mezcla, si el código y la ficha quedaron idénticos a los de la otra rama, lo pendiente es
	// lo que ella trajo y ya aprobó allá.
	if faltaCommitear(root, rutas) && !aprobadaEnHEAD(root, m.RevisadoEnCommit) && !loTrajoLaMezclaEnCurso(root, m, rutas) {
		n++
	}
	return n
}

// loTrajoLaMezclaEnCurso dice si hay una mezcla sin commitear y, en las rutas del módulo y en su ficha, el árbol de
// trabajo es idéntico al de la rama que se mezcla: ningún cambio propio encima, ningún archivo nuevo.
func loTrajoLaMezclaEnCurso(root string, m Module, rutas []string) bool {
	if !igualQue(root, "MERGE_HEAD", rutas) || !igualQue(root, "MERGE_HEAD", []string{rutaDeFicha(root, m)}) {
		return false
	}
	cmd := exec.Command("git", append([]string{"ls-files", "--others", "--exclude-standard", "--"}, rutas...)...)
	cmd.Dir = root
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == ""
}

// igualQue dice si esas rutas en el árbol de trabajo son idénticas a las de ese commit; falso si el commit no existe.
func igualQue(root, commit string, rutas []string) bool {
	cmd := exec.Command("git", append([]string{"diff", "--quiet", commit, "--"}, rutas...)...)
	cmd.Dir = root
	return cmd.Run() == nil
}

// rutasDeCodigo son las rutas de la ficha sin los datos que escribe QDD (FND-399): el estado por tareas cambia en cada
// avance y no es un cambio del módulo. Si una ruta los contiene (una carpeta), quedan excluidos con pathspecs de git.
func rutasDeCodigo(rutas []string) []string {
	var codigo []string
	for _, r := range rutas {
		if !EsDatoDeQDD(r) {
			codigo = append(codigo, r)
		}
	}
	if len(codigo) == 0 {
		return nil
	}
	for dato := range DatosDeQDD {
		codigo = append(codigo, ":(exclude)"+dato)
	}
	for _, area := range AreasDeDatos {
		codigo = append(codigo, ":(exclude)"+area)
	}
	return codigo
}

// sinRevisarHasta cuenta los commits que tocaron esas rutas entre la revisión y hasta, sin los que trajeron la
// aprobación ni lo que trajo la otra rama de una mezcla aprobada. -1 si git no pudo.
func sinRevisarHasta(root, revisado, hasta string, aprobados, mezclas map[string]bool, rutas []string) int {
	rango := []string{revisado + ".." + hasta}
	for c := range mezclas {
		rango = append(rango, "^"+c+"^2")
	}
	cambios, err := commitsEn(root, append(append(rango, "--"), rutas...)...)
	if err != nil {
		return -1
	}
	n := 0
	for c := range cambios {
		if !aprobados[c] {
			n++
		}
	}
	return n
}

// mismoCodigo dice si el código de esas rutas en HEAD es idéntico al de ese commit.
func mismoCodigo(root, commit string, rutas []string) bool {
	cmd := exec.Command("git", append([]string{"diff", "--quiet", commit, "HEAD", "--"}, rutas...)...)
	cmd.Dir = root
	return cmd.Run() == nil
}

func faltaCommitear(root string, rutas []string) bool {
	cmd := exec.Command("git", append([]string{"status", "--porcelain", "--"}, rutas...)...)
	cmd.Dir = root
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

func aprobadaEnHEAD(root, revisado string) bool {
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = root
	out, err := cmd.Output()
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(out)), revisado)
}

// commitsEn son los commits de git log con esos argumentos.
func commitsEn(root string, args ...string) (map[string]bool, error) {
	cmd := exec.Command("git", append([]string{"log", "--format=%H"}, args...)...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	commits := map[string]bool{}
	for _, c := range strings.Fields(string(out)) {
		commits[c] = true
	}
	return commits, nil
}

func rutaDeFicha(root string, m Module) string {
	rel, err := filepath.Rel(root, m.File)
	if err != nil || m.File == "" {
		return filepath.Join(Dir, m.ID+".yaml")
	}
	return rel
}

func headCommit(root string) string {
	cmd := exec.Command("git", "rev-parse", "--short=12", "HEAD")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
