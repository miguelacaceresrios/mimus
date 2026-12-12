// Paquete mod: carga personajes (solo datos) y resuelve frases y recursos
// siguiendo la cadena de herencia hasta el mod "base".
package mod

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"

	"mimus/internal/aviso"
)

// Base es el personaje raíz: todo mod hereda de él aunque no lo declare.
const Base = "base"

var idValido = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)

// ValidarID comprueba que un id sea seguro para usarlo como nombre de carpeta.
func ValidarID(id string) error {
	if !idValido.MatchString(id) {
		return fmt.Errorf("id de mod inválido %q (usa minúsculas, números, - o _)", id)
	}
	return nil
}

// Personaje es el contexto general: quién es y cómo habla.
// Sirve para documentar el mod y, más adelante, como prompt de un LLM local opcional.
type Personaje struct {
	Descripcion string   `toml:"descripcion"`
	Tono        string   `toml:"tono"`
	Muletillas  []string `toml:"muletillas"`
	Apodo       string   `toml:"apodo"` // cómo llama al usuario: {apodo} en las frases
}

// Mascota controla el comportamiento casual del personaje.
type Mascota struct {
	CharlaCada string `toml:"charla_cada"` // duración Go: "45m", "1h30m"
}

// Meta es el contenido de mod.toml.
type Meta struct {
	ID        string    `toml:"id"`
	Nombre    string    `toml:"nombre"`
	Version   string    `toml:"version"`
	Idioma    string    `toml:"idioma"`
	Autor     string    `toml:"autor"`
	Hereda    string    `toml:"hereda"`
	Personaje Personaje `toml:"personaje"`
	Mascota   Mascota   `toml:"mascota"`
	Voz       struct {
		Motor string `toml:"motor"`
	} `toml:"voz"`
	Estilo Estilo `toml:"estilo"`
	// Efectos por emoción: [efectos.yandere] brillo = "#FF1F4B" ...
	Efectos map[string]aviso.Efecto `toml:"efectos"`
	// Emociones: nombre -> cuándo usarla. La imagen va en img/emociones/<nombre>.png.
	Emociones map[string]string `toml:"emociones"`
	// Textos de la interfaz (menú del icono, chat). Se heredan de base, así
	// cada personaje habla a su manera: [textos] "menu.hablar" = "Hablar con ella".
	Textos map[string]string `toml:"textos"`
}

// Estilo controla cómo se ve el personaje al hablar.
type Estilo struct {
	Salida    string `toml:"salida"`    // "dialogo" (por defecto) o "toast"
	Acento    string `toml:"acento"`    // #RRGGBB: borde y placa del nombre
	Fondo     string `toml:"fondo"`     // #AARRGGBB: fondo del cuadro
	Texto     string `toml:"texto"`     // color del texto
	Fuente    string `toml:"fuente"`    // familia tipográfica instalada
	Velocidad int    `toml:"velocidad"` // ms por letra

	PlacaTexto  string  `toml:"placa_texto"`  // color del nombre sobre la placa
	Pausa       float64 `toml:"pausa"`        // ms de pausa tras . ! ? (0 = sin pausas)
	Posicion    string  `toml:"posicion"`     // abajo-derecha | abajo-izquierda | arriba-derecha | arriba-izquierda
	Ancho       float64 `toml:"ancho"`        // ancho total en px
	CajaAlto    float64 `toml:"caja_alto"`    // alto del cuadro de texto
	SpriteAlto  float64 `toml:"sprite_alto"`  // alto del personaje
	SpriteLado  string  `toml:"sprite_lado"`  // derecha | izquierda
	Redondeo    float64 `toml:"redondeo"`     // radio de las esquinas
	Borde       float64 `toml:"borde"`        // grosor del borde
	TamTexto    float64 `toml:"tam_texto"`    // tamaño de letra
	DuracionMax float64 `toml:"duracion_max"` // segundos máximos en pantalla
}

// Linea es una frase con la emoción (expresión) que la acompaña.
type Linea struct {
	Texto   string
	Emocion string
}

