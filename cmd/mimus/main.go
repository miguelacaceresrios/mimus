// Comando mimus: punto de entrada del agente.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"mimus/internal/agente"
	"mimus/internal/estado"
	"mimus/internal/mcp"
	"mimus/internal/mod"
	"mimus/internal/sprite"
)

const version = "0.2.0"

const uso = `uso:
  mimus fondo [-mod id] [-separar] [-consola]  agente completo (alarmas, tareas, procesos, charla)
  mimus fondo detener | estado
  mimus inicio activar | desactivar | estado   arrancar con Windows en segundo plano

  mimus abrir                    arranca Mimus; si ya está abierto, abre el chat
  mimus instalar [-sin-inicio] [-no-abrir]   instala en %LOCALAPPDATA%\Mimus y lo arranca
  mimus desinstalar [-todo]

  mimus alarma [-repetir diaria|laborables] <HH:MM> [mensaje]
  mimus alarma -en 25m [mensaje]
  mimus tarea [-en 2h | -vence "2026-12-10 18:00"] <texto>
  mimus pendientes                             alarmas y tareas
  mimus hecha <id>  |  mimus borrar <id>

  mimus decir [-mod id] [-consola] [-toast] [-esperar] [-emocion e] <evento> [clave=valor ...]
  mimus mods  |  mimus info [-mod id]
  mimus mod instalar [-reemplazar] <archivo.zip | https://...>
  mimus mod empaquetar <id> [salida.zip]
  mimus sprite [-tolerancia 24] [-desvanecer 40] <entrada> <salida.png>   quita fondo liso y recorta
  mimus vista [-mod id] [-emocion e] [-texto "..."] <salida.png>   vista previa del diálogo
  mimus mcp [-mod id]                          servidor MCP por stdio para Claude
  mimus version

Las opciones van antes de los argumentos. Configuración opcional en mimus.toml
(junto a la carpeta mods): personaje por defecto y procesos a vigilar.`

func main() {
	if err := ejecutar(os.Args[1:]); err != nil {
		registrar("mimus: " + err.Error())
		os.Exit(1)
	}
}

func ejecutar(args []string) error {
	if len(args) == 0 && !hayConsola() {
		// Doble clic en mimusw.exe: abrir Mimus sin más.
		return cmdAbrir()
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, uso)
		os.Exit(2)
	}
	resto := args[1:]
	switch args[0] {
	case "version":
		fmt.Println("mimus", version)
		return nil
	case "fondo", "mascota":
		return cmdFondo(resto)
	case "abrir":
		return cmdAbrir()
	case "instalar":
		return cmdInstalar(resto)
	case "desinstalar":
		return cmdDesinstalar(resto)
	case "inicio":
		return cmdInicio(resto)
	case "alarma":
		return cmdAlarma(resto)
	case "tarea":
		return cmdTarea(resto)
	case "pendientes":
		return cmdPendientes()
	case "hecha":
		return cmdHecha(resto)
	case "borrar":
		return cmdBorrar(resto)
	case "sprite":
		return cmdSprite(resto)
	case "sprites":
		return cmdSprites(resto)
	case "chat":
		return cmdChat(resto)
	case "ajustes":
		return cmdAjustes(resto)
	case "historial":
		return cmdHistorial(resto)
	case "vista":
		return cmdVista(resto)
	case "mods":
		return cmdMods()
	case "info":
		return cmdInfo(resto)
	case "decir":
		return cmdDecir(resto)
	case "mod":
		return cmdMod(resto)
	case "mcp":
		fs := flag.NewFlagSet("mcp", flag.ExitOnError)
		id := fs.String("mod", modPorDefecto(), "personaje")
		fs.Parse(resto)
		alm, err := almacen()
		if err != nil {
			return err
		}
		srv, err := mcp.Nuevo(dirMods(), modActivo(*id), version, alm)
		if err != nil {
			return err
		}
		srv.Activo = func() string { return modActivo("") }
		srv.Cambiar = cambiarGlobal
		srv.Silencio = noMolestar
		return srv.Servir(os.Stdin, os.Stdout)
	}
	fmt.Fprintln(os.Stderr, uso)
	os.Exit(2)
	return nil
}

// --- rutas y configuración ---

