//go:build !windows

package mutantes

import (
	"os/exec"
	"syscall"
)

// enGrupo corre las pruebas en su propio grupo de procesos: al vencer el tope se corta también lo que lanzaron.
func enGrupo(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error {
		return syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
	}
}

func shell(comando string) []string { return []string{"sh", "-c", comando} }
