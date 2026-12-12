// Paquete sistema: integración con Windows (segundo plano, arranque, procesos).
package sistema

import (
	"encoding/csv"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

const (
	claveRun    = `Software\Microsoft\Windows\CurrentVersion\Run`
	valorInicio = "Mimus"
	sinVentana  = 0x08000000 // CREATE_NO_WINDOW
	separado    = 0x00000008 // DETACHED_PROCESS
	nuevoGrupo  = 0x00000200 // CREATE_NEW_PROCESS_GROUP
)

// Separar lanza exe con args como proceso independiente y sin ventana.
func Separar(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: separado | nuevoGrupo | sinVentana}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// ActivarInicio registra un comando para ejecutarse al iniciar sesión (solo este usuario).
func ActivarInicio(comando string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, claveRun, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(valorInicio, comando)
}

// DesactivarInicio quita Mimus del arranque.
func DesactivarInicio() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, claveRun, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.DeleteValue(valorInicio); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

// Inicio devuelve el comando registrado en el arranque, si hay.
func Inicio() (string, bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, claveRun, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(valorInicio)
	return v, err == nil
}

// Vivo indica si el proceso pid existe.
func Vivo(pid int) bool {
	p, err := os.FindProcess(pid) // en Windows abre un handle: falla si no existe
	if err != nil {
		return false
	}
	p.Release()
	return true
}

// Procesos devuelve la RAM (MB) por nombre de ejecutable en minúsculas,
// sumando instancias. Usa tasklist para no depender de APIs adicionales.
func Procesos() (map[string]float64, error) {
	cmd := exec.Command("tasklist", "/fo", "csv", "/nh")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: sinVentana}
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	filas, err := csv.NewReader(strings.NewReader(string(out))).ReadAll()
	if err != nil {
		return nil, err
	}
	res := map[string]float64{}
	for _, f := range filas {
		if len(f) < 5 {
			continue
		}
		// "123.456 K" o "123,456 K" según el idioma: solo cuentan los dígitos.
		dig := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, f[4])
		kb, _ := strconv.ParseFloat(dig, 64)
		res[strings.ToLower(f[0])] += kb / 1024
	}
	return res, nil
}