// Mod es un personaje cargado con su cadena de herencia.
type Mod struct {
	Meta
	Dir    string
	Padre  *Mod
	frases map[string][]Linea
	ultima map[string]string
}

// LeerMeta lee solo mod.toml de una carpeta.
func LeerMeta(dir string) (Meta, error) {
	var m Meta
	if _, err := toml.DecodeFile(filepath.Join(dir, "mod.toml"), &m); err != nil {
		return m, fmt.Errorf("%s: %w", dir, err)
	}
	if err := ValidarID(m.ID); err != nil {
		return m, fmt.Errorf("%s: %w", dir, err)
	}
	return m, nil
}

// Cargar carga el mod id desde modsDir junto con todos sus padres.
func Cargar(modsDir, id string) (*Mod, error) {
	return cargar(modsDir, id, map[string]bool{})
}

func cargar(modsDir, id string, visto map[string]bool) (*Mod, error) {
	if err := ValidarID(id); err != nil {
		return nil, err
	}
	if visto[id] {
		return nil, fmt.Errorf("herencia circular en el mod %q", id)
	}
	visto[id] = true

	dir := filepath.Join(modsDir, id)
	meta, err := LeerMeta(dir)
	if err != nil {
		return nil, err
	}
	if meta.ID != id {
		return nil, fmt.Errorf("la carpeta %q declara id %q", id, meta.ID)
	}

	m := &Mod{Meta: meta, Dir: dir, ultima: map[string]string{}}
	if m.frases, err = leerFrases(filepath.Join(dir, "frases.toml")); err != nil {
		return nil, err
	}

	padre := meta.Hereda
	if padre == "" && id != Base {
		padre = Base
	}
	if padre != "" {
		if m.Padre, err = cargar(modsDir, padre, visto); err != nil {
			return nil, fmt.Errorf("%s hereda de %s: %w", id, padre, err)
		}
		m.heredarMeta()
	}
	return m, nil
}

// heredarMeta completa los campos vacíos con los del padre.
func (m *Mod) heredarMeta() {
	p := m.Padre
	if m.Nombre == "" {
		m.Nombre = m.ID
	}
	if m.Idioma == "" {
		m.Idioma = p.Idioma
	}
	if m.Personaje.Tono == "" {
		m.Personaje.Tono = p.Personaje.Tono
	}
	if m.Personaje.Apodo == "" {
		m.Personaje.Apodo = p.Personaje.Apodo
	}
	if len(m.Personaje.Muletillas) == 0 {
		m.Personaje.Muletillas = p.Personaje.Muletillas
	}
	if m.Mascota.CharlaCada == "" {
		m.Mascota.CharlaCada = p.Mascota.CharlaCada
	}
	if m.Voz.Motor == "" {
		m.Voz.Motor = p.Voz.Motor
	}
	e, pe := &m.Estilo, p.Estilo
	for _, c := range []struct {
		hijo  *string
		padre string
	}{
		{&e.Salida, pe.Salida}, {&e.Acento, pe.Acento}, {&e.Fondo, pe.Fondo},
		{&e.Texto, pe.Texto}, {&e.Fuente, pe.Fuente}, {&e.PlacaTexto, pe.PlacaTexto},
		{&e.Posicion, pe.Posicion}, {&e.SpriteLado, pe.SpriteLado},
	} {
		if *c.hijo == "" {
			*c.hijo = c.padre
		}
	}
	if e.Velocidad == 0 {
		e.Velocidad = pe.Velocidad
	}
	for _, c := range []struct {
		hijo  *float64
		padre float64
	}{
		{&e.Ancho, pe.Ancho}, {&e.CajaAlto, pe.CajaAlto}, {&e.SpriteAlto, pe.SpriteAlto},
		{&e.Redondeo, pe.Redondeo}, {&e.Borde, pe.Borde}, {&e.TamTexto, pe.TamTexto},
		{&e.DuracionMax, pe.DuracionMax}, {&e.Pausa, pe.Pausa},
	} {
		if *c.hijo == 0 {
			*c.hijo = c.padre
		}
	}
	for k, v := range p.Efectos {
		if m.Efectos == nil {
			m.Efectos = map[string]aviso.Efecto{}
		}
		// Campo a campo: un hijo puede mover solo la marca y conservar el resto.
		m.Efectos[k] = mezclarEfecto(m.Efectos[k], v)
	}
	for k, v := range p.Emociones {
		if m.Emociones == nil {
			m.Emociones = map[string]string{}
		}
		if _, ok := m.Emociones[k]; !ok {
			m.Emociones[k] = v
		}
	}
	for k, v := range p.Textos {
		if m.Textos == nil {
			m.Textos = map[string]string{}
		}
		if _, ok := m.Textos[k]; !ok {
			m.Textos[k] = v
		}
	}
}

