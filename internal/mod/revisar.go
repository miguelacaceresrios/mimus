package mod

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Aviso de la revisión de un mod. Grave = no va a funcionar bien.
type Aviso struct {
	Grave bool
	Texto string
}

// Revisar busca errores y cosas a medio hacer en un mod ya cargado:
// emociones sin imagen, marcas inexistentes, textos o eventos desconocidos,
// sprites de tamaños muy distintos.
func (m *Mod) Revisar() (av []Aviso) {
	grave := func(f string, a ...any) { av = append(av, Aviso{true, fmt.Sprintf(f, a...)}) }
	leve := func(f string, a ...any) { av = append(av, Aviso{false, fmt.Sprintf(f, a...)}) }

	if m.Nombre == "" {
		grave("falta nombre en mod.toml")
	}
	descripcion := ""
	for x := m; x != nil && x.Padre != nil && descripcion == ""; x = x.Padre {
		descripcion = strings.TrimSpace(x.Personaje.Descripcion)
	}
	if descripcion == "" && m.Padre != nil {
		leve("[personaje] descripcion está vacía: Claude no sabrá cómo hablar como este personaje")
	}
	if _, ok := m.Recurso("img/icono.png"); !ok {
		leve("no hay img/icono.png: el icono junto al reloj será genérico")
	}

	// Emociones: declaradas sin imagen y tamaños de sprite dispares.
	tam := map[string]image.Point{}
	var sinImagen []string
	defer func() {
		if len(sinImagen) > 0 {
			av = append(av, Aviso{false, "sin sprite propio en img/emociones/ (se usará el icono): " + strings.Join(sinImagen, ", ")})
		}
	}()
	for _, e := range m.ListaEmociones() {
		p, ok := m.Imagen(e)
		if !ok || strings.HasSuffix(filepath.ToSlash(p), "img/icono.png") {
			sinImagen = append(sinImagen, e)
			continue
		}
		if f, err := os.Open(p); err == nil {
			cfg, _, err := image.DecodeConfig(f)
			f.Close()
			if err != nil {
				grave("%s no es una imagen válida: %v", p, err)
				continue
			}
			tam[e] = image.Pt(cfg.Width, cfg.Height)
		}
	}
	if len(tam) > 1 {
		var min, max float64
		for _, t := range tam {
			r := float64(t.X) / float64(t.Y)
			if min == 0 || r < min {
				min = r
			}
			if r > max {
				max = r
			}
		}
		if max/min > 1.15 {
			leve("los sprites tienen proporciones muy distintas: el personaje \"saltará\" al cambiar de emoción")
		}
	}

	// Efectos: marcas que no existen, emociones con efecto pero sin declarar.
	conocidas := map[string]bool{}
	for _, e := range m.ListaEmociones() {
		conocidas[e] = true
	}
	for _, e := range ordenadas(m.Efectos) {
		ef := m.Efectos[e]
		if !conocidas[e] {
			leve("[efectos.%s] es para una emoción que no está en [emociones] ni tiene imagen", e)
		}
		if ef.Marca != "" {
			if _, ok := m.Recurso("img/marcas/" + ef.Marca + ".png"); !ok {
				grave("[efectos.%s] marca = %q: no existe img/marcas/%s.png en el mod ni en sus padres", e, ef.Marca, ef.Marca)
			}
		}
	}

	// Textos y eventos que base no conoce: casi siempre es un error de tipeo.
	raiz := m
	for raiz.Padre != nil {
		raiz = raiz.Padre
	}
	if raiz != m {
		for k := range m.Textos {
			if _, ok := raiz.Textos[k]; !ok {
				leve("texto %q no existe en base (¿error de tipeo?)", k)
			}
		}
		for _, ev := range ordenadas(m.frases) {
			if _, ok := raiz.frases[ev]; !ok && !strings.HasPrefix(ev, "charla.") && !strings.HasPrefix(ev, "chat.") {
				leve("evento [%s] en frases.toml no lo usa nadie (los de base: %s)", ev, strings.Join(ordenadas(raiz.frases), ", "))
			}
		}
		var sinPropias []string
		for _, ev := range ordenadas(raiz.frases) {
			propia := false
			for x := m; x != nil && x != raiz; x = x.Padre {
				if _, ok := x.frases[ev]; ok {
					propia = true
					break
				}
			}
			if !propia {
				sinPropias = append(sinPropias, ev)
			}
		}
		if len(sinPropias) > 0 {
			leve("usa las frases de base (sin personalidad) en: %s", strings.Join(sinPropias, ", "))
		}
	}
	return av
}

func ordenadas[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
