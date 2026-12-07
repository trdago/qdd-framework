package cmd

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// GitHub a veces no da máquina macOS en 15 minutos y el PR queda sin integrar (2026-12-07: #428, #429, #431 y #425), sin que
// el código falle. El rendimiento en macOS sale de los PR y mide en main, al publicar (tag) y una vez por semana.
func TestCI_RendimientoEnMacOSFueraDeLosPR(t *testing.T) {
	b, err := os.ReadFile("../../.github/workflows/quality.yml")
	if err != nil {
		t.Fatal(err)
	}
	var wf struct {
		On struct {
			Push struct {
				Tags []string `yaml:"tags"`
			} `yaml:"push"`
			Schedule []map[string]string `yaml:"schedule"`
		} `yaml:"on"`
		Jobs map[string]struct {
			Strategy struct {
				Matrix struct {
					OS string `yaml:"os"`
				} `yaml:"matrix"`
			} `yaml:"strategy"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(b, &wf); err != nil {
		t.Fatal(err)
	}
	if len(wf.On.Push.Tags) == 0 || len(wf.On.Schedule) == 0 {
		t.Fatalf("macOS tiene que medir al publicar (push de tags) y una vez por semana (schedule): %+v", wf.On)
	}
	os := wf.Jobs["rendimiento"].Strategy.Matrix.OS
	enPR, fuera, ok := strings.Cut(os, "||")
	if !ok || !strings.Contains(enPR, "pull_request") || strings.Contains(enPR, "macos") || !strings.Contains(fuera, "macos-latest") {
		t.Fatalf("la matriz de rendimiento deja macOS fuera de los PR y dentro de lo demás: %q", os)
	}
}
