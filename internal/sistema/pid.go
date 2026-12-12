package sistema

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func rutaPID(dir string) string { return filepath.Join(dir, "mimus.pid") }

// AgenteActivo devuelve el pid del agente en segundo plano si está corriendo.
func AgenteActivo(dir string) (int, bool) {
	b, err := os.ReadFile(rutaPID(dir))
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid <= 0 || !Vivo(pid) {
		return 0, false
	}
	return pid, true
}

// GuardarPID registra este proceso como el agente activo.
func GuardarPID(dir string) error {
	return os.WriteFile(rutaPID(dir), []byte(strconv.Itoa(os.Getpid())), 0o644)
}

// BorrarPID quita el registro si sigue siendo de este proceso.
func BorrarPID(dir string) {
	if pid, ok := AgenteActivo(dir); !ok || pid == os.Getpid() {
		os.Remove(rutaPID(dir))
	}
}

// Detener termina el agente en segundo plano.
func Detener(dir string) (bool, error) {
	pid, ok := AgenteActivo(dir)
	if !ok {
		return false, nil
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false, err
	}
	if err := p.Kill(); err != nil {
		return false, err
	}
	os.Remove(rutaPID(dir))
	return true, nil
}