// Texto devuelve un texto de interfaz del mod (con {nombre}, {apodo}...
// rellenados) o defecto si ningún mod de la cadena lo define.
func (m *Mod) Texto(clave, defecto string) string {
	if t, ok := m.Textos[clave]; ok && strings.TrimSpace(t) != "" {
		return m.Rellenar(t, nil)
	}
	return defecto
}

// leerFrases aplana frases.toml: [alarma.disparo] lineas=[...] -> "alarma.disparo".
// Cada línea es un texto o { texto = "...", emocion = "..." }; la tabla puede
// fijar una emoción por defecto con emocion = "...".
func leerFrases(ruta string) (map[string][]Linea, error) {
	out := map[string][]Linea{}
	var raw map[string]any
	if _, err := toml.DecodeFile(ruta, &raw); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return out, nil // un mod puede no traer frases y heredarlas todas
		}
		return nil, fmt.Errorf("%s: %w", ruta, err)
	}
	var recorrer func(prefijo string, t map[string]any)
	recorrer = func(prefijo string, t map[string]any) {
		for k, v := range t {
			clave := k
			if prefijo != "" {
				clave = prefijo + "." + k
			}
			sub, ok := v.(map[string]any)
			if !ok {
				continue
			}
			if lineas, ok := sub["lineas"].([]any); ok {
				def, _ := sub["emocion"].(string)
				for _, l := range lineas {
					li := Linea{Emocion: def}
					switch v := l.(type) {
					case string:
						li.Texto = v
					case map[string]any:
						li.Texto, _ = v["texto"].(string)
						if e, ok := v["emocion"].(string); ok {
							li.Emocion = e
						}
					}
					if strings.TrimSpace(li.Texto) != "" {
						out[clave] = append(out[clave], li)
					}
				}
			}
			recorrer(clave, sub)
		}
	}
	recorrer("", raw)
	return out, nil
}

// Lineas busca las líneas de un evento en la cadena de herencia.
// Si no hay, prueba el evento más general: "charla.noche" -> "charla".
func (m *Mod) Lineas(evento string) []Linea {
	for e := evento; e != ""; {
		for x := m; x != nil; x = x.Padre {
			if l := x.frases[e]; len(l) > 0 {
				return l
			}
		}
		i := strings.LastIndex(e, ".")
		if i < 0 {
			break
		}
		e = e[:i]
	}
	return nil
}

var marcador = regexp.MustCompile(`\{([a-z_]+)\}`)

