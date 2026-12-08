package audit

import (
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
	// ModuleHeart exige ficha vigente para cada zona de código (opt-in).
	ModuleHeart bool `yaml:"module_heart,omitempty" json:"module_heart,omitempty"`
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

	var p QDDPolicies
	err = yaml.Unmarshal(data, &p)
	if err != nil {
		return DefaultPolicies()
	}
	return p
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
