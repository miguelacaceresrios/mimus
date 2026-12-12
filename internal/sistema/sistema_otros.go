//go:build !windows

package sistema

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

var errSoloWindows = errors.New("solo disponible en Windows")

// Separar lanza exe con args en segundo plano.
func Separar(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func ActivarInicio(string) error { return errSoloWindows }
func DesactivarInicio() error    { return errSoloWindows }
func Inicio() (string, bool)     { return "", false }

// Vivo indica si el proceso pid existe.
func Vivo(pid int) bool {
	p, err := os.FindProcess(pid)
	return err == nil && p.Signal(syscall.Signal(0)) == nil
}

func Procesos() (map[string]float64, error) { return nil, errSoloWindows }

// Ocupado no se detecta fuera de Windows.
func Ocupado() bool { return false }