// Decir elige una línea del evento (sin repetir la anterior) y rellena {variables}.
func (m *Mod) Decir(evento string, vars map[string]string) (Linea, bool) {
	lineas := m.Lineas(evento)
	if len(lineas) == 0 {
		return Linea{}, false
	}
	linea := lineas[rand.IntN(len(lineas))]
	if len(lineas) > 1 {
		for i := 0; i < 8 && linea.Texto == m.ultima[evento]; i++ {
			linea = lineas[rand.IntN(len(lineas))]
		}
	}
	m.ultima[evento] = linea.Texto
	// Variables vacías (p. ej. una alarma sin mensaje) no dejan espacios sueltos.
	linea.Texto = strings.Join(strings.Fields(m.Rellenar(linea.Texto, vars)), " ")
	// Si la frase empieza con una variable (p. ej. el apodo), va con mayúscula.
	// Salta signos iniciales como ¡ ¿ " ( para que "¡hola!" quede "¡Hola!".
	for i, r := range linea.Texto {
		if unicode.IsLetter(r) {
			if unicode.IsLower(r) {
				linea.Texto = linea.Texto[:i] + string(unicode.ToUpper(r)) + linea.Texto[i+utf8.RuneLen(r):]
			}
			break
		}
		if !unicode.IsPunct(r) && !unicode.IsSpace(r) {
			break
		}
	}
	return linea, true
}

// Rellenar sustituye {variables} en un texto.
func (m *Mod) Rellenar(texto string, vars map[string]string) string {
	return marcador.ReplaceAllStringFunc(texto, func(s string) string {
		k := s[1 : len(s)-1]
		if v, ok := vars[k]; ok {
			return v
		}
		switch k {
		case "nombre":
			return m.Nombre
		case "apodo":
			if m.Personaje.Apodo != "" {
				return m.Personaje.Apodo
			}
			return "tú"
		case "hora":
			return time.Now().Format("15:04")
		case "muletilla":
			if mu := m.Personaje.Muletillas; len(mu) > 0 {
				return mu[rand.IntN(len(mu))]
			}
			return ""
		}
		return s
	})
}

var nombreEmocion = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

// Imagen devuelve la imagen de una emoción buscando en la herencia;
// si no existe, usa img/icono.png.
func (m *Mod) Imagen(emocion string) (string, bool) {
	if nombreEmocion.MatchString(emocion) {
		for _, ext := range []string{".png", ".jpg", ".gif"} {
			if p, ok := m.Recurso("img/emociones/" + emocion + ext); ok {
				return p, true
			}
		}
	}
	return m.Recurso("img/icono.png")
}