func dirMods() string {
	if d := os.Getenv("MIMUS_DIR"); d != "" {
		return abs(d)
	}
	if st, err := os.Stat("mods"); err == nil && st.IsDir() {
		if _, err := os.Stat(filepath.Join("mods", mod.Base, "mod.toml")); err == nil {
			return abs("mods")
		}
	}
	if exe, err := os.Executable(); err == nil {
		// Junto al ejecutable o un nivel arriba (bin/mimus.exe -> ./mods).
		for _, d := range []string{filepath.Dir(exe), filepath.Dir(filepath.Dir(exe))} {
			if st, err := os.Stat(filepath.Join(d, "mods")); err == nil && st.IsDir() {
				return filepath.Join(d, "mods")
			}
		}
	}
	return abs("mods")
}

func abs(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

// raiz es la carpeta que contiene mods/, mimus.toml y datos/.
func raiz() string { return filepath.Dir(dirMods()) }

func dirDatos() string { return filepath.Join(raiz(), "datos") }

func almacen() (*estado.Almacen, error) { return estado.Abrir(dirDatos()) }

// Config es mimus.toml.
type Config struct {
	Mod     string              `toml:"mod"`
	Charla  *bool               `toml:"charla"`
	Vigilar []agente.Vigilancia `toml:"vigilar"`

	// Ajustes que pisan los del personaje (vacío = lo que diga el mod).
	Posicion   string `toml:"posicion"`    // abajo-derecha, abajo-centro...
	Tamano     string `toml:"tamano"`      // pequeno | novela
	CharlaCada string `toml:"charla_cada"` // "30m", "1h"...
	// Silencio fijo cada día, p. ej. "23:00-08:00".
	HorasTranquilas string `toml:"horas_tranquilas"`
}

// Tamaños predefinidos del diálogo.
var tamanos = map[string]struct{ ancho, caja, sprite, texto float64 }{
	"pequeno": {430, 92, 180, 13.5},
	"novela":  {900, 150, 420, 18},
}

// cargarMod carga un personaje con los ajustes de mimus.toml aplicados.
func cargarMod(id string) (*mod.Mod, error) {
	m, err := mod.Cargar(dirMods(), id)
	if err != nil {
		return nil, err
	}
	cfg, err := leerConfig()
	if err != nil {
		return m, nil // un mimus.toml roto no impide usar el personaje
	}
	if cfg.Posicion != "" {
		m.Estilo.Posicion = cfg.Posicion
		if cfg.Posicion == "abajo-centro" {
			m.Estilo.SpriteLado = "izquierda"
		}
	}
	if t, ok := tamanos[cfg.Tamano]; ok {
		m.Estilo.Ancho, m.Estilo.CajaAlto, m.Estilo.SpriteAlto, m.Estilo.TamTexto = t.ancho, t.caja, t.sprite, t.texto
	}
	if cfg.CharlaCada != "" {
		m.Mascota.CharlaCada = cfg.CharlaCada
	}
	return m, nil
}

func leerConfig() (Config, error) {
	var c Config
	_, err := toml.DecodeFile(filepath.Join(raiz(), "mimus.toml"), &c)
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	return c, err
}

// modActivo devuelve el personaje que eligió el usuario (mimus.toml). Manda
// sobre el -mod de hooks y MCP para que solo haya un personaje a la vez;
// "pedido" solo se usa si mimus.toml no fija ninguno o con MIMUS_MOD.
func modActivo(pedido string) string {
	if m := os.Getenv("MIMUS_MOD"); m != "" {
		return m
	}
	if c, err := leerConfig(); err == nil && c.Mod != "" {
		return c.Mod
	}
	if pedido != "" {
		return pedido
	}
	return mod.Base
}

func modPorDefecto() string {
	if m := os.Getenv("MIMUS_MOD"); m != "" {
		return m
	}
	if c, err := leerConfig(); err == nil && c.Mod != "" {
		return c.Mod
	}
	return mod.Base
}

// registrar escribe en stderr y, si no hay consola (mimusw.exe), en datos/mimus.log.
func registrar(linea string) {
	fmt.Fprintln(os.Stderr, linea)
	if hayConsola() {
		return
	}
	os.MkdirAll(dirDatos(), 0o755)
	if f, err := os.OpenFile(filepath.Join(dirDatos(), "mimus.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), linea)
		f.Close()
	}
}

// --- hablar ---

// salida decide si el personaje habla por diálogo, toast o consola.
type salida struct {
	m       *mod.Mod
	consola bool
	emocion string // fuerza una emoción concreta
	toast   bool   // fuerza notificación de Windows en vez de diálogo
	esperar bool   // espera a que se cierre el diálogo
}

func (s salida) hablar(evento string, vars map[string]string) error {
	l, ok := s.m.Decir(evento, vars)
	if !ok {
		return fmt.Errorf("%s no tiene frases para %q", s.m.ID, evento)
	}
	texto, emocion := l.Texto, l.Emocion
	if s.emocion != "" {
		emocion = s.emocion
	}
	if s.consola {
		etiqueta := ""
		if emocion != "" {
			etiqueta = " [" + emocion + "]"
		}
		fmt.Printf("%s %s%s: %s\n", time.Now().Format("15:04"), s.m.Nombre, etiqueta, texto)
		return nil
	}
	if s.toast {
		s.m.Estilo.Salida = "toast"
	}
	anotar(Entrada{Mod: s.m.ID, Nombre: s.m.Nombre, Emocion: emocion, Texto: texto})
	if err := s.m.Hablar(texto, emocion, s.esperar); err != nil {
		// Si el pop-up falla, el aviso no se pierde: sale por consola.
		fmt.Printf("%s: %s\n", s.m.Nombre, texto)
		return fmt.Errorf("pop-up: %w", err)
	}
	return nil
}

// --- personajes ---

func cmdMods() error {
	ms, err := mod.Listar(dirMods())
	if err != nil {
		return err
	}
	for _, m := range ms {
		hereda := m.Hereda
		if hereda == "" && m.ID != mod.Base {
			hereda = mod.Base
		}
		if hereda != "" {
			hereda = "  <- " + hereda
		}
		fmt.Printf("%-16s %-20s %s%s\n", m.ID, m.Nombre, m.Version, hereda)
	}
	return nil
}

func cmdInfo(args []string) error {
	fs := flag.NewFlagSet("info", flag.ExitOnError)
	id := fs.String("mod", modPorDefecto(), "personaje")
	fs.Parse(args)
	m, err := cargarMod(*id)
	if err != nil {
		return err
	}
	fmt.Printf("%s (%s) v%s\n", m.Nombre, m.ID, m.Version)
	fmt.Println("herencia:", strings.Join(m.Cadena(), " -> "))
	if m.Personaje.Descripcion != "" {
		fmt.Println("\n" + strings.TrimSpace(m.Rellenar(m.Personaje.Descripcion, nil)) + "\n")
	}
	if m.Personaje.Tono != "" {
		fmt.Println("tono:", m.Personaje.Tono)
	}
	if d := m.IntervaloCharla(); d > 0 {
		fmt.Println("charla cada:", d)
	}
	if es := m.ListaEmociones(); len(es) > 0 {
		fmt.Println("emociones:")
		for _, e := range es {
			img := "sin imagen"
			if p, ok := m.Imagen(e); ok && strings.Contains(filepath.ToSlash(p), "/emociones/") {
				img = "con imagen"
			}
			fmt.Printf("  %-12s %-11s %s\n", e, img, m.Emociones[e])
		}
	}
	fmt.Println("eventos propios:", strings.Join(m.Eventos(), ", "))
	return nil
}

func cmdDecir(args []string) error {
	fs := flag.NewFlagSet("decir", flag.ExitOnError)
	id := fs.String("mod", modPorDefecto(), "personaje")
	consola := fs.Bool("consola", false, "imprimir en vez de pop-up")
	emocion := fs.String("emocion", "", "forzar una emoción (expresión)")
	toast := fs.Bool("toast", false, "usar notificación de Windows en vez de diálogo")
	esperar := fs.Bool("esperar", false, "esperar a que se cierre el diálogo")
	fijo := fs.Bool("fijo", false, "usar -mod aunque el usuario haya elegido otro personaje")
	fs.Parse(args)
	if fs.NArg() < 1 {
		return fmt.Errorf("falta el evento, p. ej. mimus decir tarea.vence tarea=\"pagar luz\"")
	}
	vars := map[string]string{}
	for _, kv := range fs.Args()[1:] {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return fmt.Errorf("variable inválida %q, usa clave=valor", kv)
		}
		vars[k] = v
	}
	// Los avisos de los hooks son del momento: en "no molestar" se omiten.
	if ocupado, motivo := noMolestar(); ocupado && !*consola {
		fmt.Fprintf(os.Stderr, "no molestar (%s): se omite %s\n", motivo, fs.Arg(0))
		return nil
	}
	if !*fijo {
		*id = modActivo(*id)
	}
	m, err := cargarMod(*id)
	if err != nil {
		return err
	}
	return salida{m: m, consola: *consola, emocion: *emocion, toast: *toast, esperar: *esperar}.hablar(fs.Arg(0), vars)
}

func cmdMod(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("uso: mimus mod nuevo|revisar|instalar|empaquetar ...")
	}
	switch args[0] {
	case "nuevo":
		return cmdModNuevo(args[1:])
	case "revisar":
		return cmdModRevisar(args[1:])
	case "instalar":
		fs := flag.NewFlagSet("instalar", flag.ExitOnError)
		reemplazar := fs.Bool("reemplazar", false, "sobrescribir si ya existe")
		fs.Parse(args[1:])
		if fs.NArg() != 1 {
			return fmt.Errorf("uso: mimus mod instalar [-reemplazar] <archivo.zip | https://...>")
		}
		dir := dirMods()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		meta, err := mod.Instalar(contextoBase(), dir, fs.Arg(0), *reemplazar)
		if err != nil {
			return err
		}
		fmt.Printf("instalado %s (%s) v%s\n", meta.Nombre, meta.ID, meta.Version)
		if _, err := mod.Cargar(dir, meta.ID); err != nil {
			fmt.Fprintln(os.Stderr, "aviso:", err)
		}
		return nil
	case "empaquetar":
		if len(args) < 2 || len(args) > 3 {
			return fmt.Errorf("uso: mimus mod empaquetar <id> [salida.zip]")
		}
		out := args[1] + ".zip"
		if len(args) == 3 {
			out = args[2]
		}
		if err := mod.Empaquetar(dirMods(), args[1], out); err != nil {
			return err
		}
		fmt.Println("creado", out)
		return nil
	}
	return fmt.Errorf("subcomando desconocido %q", args[0])
}

