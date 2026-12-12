package sistema

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// El "no molestar" manual vive en <datos>/silencio (hora de fin en RFC3339).
// Lo leen todos: agente, hooks (mimus decir) y el servidor MCP.

// SilenciadoHasta devuelve hasta cuándo está en silencio (cero si no lo está).
func SilenciadoHasta(datos string) time.Time {
	b, err := os.ReadFile(filepath.Join(datos, "silencio"))
	if err != nil {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(b)))
	if err != nil || time.Now().After(t) {
		return time.Time{}
	}
	return t
}

// NoMolestar indica si ahora conviene callar, y por qué. tranquilas es un
// horario fijo de silencio como "23:00-08:00" (vacío = sin horario).
func NoMolestar(datos, tranquilas string) (bool, string) {
	if t := SilenciadoHasta(datos); !t.IsZero() {
		return true, "silencio hasta " + t.Format("15:04")
	}
	if EnHorario(tranquilas, time.Now()) {
		return true, "horas tranquilas " + tranquilas
	}
	if Ocupado() {
		return true, "pantalla completa"
	}
	return false, ""
}

// EnHorario indica si t cae dentro del rango "HH:MM-HH:MM" (puede cruzar la
// medianoche). Un rango vacío o mal escrito nunca coincide.
func EnHorario(rango string, t time.Time) bool {
	a, b, ok := strings.Cut(strings.ReplaceAll(rango, " ", ""), "-")
	if !ok {
		return false
	}
	ini, err1 := time.Parse("15:04", a)
	fin, err2 := time.Parse("15:04", b)
	if err1 != nil || err2 != nil {
		return false
	}
	m := t.Hour()*60 + t.Minute()
	i, f := ini.Hour()*60+ini.Minute(), fin.Hour()*60+fin.Minute()
	if i <= f {
		return m >= i && m < f
	}
	return m >= i || m < f
}
