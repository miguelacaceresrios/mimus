package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"mimus/internal/sistema"
)

// El "no molestar" manual se guarda en datos/silencio (hora de fin), así lo
// respetan también los hooks de Claude Code (mimus decir).
func rutaSilencio() string { return filepath.Join(dirDatos(), "silencio") }

// silenciadoHasta devuelve hasta cuándo está en silencio (cero si no lo está).
func silenciadoHasta() time.Time {
	b, err := os.ReadFile(rutaSilencio())
	if err != nil {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(b)))
	if err != nil || time.Now().After(t) {
		return time.Time{}
	}
	return t
}

func silenciar(hasta time.Time) error {
	if err := os.MkdirAll(dirDatos(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(rutaSilencio(), []byte(hasta.Format(time.RFC3339)), 0o644)
}

func reactivar() error {
	err := os.Remove(rutaSilencio())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// noMolestar indica si ahora conviene callar, y por qué.
func noMolestar() (bool, string) {
	if t := silenciadoHasta(); !t.IsZero() {
		return true, "silencio hasta " + t.Format("15:04")
	}
	if sistema.Ocupado() {
		return true, "pantalla completa"
	}
	return false, ""
}

// mananaALas devuelve mañana a la hora h (para "hasta mañana").
func mananaALas(h int) time.Time {
	n := time.Now().AddDate(0, 0, 1)
	return time.Date(n.Year(), n.Month(), n.Day(), h, 0, 0, 0, n.Location())
}