func cmdSprite(args []string) error {
	fs := flag.NewFlagSet("sprite", flag.ExitOnError)
	tol := fs.Int("tolerancia", 24, "cuánto puede variar el fondo (0-255)")
	desv := fs.Int("desvanecer", 0, "difumina los últimos N px de abajo (para imágenes cortadas)")
	huecos := fs.Bool("huecos", false, "lista las zonas encerradas del color del fondo y guarda un diagnóstico en <salida>")
	borrar := fs.String("borrar", "", "números de zonas encerradas a borrar, p. ej. 2,3,5 (ver -huecos)")
	minArea := fs.Int("min", 150, "área mínima de una zona encerrada")
	fs.Parse(args)
	if fs.NArg() != 2 {
		return fmt.Errorf("uso: mimus sprite [-tolerancia 24] <entrada> <salida.png>")
	}
	img, err := sprite.Abrir(fs.Arg(0))
	if err != nil {
		return err
	}
	zonas := sprite.Zonas(img, *tol, *minArea)
	if *huecos {
		for _, z := range zonas {
			fmt.Printf("zona %2d  área %6d  (%d,%d)-(%d,%d)\n", z.N, z.Area, z.X0, z.Y0, z.X1, z.Y1)
		}
		if err := sprite.Guardar(fs.Arg(1), sprite.Diagnostico(img, zonas)); err != nil {
			return err
		}
		fmt.Println("diagnóstico en", fs.Arg(1), "- elige las zonas y usa -borrar")
		return nil
	}
	var extra []sprite.Zona
	if *borrar != "" {
		for _, t := range strings.Split(*borrar, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(t))
			if err != nil || n < 1 || n > len(zonas) {
				return fmt.Errorf("zona inválida %q (hay %d; usa -huecos para verlas)", t, len(zonas))
			}
			extra = append(extra, zonas[n-1])
		}
	}
	out := sprite.QuitarFondo(img, *tol, extra...)
	sprite.Desvanecer(out, *desv)
	if err := sprite.Guardar(fs.Arg(1), out); err != nil {
		return err
	}
	fmt.Printf("sprite %dx%d guardado en %s\n", out.Bounds().Dx(), out.Bounds().Dy(), fs.Arg(1))
	return nil
}

