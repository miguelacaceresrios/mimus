package aviso

import (
	"math"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Dialogo describe un cuadro de texto estilo novela visual.
type Dialogo struct {
	Nombre, Texto string
	Imagen        string // ruta absoluta del sprite (opcional)

	Acento     string // #RRGGBB o #AARRGGBB: borde y placa del nombre
	Fondo      string // fondo de la caja (admite alfa)
	Tinta      string // color del texto
	PlacaTinta string // color del nombre sobre la placa
	Fuente     string

	VelocidadMs int     // milisegundos por letra
	DuracionMax float64 // segundos máximos en pantalla tras escribir

	Ancho      float64 // ancho total de la ventana
	CajaAlto   float64 // alto del cuadro de texto
	SpriteAlto float64 // alto del personaje; 0 lo oculta
	SpriteLado string  // derecha | izquierda
	Posicion   string  // abajo-derecha | abajo-izquierda | arriba-derecha | arriba-izquierda
	Redondeo   float64 // radio de las esquinas
	Borde      float64 // grosor del borde
	TamTexto   float64 // tamaño de letra
	PausaMs    float64 // pausa extra tras . ! ? … (la mitad tras , ; :)

	Efecto   Efecto   // efectos de la emoción actual
	Opciones []string // botones de elección al final (novela visual)
	Marca    string   // ruta del PNG de la marca (la resuelve el mod)
}

// Efecto da carácter a una emoción. Los campos vacíos o en 0 no hacen nada.
type Efecto struct {
	Brillo    string  `toml:"brillo"`    // resplandor del texto (#RRGGBB)
	Color     string  `toml:"color"`     // color del texto
	Aura      string  `toml:"aura"`      // resplandor alrededor del sprite
	Temblor   float64 `toml:"temblor"`   // px de temblor continuo del texto
	Sacudida  float64 `toml:"sacudida"`  // px de sacudida de la caja al aparecer
	Salto     float64 `toml:"salto"`     // px de rebote del sprite al aparecer
	Latido    float64 `toml:"latido"`    // % de pulso del sprite
	Velocidad float64 `toml:"velocidad"` // multiplica el tiempo por letra (>1 más lento)

	// Marcas tipo manga sobre el sprite: nombre de img/marcas/<marca>.png
	// (enojo, sudor, lineas, brillos, corazones, sorpresa o una propia).
	Marca    string  `toml:"marca"`
	MarcaX   float64 `toml:"marca_x"`   // centro de la marca, fracción del ancho del sprite (0-1)
	MarcaY   float64 `toml:"marca_y"`   // centro de la marca, fracción del alto del sprite (0-1)
	MarcaTam float64 `toml:"marca_tam"` // ancho de la marca, fracción del ancho del sprite
	// Onomatopeya que aparece de golpe junto al personaje ("¡¿Eh?!", "Grr…").
	Onomatopeya string `toml:"onomatopeya"`
}

var colorHex = regexp.MustCompile(`^#([0-9A-Fa-f]{6}|[0-9A-Fa-f]{8})$`)
var fuenteSegura = regexp.MustCompile(`^[\p{L}\p{N} ,_-]{1,60}$`)

func color(v *string, def string) {
	if !colorHex.MatchString(*v) {
		*v = def
	}
}

func rango(v *float64, min, max, def float64) {
	if *v == 0 || *v < min || *v > max {
		*v = def
	}
}

func opcion(v *string, def string, validas ...string) {
	for _, x := range validas {
		if *v == x {
			return
		}
	}
	*v = def
}

// completar aplica valores por defecto y descarta lo que no sea válido.
func (d *Dialogo) completar() {
	color(&d.Acento, "#FF8FB1")
	color(&d.Fondo, "#EB1C1726")
	color(&d.Tinta, "#FFF4F6")
	color(&d.PlacaTinta, "#FFFFFF")
	if !fuenteSegura.MatchString(d.Fuente) {
		d.Fuente = "Segoe UI"
	}
	if d.VelocidadMs < 5 || d.VelocidadMs > 200 {
		d.VelocidadMs = 28
	}
	rango(&d.DuracionMax, 2, 120, 12)
	rango(&d.Ancho, 320, 1400, 600)
	rango(&d.CajaAlto, 70, 400, 128)
	if d.SpriteAlto < 0 {
		d.SpriteAlto = 0 // negativo en mod.toml = sin personaje
	} else {
		rango(&d.SpriteAlto, 60, 900, 300)
	}
	opcion(&d.SpriteLado, "derecha", "derecha", "izquierda")
	opcion(&d.Posicion, "abajo-derecha", "abajo-derecha", "abajo-izquierda", "abajo-centro", "arriba-derecha", "arriba-izquierda")
	// Las opciones no pueden contener el separador y se limitan a 4 cortas.
	var ops []string
	for _, o := range d.Opciones {
		o = strings.TrimSpace(strings.ReplaceAll(o, "|", "/"))
		if o != "" && len(ops) < 4 {
			ops = append(ops, o)
		}
	}
	d.Opciones = ops
	rango(&d.Redondeo, 1, 60, 16) // para esquinas rectas usa un valor bajo como 1
	rango(&d.Borde, 0.5, 8, 1.5)
	rango(&d.TamTexto, 10, 36, 16)
	if d.PausaMs < 0 || d.PausaMs > 2000 {
		d.PausaMs = 0
	}
	e := &d.Efecto
	for _, c := range []*string{&e.Brillo, &e.Color, &e.Aura} {
		if !colorHex.MatchString(*c) {
			*c = ""
		}
	}
	limitar := func(v *float64, max float64) { *v = min(max, *v); *v = math.Max(0, *v) }
	limitar(&e.Temblor, 6)
	limitar(&e.Sacudida, 40)
	limitar(&e.Salto, 80)
	limitar(&e.Latido, 15)
	if e.MarcaX <= 0 || e.MarcaX > 1 {
		e.MarcaX = 0.8
	}
	if e.MarcaY <= 0 || e.MarcaY > 1 {
		e.MarcaY = 0.16
	}
	if e.MarcaTam <= 0 || e.MarcaTam > 1 {
		e.MarcaTam = 0.24
	}
	e.Onomatopeya = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, e.Onomatopeya))
	if utf8.RuneCountInString(e.Onomatopeya) > 14 {
		e.Onomatopeya = string([]rune(e.Onomatopeya)[:14])
	}
	if e.Velocidad >= 0.3 && e.Velocidad <= 4 {
		d.VelocidadMs = max(5, int(float64(d.VelocidadMs)*e.Velocidad))
	}
}

// permanencia: cuánto queda visible tras terminar de escribir (4 s a DuracionMax).
func (d Dialogo) permanencia() int {
	ms := 3000 + 45*utf8.RuneCountInString(d.Texto)
	return min(max(ms, 4000), int(d.DuracionMax*1000))
}
