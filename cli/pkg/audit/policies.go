package audit

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type QDDPolicies struct {
	OWASP          bool `yaml:"owasp" json:"owasp"`
	CleanCode      bool `yaml:"clean_code" json:"clean_code"`
	ZeroElse       bool `yaml:"zero_else" json:"zero_else"`
	BeyondLimits   bool `yaml:"beyond_limits" json:"beyond_limits"`
	Traceability   bool `yaml:"traceability" json:"traceability"`
	Enterprise     bool `yaml:"enterprise" json:"enterprise"`
	AIGovernance   bool `yaml:"ai_governance" json:"ai_governance"`
	DataUniqueness bool `yaml:"data_uniqueness" json:"data_uniqueness"`
	AllowExecution bool `yaml:"allow_execution" json:"allow_execution"`
	// DeployGate es un puntero para que los policies.yaml anteriores (sin la
	// clave) la tengan ACTIVA: no desplegar sin pruebas es la regla base.
	DeployGate *bool `yaml:"deploy_gate,omitempty" json:"deploy_gate,omitempty"`
	// Versioning (SemVer de releases) también es puntero: activa por defecto,
	// se desactiva con 'versioning: false'.
	Versioning *bool `yaml:"versioning,omitempty" json:"versioning,omitempty"`
	// ContratosDeDatos (RFC 0032) hace bloquear DATA-03: lo que escribe o lee datos tiene su contrato en la ficha.
	// Puntero: encendida aunque policies.yaml no la nombre; se apaga con 'contratos_de_datos: false'. La persona,
	// 2026-12-08: lo que QDD define como calidad puede ser opcional, pero viene activado por defecto.
	ContratosDeDatos *bool `yaml:"contratos_de_datos,omitempty" json:"contratos_de_datos,omitempty"`
	// MejoraMedida (RFC 0034) hace frenar MED-01 y MED-02: el código cambiado en una ficha aprobada dice si fue
	// funcionalidad nueva o una mejora, y la mejora viene medida. Puntero: encendida aunque no se nombre. La persona
	// eligió «Por ficha, frena sin medir», 2026-12-12.
	MejoraMedida *bool `yaml:"mejora_medida,omitempty" json:"mejora_medida,omitempty"`
	// PromesasAprobadas hace que cambiar lo que espera una prueba que cita un invariante de una ficha aprobada frene
	// hasta que la persona lo apruebe (HEART-07). Puntero: encendida aunque no se nombre; con false queda el aviso
	// HEART-06. La persona eligió «Frena y tú apruebas», 2026-12-12 (RFC 0030, parte 2 con fichas).
	PromesasAprobadas *bool `yaml:"promesas_aprobadas,omitempty" json:"promesas_aprobadas,omitempty"`
	// ArquitecturaLimpia (RFC 0033) hace bloquear ARQ-01, ARQ-02 y ARQ-03. Puntero: encendida aunque no se nombre.
	ArquitecturaLimpia *bool `yaml:"arquitectura_limpia,omitempty" json:"arquitectura_limpia,omitempty"`
	// ModuleHeart exige ficha vigente para cada zona de código (HEART-02, HEART-03). Encendida aunque no se nombre
	// (segundo paso, ver politicasDeCalidad); se apaga con module_heart: false. LoadPolicies la calcula desde
	// ModuleHeartEscrita y no se guarda: como clave propia, guardar las políticas la escribía en true aunque no se
	// nombrara y perdía un false escrito (FND-405).
	ModuleHeart bool `yaml:"-" json:"-"`
	// ModuleHeartEscrita es lo que policies.yaml dice de module_heart: nil si no la nombra.
	ModuleHeartEscrita *bool `yaml:"module_heart,omitempty" json:"module_heart,omitempty"`
	// UsoMinimoHoras (VER-05): horas de uso real medido que necesita una minor o una major antes de salir como
	// latest. 0 (o sin la clave) no lo exige.
	UsoMinimoHoras float64 `yaml:"uso_minimo_horas,omitempty" json:"uso_minimo_horas,omitempty"`
	// Adopcion "gradual" convierte las reglas de madurez en recomendaciones.
	// Vacío (proyectos anteriores) = estricto.
	Adopcion string `yaml:"adopcion,omitempty" json:"adopcion,omitempty"`
	// Puertas activa las puertas de QDD (ficha puertas); sin la clave, el proyecto no las tiene. Está aquí para que
	// guardar las políticas no las borre (FND-243).
	Puertas *PoliticaPuertas `yaml:"puertas,omitempty" json:"puertas,omitempty"`
	// GoSinPruebas "bloquea" hace que un módulo Go sin ningún _test.go no pase el gate (FND-309). qdd init lo pone en
	// los proyectos nuevos; sin la clave (los que ya usaban QDD) solo se avisa.
	GoSinPruebas string `yaml:"go_sin_pruebas,omitempty" json:"go_sin_pruebas,omitempty"`
}

