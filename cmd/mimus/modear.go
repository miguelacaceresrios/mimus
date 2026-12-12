package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mimus/internal/mod"
)

// cmdModNuevo crea la carpeta de un personaje nuevo lista para editar:
// mod.toml comentado, frases.toml con todos los eventos y carpetas de imágenes.
func cmdModNuevo(args []string) error {
	fs := flag.NewFlagSet("nuevo", flag.ExitOnError)
	hereda := fs.String("hereda", mod.Base, "personaje del que parte (hereda todo lo que no cambies)")
	nombre := fs.String("nombre", "", "nombre visible (por defecto, el id con mayúscula)")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return fmt.Errorf("uso: mimus mod nuevo [-hereda base] [-nombre \"Nombre\"] <id>")
	}
	id := fs.Arg(0)
	if err := mod.ValidarID(id); err != nil {
		return err
	}
	dir := filepath.Join(dirMods(), id)
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("ya existe %s", dir)
	}
	padre, err := mod.Cargar(dirMods(), *hereda)
	if err != nil {
		return fmt.Errorf("no puedo heredar de %q: %w", *hereda, err)
	}
	if *nombre == "" {
		*nombre = strings.ToUpper(id[:1]) + id[1:]
	}
	for _, d := range []string{"img/emociones", "img/marcas"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(d)), 0o755); err != nil {
			return err
		}
	}

	// Raíz de la cadena: ahí están todos los eventos y textos conocidos.
	raiz := padre
	for raiz.Padre != nil {
		raiz = raiz.Padre
	}
	var textos strings.Builder
	for _, k := range ordenar(raiz.Textos) {
		fmt.Fprintf(&textos, "# %q = %q\n", k, raiz.Textos[k])
	}
	emociones := padre.ListaEmociones()
	if len(emociones) == 0 {
		emociones = []string{"neutral", "feliz", "triste", "enojada", "sorprendida", "preocupada", "orgullosa"}
	}
	var listaEmo strings.Builder
	for _, e := range emociones {
		cuando := padre.Emociones[e]
		if cuando == "" {
			cuando = sugerencias[e]
		}
		if cuando == "" {
			cuando = "cuándo usarla"
		}
		fmt.Fprintf(&listaEmo, "%s = %q\n", e, cuando)
	}

	modToml := fmt.Sprintf(`# %[1]s: personaje para Mimus.
# Todo lo que no definas aquí se hereda de %[3]q. Borra lo que no uses.
# Comprueba el mod con:  mimus mod revisar %[2]s
id = %[2]q
nombre = %[1]q
version = "0.1.0"
autor = ""
hereda = %[3]q

[personaje]
# Quién es y cómo habla. Claude lo usa al escribir avisos y en el chat.
# Admite {nombre} y {apodo}.
descripcion = """
Describe aquí la personalidad de {nombre}: cómo habla, qué le importa,
cómo reacciona cuando algo sale bien o mal, y sus límites.
"""
tono = "casual"
apodo = ""            # cómo te llama ({apodo} en las frases)
muletillas = []       # se usan con {muletilla}

[mascota]
charla_cada = "40m"   # cada cuánto habla solo; "" lo desactiva

# Emociones: pon img/emociones/<emocion>.png (PNG con fondo transparente,
# todas del mismo tamaño). Para recortar fondos: mimus sprites -mod %[2]s <carpeta>
[emociones]
%[4]s
# Aspecto del cuadro de diálogo (todas las opciones en mods/base/mod.toml).
[estilo]
# acento = "#FF7FA8"
# fondo = "#FF1E1424"
# texto = "#FFF1F5"
# posicion = "abajo-derecha"
# sprite_alto = 180

# Efectos por emoción. Marcas incluidas: enojo, sudor, lineas, brillos,
# corazones, sorpresa (o pon las tuyas en img/marcas/).
# [efectos.enojada]
# sacudida = 14
# marca = "enojo"
# onomatopeya = "¡Grr!"

# Textos del menú del icono, el chat y los botones (valores actuales de base):
[textos]
%[5]s`, *nombre, id, *hereda, listaEmo.String(), textos.String())

	var frases strings.Builder
	frases.WriteString("# Frases de " + *nombre + ". Cada evento elige una al azar.\n")
	frases.WriteString("# Variables: {nombre} {apodo} {hora} {muletilla} y las del evento ({mensaje}, {tarea}, {proceso}, {ram}).\n")
	frases.WriteString("# Emoción por frase: { texto = \"...\", emocion = \"feliz\" }. Borra los eventos que quieras heredar.\n")
	for _, ev := range raiz.Eventos() {
		ej := raiz.Lineas(ev)
		fmt.Fprintf(&frases, "\n[%s]\nlineas = [\n", ev)
		for i, l := range ej {
			if i == 2 {
				break
			}
			fmt.Fprintf(&frases, "  %q,\n", l.Texto)
		}
		frases.WriteString("]\n")
	}

	leeme := fmt.Sprintf(`# %[1]s

Personaje para [Mimus](https://github.com/miguelacaceresrios/mimus). Identificador: `+"`%[2]s`"+`.

## Contenido

| Archivo | Contenido |
| --- | --- |
| `+"`mod.toml`"+` | Metadatos, personalidad, emociones, estilo, efectos y textos. |
| `+"`frases.toml`"+` | Frases por evento. |
| `+"`img/icono.png`"+` | Icono de la bandeja. |
| `+"`img/emociones/<emocion>.png`"+` | Un sprite por emoción. Opcional: `+"`<emocion>_parpadeo.png`"+`. |
| `+"`img/marcas/`"+` | Marcas propias (opcional). |

## Prueba

`+"```"+`powershell
mimus mod revisar %[2]s
mimus vista -mod %[2]s -emocion neutral prueba.png
mimus decir -mod %[2]s charla
`+"```"+`

## Distribución

`+"```"+`powershell
mimus mod empaquetar %[2]s
`+"```"+`

Instalación en otro equipo: `+"`mimus mod instalar %[2]s.zip`"+`.

## Créditos

- Autor:
- Licencia de las imágenes:

Documentación completa: [MODS.md](https://github.com/miguelacaceresrios/mimus/blob/master/MODS.md).
`, *nombre, id)

	archivos := map[string]string{"mod.toml": modToml, "frases.toml": frases.String(), "LEEME.md": leeme}
	for n, c := range archivos {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(c), 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("personaje creado en %s\n\n", dir)
	fmt.Println("siguientes pasos:")
	fmt.Println("  1. edita mod.toml (personalidad) y frases.toml")
	fmt.Printf("  2. pon sprites en img/emociones/ (o: mimus sprites -mod %s <carpeta>)\n", id)
	fmt.Printf("  3. mimus mod revisar %s\n", id)
	fmt.Printf("  4. elígelo en el menú del icono -> Personaje\n")
	return nil
}