// cmdSprites procesa de una vez una carpeta de imágenes nombradas por emoción
// (feliz.png, triste.jpg, icono.png...) y las deja listas dentro del mod.
func cmdSprites(args []string) error {
	fs := flag.NewFlagSet("sprites", flag.ExitOnError)
	id := fs.String("mod", modPorDefecto(), "personaje")
	tol := fs.Int("tolerancia", 24, "cuánto puede variar el fondo (0-255)")
	desv := fs.Int("desvanecer", 0, "difumina los últimos N px de abajo")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return fmt.Errorf("uso: mimus sprites [-mod id] [-desvanecer 60] <carpeta>")
	}
	m, err := cargarMod(*id)
	if err != nil {
		return err
	}
	validas := map[string]bool{"icono": true}
	for _, e := range m.ListaEmociones() {
		validas[e] = true
	}
	entradas, err := os.ReadDir(fs.Arg(0))
	if err != nil {
		return err
	}
	hechas := 0
	for _, en := range entradas {
		ext := strings.ToLower(filepath.Ext(en.Name()))
		if en.IsDir() || (ext != ".png" && ext != ".jpg" && ext != ".jpeg") {
			continue
		}
		nombre := strings.ToLower(strings.TrimSuffix(en.Name(), filepath.Ext(en.Name())))
		if !validas[nombre] {
			fmt.Printf("  se salta %s: el nombre no es una emoción de %s\n", en.Name(), m.ID)
			continue
		}
		img, err := sprite.Abrir(filepath.Join(fs.Arg(0), en.Name()))
		if err != nil {
			fmt.Printf("  error con %s: %v\n", en.Name(), err)
			continue
		}
		out := sprite.QuitarFondo(img, *tol)
		sprite.Desvanecer(out, *desv)
		dest := filepath.Join(m.Dir, "img", "emociones", nombre+".png")
		if nombre == "icono" {
			dest = filepath.Join(m.Dir, "img", "icono.png")
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := sprite.Guardar(dest, out); err != nil {
			return err
		}
		fmt.Printf("  %s -> %s\n", en.Name(), dest)
		hechas++
	}
	fmt.Printf("%d sprites listos. Emociones válidas: icono, %s\n", hechas, strings.Join(m.ListaEmociones(), ", "))
	return nil
}

