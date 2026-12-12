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

// NoMolestar indica si ahora conviene callar, y por qué.
func NoMolestar(datos string) (bool, string) {
	if t := SilenciadoHasta(datos); !t.IsZero() {
		return true, "silencio hasta " + t.Format("15:04")
	}
	if Ocupado() {
		return true, "pantalla completa"
	}
	return false, ""
}