// GoSinPruebasBloquea es el valor de go_sin_pruebas con que qdd init deja a los proyectos nuevos.
const GoSinPruebasBloquea = "bloquea"

// PoliticaPuertas: publicar "ia" deja publicar a la IA; vacío o "pedido", va como pedido de la persona.
type PoliticaPuertas struct {
	Publicar string `yaml:"publicar,omitempty" json:"publicar,omitempty"`
}

// DeployGateEnabled indica si se auditan los pipelines de despliegue.
func (p QDDPolicies) DeployGateEnabled() bool {
	return p.DeployGate == nil || *p.DeployGate
}

// VersioningEnabled indica si se audita el versionamiento semántico.
func (p QDDPolicies) VersioningEnabled() bool {
	return p.Versioning == nil || *p.Versioning
}

// ContratosDeDatosEnabled indica si un contrato de datos sin anotar bloquea (DATA-03).
func (p QDDPolicies) ContratosDeDatosEnabled() bool {
	return p.ContratosDeDatos == nil || *p.ContratosDeDatos
}

// MejoraMedidaEnabled indica si MED-01 y MED-02 frenan (RFC 0034).
func (p QDDPolicies) MejoraMedidaEnabled() bool {
	return p.MejoraMedida == nil || *p.MejoraMedida
}

// PromesasAprobadasEnabled indica si cambiar la prueba de una promesa aprobada espera a la persona (HEART-07).
func (p QDDPolicies) PromesasAprobadasEnabled() bool {
	return p.PromesasAprobadas == nil || *p.PromesasAprobadas
}

// ArquitecturaLimpiaEnabled indica si las reglas de capas bloquean (RFC 0033).
func (p QDDPolicies) ArquitecturaLimpiaEnabled() bool {
	return p.ArquitecturaLimpia == nil || *p.ArquitecturaLimpia
}

// DefaultPolicies returns the default strict QDD configuration
func DefaultPolicies() QDDPolicies {
	return QDDPolicies{
		OWASP:          true,
		CleanCode:      true,
		ZeroElse:       true,
		BeyondLimits:   true,
		Traceability:   true,
		Enterprise:     true,
		AIGovernance:   true,
		DataUniqueness: true,
		ModuleHeart:    true,
		AllowExecution: true,
	}
}

// LoadPolicies loads the policies from .qdd/policies.yaml, or returns default if not found
func LoadPolicies(cwd string) QDDPolicies {
	policiesPath := filepath.Join(cwd, ".qdd", "policies.yaml")
	data, err := os.ReadFile(policiesPath)
	if err != nil {
		return DefaultPolicies()
	}

	// Lo que el archivo no nombra queda como en DefaultPolicies: la calidad, encendida (la persona, 2026-12-08: «lo que
	// QDD define como calidad puede ser opcional, pero por defecto tiene que venir activado»). Permitir ejecutar
	// comandos es un permiso, no calidad: sin nombrarlo queda apagado.
	p := DefaultPolicies()
	p.AllowExecution = false
	err = yaml.Unmarshal(data, &p)
	if err != nil {
		return DefaultPolicies()
	}
	p.ModuleHeart = p.ModuleHeartEnabled()
	return p
}