// cmdModRevisar muestra los problemas de un mod.
func cmdModRevisar(args []string) error {
	id := modPorDefecto()
	if len(args) > 0 {
		id = args[0]
	}
	m, err := mod.Cargar(dirMods(), id)
	if err != nil {
		fmt.Println("✗", err)
		return fmt.Errorf("el mod no carga")
	}
	fmt.Printf("%s (%s) — herencia: %s\n", m.Nombre, m.ID, strings.Join(m.Cadena(), " -> "))
	fmt.Printf("emociones: %s\n\n", strings.Join(m.ListaEmociones(), ", "))
	av := m.Revisar()
	graves := 0
	for _, a := range av {
		if a.Grave {
			graves++
			fmt.Println("✗", a.Texto)
		}
	}
	for _, a := range av {
		if !a.Grave {
			fmt.Println("·", a.Texto)
		}
	}
	switch {
	case len(av) == 0:
		fmt.Println("✓ todo en orden")
	case graves == 0:
		fmt.Println("\n✓ sin errores; lo de arriba son sugerencias")
	default:
		return fmt.Errorf("%d error(es)", graves)
	}
	return nil
}

// sugerencias: cuándo usar cada emoción, para orientar a Claude.
var sugerencias = map[string]string{
	"neutral":     "aviso normal, informativo",
	"feliz":       "algo salió bien: build verde, tarea completada",
	"triste":      "se perdió algo: alarma perdida, trabajo descartado",
	"enojada":     "algo falló: build roto, proceso caído, test rojo",
	"sorprendida": "algo inesperado: evento raro, resultado imprevisto",
	"preocupada":  "algo pinta mal pero aún no falla: RAM alta, deadline cerca",
	"orgullosa":   "un logro grande: release, refactor limpio, tests al 100 %",
}

func ordenar(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