// cmdChat abre la ventana para escribirle a Claude a través del personaje.
func cmdChat(args []string) error {
	fs := flag.NewFlagSet("chat", flag.ExitOnError)
	id := fs.String("mod", modPorDefecto(), "personaje")
	probar := fs.String("probar", "", "manda este mensaje y muestra la respuesta en la consola (sin ventana)")
	fs.Parse(args)
	m, err := cargarMod(*id)
	if err != nil {
		return err
	}
	claude, err := buscarClaude()
	if err != nil {
		return err
	}
	dir := filepath.Join(dirDatos(), "chat")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if *probar != "" {
		return probarChat(m, claude, dir, *probar)
	}
	return m.Chat(claude, dir)
}

// buscarClaude encuentra el ejecutable de Claude Code: MIMUS_CLAUDE, el PATH
// o la instalación por defecto en ~/.local/bin.
func buscarClaude() (string, error) {
	if p := os.Getenv("MIMUS_CLAUDE"); p != "" {
		return p, nil
	}
	if p, err := exec.LookPath("claude"); err == nil {
		return p, nil
	}
	if h, err := os.UserHomeDir(); err == nil {
		p := filepath.Join(h, ".local", "bin", "claude.exe")
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no encontré Claude Code; instálalo o pon su ruta en MIMUS_CLAUDE")
}

func cmdVista(args []string) error {
	fs := flag.NewFlagSet("vista", flag.ExitOnError)
	id := fs.String("mod", modPorDefecto(), "personaje")
	emocion := fs.String("emocion", "neutral", "expresión")
	texto := fs.String("texto", "", "texto a mostrar (por defecto, una frase de charla)")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return fmt.Errorf("uso: mimus vista [-mod id] [-emocion e] [-texto \"...\"] <salida.png>")
	}
	m, err := cargarMod(*id)
	if err != nil {
		return err
	}
	t := *texto
	if t == "" {
		l, _ := m.Decir("charla", nil)
		t = l.Texto
	}
	salida := abs(fs.Arg(0))
	if err := m.Vista(t, *emocion, salida); err != nil {
		return err
	}
	fmt.Println("vista previa en", salida)
	return nil
}
