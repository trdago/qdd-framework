//go:build !linux

package consola

// Rule: Prohibido usar 'else'

// TablaProcesos: fuera de Linux no se mide (sin /proc); doctor lo dice «sin medir».
func TablaProcesos() (map[int]Proceso, bool) {
	return nil, false
}
