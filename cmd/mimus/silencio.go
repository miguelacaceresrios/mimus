package main

import (
	"os"
	"path/filepath"
	"time"

	"mimus/internal/sistema"
)

// El "no molestar" manual se guarda en datos/silencio (hora de fin), así lo
// respetan también los hooks de Claude Code (mimus decir).
func rutaSilencio() string { return filepath.Join(dirDatos(), "silencio") }

func silenciadoHasta() time.Time { return sistema.SilenciadoHasta(dirDatos()) }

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

func noMolestar() (bool, string) {
	c, _ := leerConfig()
	return sistema.NoMolestar(dirDatos(), c.HorasTranquilas)
}

// mananaALas devuelve mañana a la hora h (para "hasta mañana").
func mananaALas(h int) time.Time {
	n := time.Now().AddDate(0, 0, 1)
	return time.Date(n.Year(), n.Month(), n.Day(), h, 0, 0, 0, n.Location())
}