// ListaEmociones devuelve las emociones declaradas o con imagen, ordenadas.
func (m *Mod) ListaEmociones() []string {
	set := map[string]bool{}
	for k := range m.Emociones {
		set[k] = true
	}
	for x := m; x != nil; x = x.Padre {
		ents, _ := os.ReadDir(filepath.Join(x.Dir, "img", "emociones"))
		for _, e := range ents {
			n := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
			if !e.IsDir() && nombreEmocion.MatchString(n) && !strings.HasSuffix(n, "_parpadeo") {
				set[n] = true
			}
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Hablar muestra una línea con el estilo del mod: cuadro de diálogo o toast.
// esperar=true bloquea hasta que se cierra (útil para ver errores).
func (m *Mod) Hablar(texto, emocion string, esperar bool) error {
	img, _ := m.Imagen(emocion)
	if img != "" {
		img, _ = filepath.Abs(img)
	}
	if m.Estilo.Salida == "toast" {
		return aviso.Mostrar(m.Nombre, texto, img)
	}
	return aviso.MostrarDialogo(m.dialogo(texto, img, emocion), esperar)
}

// Preguntar muestra la línea con opciones y devuelve el índice elegido (-1 = ninguna).
// Con estilo toast no hay opciones: solo avisa.
func (m *Mod) Preguntar(texto, emocion string, opciones []string) (int, error) {
	if m.Estilo.Salida == "toast" {
		return -1, m.Hablar(texto, emocion, false)
	}
	img, _ := m.Imagen(emocion)
	if img != "" {
		img, _ = filepath.Abs(img)
	}
	d := m.dialogo(texto, img, emocion)
	d.Opciones = opciones
	return aviso.Preguntar(d)
}

// Vista dibuja el diálogo en un PNG sin mostrarlo (para ajustar el estilo).
func (m *Mod) Vista(texto, emocion, salida string) error {
	img, _ := m.Imagen(emocion)
	if img != "" {
		img, _ = filepath.Abs(img)
	}
	return aviso.Capturar(m.dialogo(texto, img, emocion), salida)
}

// Dialogo devuelve la configuración visual del mod (colores, fuente, tamaños)
// lista para otras ventanas como el chat o los ajustes.
func (m *Mod) Dialogo(texto, img, emocion string) aviso.Dialogo {
	return m.dialogo(texto, img, emocion)
}

func (m *Mod) dialogo(texto, img, emocion string) aviso.Dialogo {
	e := m.Estilo
	ef := m.Efectos[emocion]
	marca := ""
	if nombreEmocion.MatchString(ef.Marca) {
		if p, ok := m.Recurso("img/marcas/" + ef.Marca + ".png"); ok {
			marca, _ = filepath.Abs(p)
		}
	}
	return aviso.Dialogo{
		Marca:  marca,
		Nombre: m.Nombre, Texto: texto, Imagen: img,
		Acento: e.Acento, Fondo: e.Fondo, Tinta: e.Texto, PlacaTinta: e.PlacaTexto,
		Fuente: e.Fuente, VelocidadMs: e.Velocidad, DuracionMax: e.DuracionMax,
		Ancho: e.Ancho, CajaAlto: e.CajaAlto, SpriteAlto: e.SpriteAlto, SpriteLado: e.SpriteLado,
		Posicion: e.Posicion, Redondeo: e.Redondeo, Borde: e.Borde, TamTexto: e.TamTexto,
		PausaMs: e.Pausa, Efecto: ef,
	}
}

// Recurso devuelve la ruta de un archivo (img/, audio/) buscando en la herencia,
// así un mod puede reutilizar imágenes o clips de su padre.
func (m *Mod) Recurso(rel string) (string, bool) {
	for x := m; x != nil; x = x.Padre {
		p := filepath.Join(x.Dir, filepath.FromSlash(rel))
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, true
		}
	}
	return "", false
}

// IntervaloCharla devuelve cada cuánto habla solo; 0 desactiva la charla.
func (m *Mod) IntervaloCharla() time.Duration {
	d, err := time.ParseDuration(m.Mascota.CharlaCada)
	if err != nil || d < time.Minute {
		return 0
	}
	return d
}

// Cadena devuelve los ids desde el mod hasta base.
func (m *Mod) Cadena() []string {
	var ids []string
	for x := m; x != nil; x = x.Padre {
		ids = append(ids, x.ID)
	}
	return ids
}

// Eventos lista los eventos que el mod define por sí mismo (sin herencia).
func (m *Mod) Eventos() []string {
	ks := make([]string, 0, len(m.frases))
	for k := range m.frases {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// Listar devuelve los mods instalados válidos.
func Listar(modsDir string) ([]Meta, error) {
	ents, err := os.ReadDir(modsDir)
	if err != nil {
		return nil, err
	}
	var out []Meta
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if m, err := LeerMeta(filepath.Join(modsDir, e.Name())); err == nil {
			out = append(out, m)
		}
	}
	return out, nil
}

// Chat abre la ventana para hablar con Claude Code a través del personaje.
// Claude responde con su voz pero en modo de permisos normal: puede leer y
// contestar, y no hace cambios sin que se los apruebes en Claude Code.
func (m *Mod) Chat(claude, dir string) error {
	persona := m.PersonaChat()
	sprites := map[string]string{}
	for _, e := range m.ListaEmociones() {
		if p, ok := m.Imagen(e); ok {
			sprites[e], _ = filepath.Abs(p)
		}
	}
	if _, ok := sprites["neutral"]; !ok {
		if p, ok := m.Recurso("img/icono.png"); ok {
			sprites["neutral"], _ = filepath.Abs(p)
		}
	}
	saludo := m.Texto("chat.saludo", "¿Qué le quieres preguntar a Claude?")
	if l, ok := m.Decir("chat.saludo", nil); ok {
		saludo = l.Texto
	}
	return aviso.AbrirChat(aviso.Chat{
		Dialogo: m.dialogo("", "", "neutral"),
		Claude:  claude, Persona: persona, Dir: dir, Saludo: saludo, Sprites: sprites,
		Subtitulo: m.Texto("chat.subtitulo", "chat"),
		Enviar:    m.Texto("chat.enviar", "Enviar"),
		Pista:     m.Texto("chat.pista", "Escribe y presiona Enter"),
		Pensando:  m.Texto("chat.pensando", "…"),
	})
}

// mezclarEfecto completa los campos vacíos de hijo con los de padre.
func mezclarEfecto(hijo, padre aviso.Efecto) aviso.Efecto {
	for _, c := range []struct{ h, p *string }{
		{&hijo.Brillo, &padre.Brillo}, {&hijo.Color, &padre.Color}, {&hijo.Aura, &padre.Aura},
		{&hijo.Marca, &padre.Marca}, {&hijo.Onomatopeya, &padre.Onomatopeya},
	} {
		if *c.h == "" {
			*c.h = *c.p
		}
	}
	for _, c := range []struct{ h, p *float64 }{
		{&hijo.Temblor, &padre.Temblor}, {&hijo.Sacudida, &padre.Sacudida}, {&hijo.Salto, &padre.Salto},
		{&hijo.Latido, &padre.Latido}, {&hijo.Velocidad, &padre.Velocidad},
		{&hijo.MarcaX, &padre.MarcaX}, {&hijo.MarcaY, &padre.MarcaY}, {&hijo.MarcaTam, &padre.MarcaTam},
	} {
		if *c.h == 0 {
			*c.h = *c.p
		}
	}
	// Valores para apagar lo heredado: "ninguno" en colores, marca u
	// onomatopeya, y -1 en números.
	for _, c := range []*string{&hijo.Brillo, &hijo.Color, &hijo.Aura, &hijo.Marca, &hijo.Onomatopeya} {
		if v := strings.ToLower(strings.TrimSpace(*c)); v == "ninguno" || v == "ninguna" || v == "no" {
			*c = ""
		}
	}
	for _, c := range []*float64{&hijo.Temblor, &hijo.Sacudida, &hijo.Salto, &hijo.Latido, &hijo.Velocidad} {
		if *c < 0 {
			*c = 0
		}
	}
	return hijo
}

// Descripcion devuelve la personalidad del mod o, si no tiene, la del
// padre más cercano que la defina.
func (m *Mod) Descripcion() string {
	for x := m; x != nil; x = x.Padre {
		if d := strings.TrimSpace(x.Personaje.Descripcion); d != "" {
			return d
		}
	}
	return ""
}

// PersonaChat son las instrucciones que se agregan al prompt de sistema de
// Claude para que responda con la voz del personaje.
func (m *Mod) PersonaChat() string {
	return "Estás hablando desde Mimus, la mascota de escritorio del usuario. " +
		m.Rellenar(m.Descripcion(), nil) +
		" Responde con la voz de " + m.Nombre + ", pero con contenido útil y correcto: " +
		"si te preguntan algo técnico, la respuesta va completa y clara; la personalidad es un toque, no reemplaza la ayuda. " +
		"Sé breve (lo que cabe en una burbuja de chat) y sin markdown pesado. " +
		"Empieza SIEMPRE la respuesta con la emoción entre corchetes, una de: " + strings.Join(m.ListaEmociones(), ", ") + ". Ejemplo: [feliz] Hola..."
}

// VerHistorial abre la ventana del chat en modo lectura con avisos pasados.
func (m *Mod) VerHistorial(avisos []aviso.Aviso) error {
	sprites := map[string]string{}
	if p, ok := m.Imagen("neutral"); ok {
		sprites["neutral"], _ = filepath.Abs(p)
	}
	return aviso.AbrirChat(aviso.Chat{
		Dialogo:   m.dialogo("", "", "neutral"),
		Saludo:    m.Texto("historial.vacio", "Todavía no hay avisos."),
		Subtitulo: m.Texto("historial.titulo", "historial"),
		Sprites:   sprites,
		Historial: avisos,
	})
}
