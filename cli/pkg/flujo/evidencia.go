package flujo

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Rule: Prohibido usar 'else'
// Evidencia por prueba (MEJ-040, pedido de la persona 2026-11-07): desde el nodo se mira la evidencia de la última
// corrida de una prueba. Las capturas no se copian al flujo, que va en el repositorio y al teléfono: quedan en la carpeta
// del run que la marca cita en evidencia (qdd flujo item marcar --evidencia .qdd/evidence/run_<…>).

// carpetaDeCapturas es donde el run de qdd-human guarda las capturas por paso: si la evidencia la tiene, se abre esa.
const carpetaDeCapturas = "screenshots"

// extensionesDeCaptura son las imágenes que se listan como capturas del run.
var extensionesDeCaptura = []string{".png", ".jpg", ".jpeg", ".webp", ".gif"}

// EvidenciaDe da la carpeta o el archivo que cita la evidencia de una prueba y sus capturas en orden de nombre (los runs
// las numeran por paso). Solo abre una ruta relativa que existe dentro del proyecto, tampoco por un enlace: «a mano» o
// un commit no son rutas.
func EvidenciaDe(root string, it Item) (string, []string, error) {
	if it.Tipo != ItemPrueba {
		return "", nil, fmt.Errorf("el ítem %s es %s: solo una prueba tiene evidencia", it.ID, it.Tipo)
	}
	ev := strings.TrimSpace(it.Evidencia)
	if ev == "" || filepath.IsAbs(ev) || strings.ContainsAny(ev, " \t") {
		return "", nil, fmt.Errorf("la evidencia %q no es una carpeta ni un archivo del proyecto", it.Evidencia)
	}
	limpia := filepath.Clean(ev)
	if limpia == ".." || strings.HasPrefix(limpia, ".."+string(filepath.Separator)) {
		return "", nil, fmt.Errorf("la evidencia %q sale del proyecto", it.Evidencia)
	}
	ruta := filepath.Join(root, limpia)
	real, err := filepath.EvalSymlinks(ruta)
	if err != nil {
		return "", nil, fmt.Errorf("la evidencia %s no existe en el proyecto", limpia)
	}
	raiz, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", nil, err
	}
	if real != raiz && !strings.HasPrefix(real, raiz+string(filepath.Separator)) {
		return "", nil, fmt.Errorf("la evidencia %s apunta fuera del proyecto", limpia)
	}
	if info, err := os.Lstat(filepath.Join(real, carpetaDeCapturas)); err == nil && info.IsDir() {
		ruta, real = filepath.Join(ruta, carpetaDeCapturas), filepath.Join(real, carpetaDeCapturas)
	}
	capturas, err := capturasEn(real)
	if err != nil {
		return "", nil, err
	}
	return ruta, capturas, nil
}

func capturasEn(real string) ([]string, error) {
	info, err := os.Stat(real)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return soloCapturas([]string{filepath.Base(real)}), nil
	}
	entradas, err := os.ReadDir(real)
	if err != nil {
		return nil, err
	}
	var nombres []string
	for _, e := range entradas {
		if e.Type().IsRegular() {
			nombres = append(nombres, e.Name())
		}
	}
	capturas := soloCapturas(nombres)
	slices.Sort(capturas)
	return capturas, nil
}

func soloCapturas(nombres []string) []string {
	var capturas []string
	for _, n := range nombres {
		if slices.Contains(extensionesDeCaptura, strings.ToLower(filepath.Ext(n))) {
			capturas = append(capturas, n)
		}
	}
	return capturas
}
