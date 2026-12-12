//go:build !windows

package aviso

import "fmt"

// Mostrar imprime el aviso en consola fuera de Windows.
func Mostrar(titulo, mensaje, _ string) error {
	fmt.Printf("[%s] %s\n", titulo, mensaje)
	return nil
}

// Capturar no está disponible fuera de Windows.
func Capturar(Dialogo, string) error { return fmt.Errorf("vista previa solo en Windows") }

// Preguntar no está disponible fuera de Windows.
func Preguntar(d Dialogo) (int, error) { return -1, MostrarDialogo(d, false) }

// MostrarDialogo imprime el diálogo en consola fuera de Windows.
func MostrarDialogo(d Dialogo, _ bool) error {
	return Mostrar(d.Nombre, d.Texto, "")
}

// Bandeja no existe fuera de Windows.
type Bandeja struct{ Eventos <-chan string }

func NuevaBandeja(nombre, icono string, opciones []string, colores ColoresMenu) (*Bandeja, error) {
	return nil, fmt.Errorf("icono de bandeja solo en Windows")
}

func (b *Bandeja) Cerrar() {}

// Chat solo existe en Windows.
type Chat struct {
	Dialogo
	Claude, Persona, Dir, Saludo       string
	Sprites                            map[string]string
	Subtitulo, Enviar, Pista, Pensando string
	Historial                          []Aviso
}

type Aviso struct{ Hora, Texto string }

func AbrirChat(c Chat) error { return fmt.Errorf("el chat solo funciona en Windows") }

type ColoresMenu struct{ Fondo, Texto, Acento string }

type Opcion struct{ Valor, Texto, Imagen string }

type Ajustes struct {
	Dialogo
	Icono   string
	Mods    []Opcion
	Valores map[string]string
	Captura string
}

func AbrirAjustes(a Ajustes) (map[string]string, error) {
	return nil, fmt.Errorf("los ajustes solo funcionan en Windows")
}