// ClavesNombradas son las claves que escribe policies.yaml; sin archivo, o si no se puede leer, ninguna. En adopción
// gradual, lo que trae una política encendida sin nombrarla se recomienda (FND-386).
func ClavesNombradas(cwd string) map[string]bool {
	data, err := os.ReadFile(filepath.Join(cwd, ".qdd", "policies.yaml"))
	if err != nil {
		return nil
	}
	var claves map[string]any
	if yaml.Unmarshal(data, &claves) != nil {
		return nil
	}
	out := map[string]bool{}
	for k := range claves {
		out[k] = true
	}
	return out
}

// politicasDeCalidad son las claves booleanas que se encienden sin nombrarlas. deploy_gate, versioning y
// contratos_de_datos ya lo estaban (punteros), así que no cambian. arquitectura_limpia también es puntero, pero va en
// la lista: sus reglas son nuevas y empiezan a bloquear, así que doctor avisa que está encendida y cómo apagarla.
// module_heart entró en el segundo paso (la persona eligió dos pasos, 2026-12-08): primero se arregló que aprobar antes
// del commit dejaba la ficha atrasada (FND-381) y se pusieron al día las fichas de QDD, con ficha para cada zona.
// mejora_medida (RFC 0034, 2026-12-12) es puntero y nueva: empieza a frenar, así que doctor también la avisa.
// promesas_aprobadas (HEART-07, 2026-12-12) es puntero y nueva: empieza a frenar, así que doctor también la avisa.
var politicasDeCalidad = []string{"ai_governance", "arquitectura_limpia", "beyond_limits", "clean_code", "data_uniqueness", "enterprise", "mejora_medida", "module_heart", "owasp", "promesas_aprobadas", "traceability", "zero_else"}

// CalidadSinNombrar son las políticas de calidad que policies.yaml no nombra, en orden: quedan encendidas, y qdd doctor
// lo avisa con cómo apagarlas. Sin archivo, o si no se puede leer, nada.
func CalidadSinNombrar(cwd string) []string {
	claves := ClavesNombradas(cwd)
	if claves == nil {
		return nil
	}
	// FND-405: en adopción gradual, las políticas que solo recomiendan mientras no se nombran no se escriben: en true
	// exigirían (FND-386), y la primera auditoría de un proyecto recién iniciado se frenaba por «zona sin ficha».
	gradual := LoadPolicies(cwd).Adopcion == AdopcionGradual
	var out []string
	for _, k := range politicasDeCalidad {
		if claves[k] {
			continue
		}
		if gradual && SoloRecomiendaSinNombrar(k) {
			continue
		}
		out = append(out, k)
	}
	return out
}

// SavePolicies saves the given policies to .qdd/policies.yaml
func SavePolicies(cwd string, p QDDPolicies) error {
	qddDir := filepath.Join(cwd, ".qdd")
	if _, err := os.Stat(qddDir); os.IsNotExist(err) {
		os.MkdirAll(qddDir, 0755)
	}

	policiesPath := filepath.Join(qddDir, "policies.yaml")
	data, err := yaml.Marshal(p)
	if err != nil {
		return err
	}

	return os.WriteFile(policiesPath, data, 0644)
}

// EscribirCalidadSinNombrar agrega a policies.yaml, en true, las políticas de calidad que no nombra. Edita el árbol
// YAML: las demás claves, incluso las que este qdd no conoce, y sus comentarios quedan como estaban (FND-099).
func EscribirCalidadSinNombrar(cwd string) error {
	sin := CalidadSinNombrar(cwd)
	if len(sin) == 0 {
		return nil
	}
	ruta := filepath.Join(cwd, ".qdd", "policies.yaml")
	data, err := os.ReadFile(ruta)
	if err != nil {
		return err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return fmt.Errorf("%s no es un mapa de claves", ruta)
	}
	mapa := doc.Content[0]
	for _, k := range sin {
		mapa.Content = append(mapa.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
	}
	salida, err := yaml.Marshal(&doc)
	if err != nil {
		return err
	}
	return os.WriteFile(ruta, salida, 0o644)
}

// ModuleHeartEnabled indica si se exige ficha vigente para cada zona de código (HEART-02, HEART-03).
func (p QDDPolicies) ModuleHeartEnabled() bool {
	return p.ModuleHeartEscrita == nil || *p.ModuleHeartEscrita
}
