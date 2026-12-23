//go:build windows

package mutantes

import "os/exec"

func enGrupo(c *exec.Cmd) {}

func shell(comando string) []string { return []string{"cmd", "/C", comando} }
