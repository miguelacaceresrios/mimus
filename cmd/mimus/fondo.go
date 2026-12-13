package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"mimus/internal/agente"
	"mimus/internal/aviso"
	"mimus/internal/estado"
	"mimus/internal/mod"
	"mimus/internal/sistema"
)

func contextoBase() context.Context { return context.Background() }

// exeFondo prefiere mimusw.exe (sin consola) si está junto al ejecutable.
func exeFondo() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	w := filepath.Join(filepath.Dir(exe), "mimusw.exe")
	if _, err := os.Stat(w); err == nil {
		return w, nil
	}
	return exe, nil
}

func cmdFondo(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "detener":
			ok, err := sistema.Detener(dirDatos())
			if err != nil {
				return err
			}
			if ok {
				fmt.Println("agente detenido")
			} else {
				fmt.Println("el agente no estaba corriendo")
			}
			return nil
		case "estado":
			if pid, ok := sistema.AgenteActivo(dirDatos()); ok {
				fmt.Println("agente activo, pid", pid)
			} else {
				fmt.Println("agente detenido")
			}
			return nil
		}
	}

	fs := flag.NewFlagSet("fondo", flag.ExitOnError)
	id := fs.String("mod", modPorDefecto(), "personaje")
	separar := fs.Bool("separar", false, "seguir en segundo plano y liberar la consola")
	consola := fs.Bool("consola", false, "imprimir en vez de mostrar diálogos")
	cada := fs.Duration("cada", 0, "cada cuánto charla (por defecto, lo del mod)")
	tras := fs.Int("tras", 0, "esperar a que termine este pid (cambio de personaje)")
	fs.Parse(args)

	for i := 0; *tras > 0 && i < 50 && sistema.Vivo(*tras); i++ {
		time.Sleep(200 * time.Millisecond)
	}

	if pid, ok := sistema.AgenteActivo(dirDatos()); ok {
		return fmt.Errorf("el agente ya está corriendo (pid %d); usa: mimus fondo detener", pid)
	}
	m, err := cargarMod(*id)
	if err != nil {
		return err
	}
	cfg, err := leerConfig()
	if err != nil {
		return fmt.Errorf("mimus.toml: %w", err)
	}

	if *separar {
		exe, err := exeFondo()
		if err != nil {
			return err
		}
		if err := sistema.Separar(exe, "fondo", "-mod", m.ID); err != nil {
			return err
		}
		fmt.Printf("%s queda en segundo plano. Para pararlo: mimus fondo detener\n", m.Nombre)
		return nil
	}

	alm, err := almacen()
	if err != nil {
		return err
	}
	if err := sistema.GuardarPID(alm.Dir()); err != nil {
		return err
	}
	defer sistema.BorrarPID(alm.Dir())

	logger := log.New(escritorLog(), "", log.LstdFlags)
	// Los diálogos anotan en el mismo registro si llegaron a mostrarse.
	os.Setenv("MIMUS_REGISTRO", filepath.Join(dirDatos(), "mimus.log"))
	charla := m.IntervaloCharla()
	if *cada > 0 {
		charla = *cada
	}
	if cfg.Charla != nil && !*cfg.Charla {
		charla = 0
	}

	// Los diálogos salen de uno en uno para que no se encimen.
	cola := make(chan func(), 32)
	go func() {
		for f := range cola {
			f()
		}
	}()
	s := salida{m: m, consola: *consola, esperar: true}
	// No molestar: la charla se descarta; lo importante (alarmas, tareas,
	// procesos) espera y sale cuando estés libre.
	var retenidos []func()
	var mu sync.Mutex
	retener := func(f func()) {
		mu.Lock()
		defer mu.Unlock()
		if len(retenidos) < 20 {
			retenidos = append(retenidos, f)
		}
	}
	go func() {
		for range time.Tick(20 * time.Second) {
			if ocupado, _ := noMolestar(); ocupado {
				continue
			}
			mu.Lock()
			pend := retenidos
			retenidos = nil
			mu.Unlock()
			for _, f := range pend {
				cola <- f
			}
		}
	}()

	var decir func(evento string, vars map[string]string)
	decir = func(evento string, vars map[string]string) {
		if ocupado, motivo := noMolestar(); ocupado {
			if evento == "charla" || strings.HasPrefix(evento, "charla.") || evento == "saludo.inicio" {
				logger.Printf("no molestar (%s): se omite %s", motivo, evento)
				return
			}
			logger.Printf("no molestar (%s): %s queda en espera", motivo, evento)
			retener(func() { decir(evento, vars) })
			return
		}
		l, ok := m.Decir(evento, vars)
		if !ok {
			logger.Printf("%s no tiene frases para %q", m.ID, evento)
			return
		}
		select {
		case cola <- func() {
			if s.consola {
				fmt.Printf("%s %s [%s]: %s\n", time.Now().Format("15:04"), m.Nombre, l.Emocion, l.Texto)
				return
			}
			anotar(Entrada{Mod: m.ID, Nombre: m.Nombre, Emocion: l.Emocion, Texto: l.Texto})
			opciones, elegir := elecciones(m, alm, evento, vars)
			if len(opciones) == 0 {
				if err := m.Hablar(l.Texto, l.Emocion, true); err != nil {
					logger.Println("diálogo:", err)
				}
				return
			}
			i, err := m.Preguntar(l.Texto, l.Emocion, opciones)
			if err != nil {
				logger.Println("diálogo:", err)
				return
			}
			if i >= 0 {
				if err := elegir(i); err != nil {
					logger.Println("opción:", err)
				} else {
					logger.Printf("%s: elegido %q", evento, opciones[i])
				}
			}
		}:
		default:
			logger.Println("cola de avisos llena, se descarta:", l.Texto)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Icono junto al reloj: clic = que hable. Los textos vienen del mod (con
	// valores de base) y el submenú lista todos los personajes instalados.
	if !s.consola {
		hablar := m.Texto("menu.hablar", "Hablar con {nombre}")
		hablar = strings.ReplaceAll(hablar, "{nombre}", m.Nombre)
		escribir := m.Texto("menu.escribir", "Escribirle a Claude…")
		pendientes := m.Texto("menu.pendientes", "Pendientes")
		grupo := m.Texto("menu.personaje", "Personaje")
		salir := m.Texto("menu.salir", "Salir")
		ajustes := m.Texto("menu.ajustes", "Ajustes…")
		verHistorial := m.Texto("menu.historial", "Historial…")
		opciones := []string{hablar, escribir, pendientes, verHistorial}
		personajes := map[string]string{} // texto del menú -> id
		if metas, err := mod.Listar(dirMods()); err == nil && len(metas) > 1 {
			for _, mt := range metas {
				if mt.ID == "base" {
					continue
				}
				etiqueta := mt.Nombre
				if etiqueta == "" {
					etiqueta = mt.ID
				}
				personajes[grupo+">"+etiqueta] = mt.ID
				marca := ""
				if mt.ID == m.ID {
					marca = "*"
				}
				opciones = append(opciones, marca+grupo+">"+etiqueta)
			}
		}
		silencio := m.Texto("menu.silencio", "No molestar")
		silencio1h := silencio + ">" + m.Texto("menu.silencio_1h", "Durante 1 hora")
		silencioManana := silencio + ">" + m.Texto("menu.silencio_manana", "Hasta mañana")
		reactivarTxt := silencio + ">" + m.Texto("menu.reactivar", "Volver a avisar")
		opciones = append(opciones, silencio1h, silencioManana, reactivarTxt)
		opciones = append(opciones, "-", ajustes, salir)
		icono, _ := m.Recurso("img/icono.png")
		if icono != "" {
			icono, _ = filepath.Abs(icono)
		}
		colores := aviso.ColoresMenu{Fondo: m.Estilo.Fondo, Texto: m.Estilo.Texto, Acento: m.Estilo.Acento}
		if b, err := aviso.NuevaBandeja(m.Nombre, icono, opciones, colores); err != nil {
			logger.Println("bandeja:", err)
		} else {
			defer b.Cerrar()
			go func() {
				for ev := range b.Eventos {
					if id, ok := personajes[ev]; ok {
						if id == m.ID {
							continue
						}
						if err := cambiarPersonaje(id); err != nil {
							logger.Println("cambiar personaje:", err)
							continue
						}
						logger.Printf("cambio de personaje: %s -> %s", m.ID, id)
						stop()
						continue
					}
					switch ev {
					case "clic", hablar:
						decir("charla", nil)
					case escribir, "atajo":
						// Proceso aparte: el chat no bloquea los avisos.
						if exe, err := exeFondo(); err != nil {
							logger.Println("chat:", err)
						} else if err := exec.Command(exe, "chat", "-mod", m.ID).Start(); err != nil {
							logger.Println("chat:", err)
						}
					case silencio1h, silencioManana:
						hasta := time.Now().Add(time.Hour)
						if ev == silencioManana {
							hasta = mananaALas(8)
						}
						if err := silenciar(hasta); err != nil {
							logger.Println("silencio:", err)
						} else {
							logger.Println("no molestar hasta", hasta.Format("02/01 15:04"))
						}
					case reactivarTxt:
						if err := reactivar(); err != nil {
							logger.Println("silencio:", err)
						} else {
							logger.Println("no molestar desactivado")
						}
					case verHistorial:
						if exe, err := exeFondo(); err != nil {
							logger.Println("historial:", err)
						} else if err := exec.Command(exe, "historial").Start(); err != nil {
							logger.Println("historial:", err)
						}
					case ajustes:
						// Proceso aparte: al guardar reinicia este agente.
						if exe, err := exeFondo(); err != nil {
							logger.Println("ajustes:", err)
						} else if err := exec.Command(exe, "ajustes").Start(); err != nil {
							logger.Println("ajustes:", err)
						}
					case pendientes:
						texto := resumenCorto(alm)
						cola <- func() {
							anotar(Entrada{Mod: m.ID, Nombre: m.Nombre, Emocion: "neutral", Texto: texto})
							if err := m.Hablar(texto, "neutral", true); err != nil {
								logger.Println("diálogo:", err)
							}
						}
					case salir:
						logger.Println("cerrado desde la bandeja")
						stop()
					default:
						logger.Printf("bandeja: opción no reconocida %q", ev)
					}
				}
			}()
		}
	}
	logger.Printf("agente iniciado con %s (charla %v, %d procesos vigilados)", m.ID, charla, len(cfg.Vigilar))
	return agente.Correr(ctx, agente.Opciones{
		Almacen: alm, Vigilar: cfg.Vigilar, Charla: charla, Decir: decir, Log: logger,
	})
}

// cambiarPersonaje guarda el mod elegido en mimus.toml, actualiza el arranque
// con Windows si estaba activo y lanza un agente nuevo que espera a que este
// termine.
// cambiarPersonaje lo usa el propio agente: guarda y se relanza tras salir.
func cambiarPersonaje(id string) error {
	if err := guardarPersonaje(id); err != nil {
		return err
	}
	return relanzar(id, os.Getpid())
}

// guardarPersonaje escribe mod = "id" en mimus.toml.
func guardarPersonaje(id string) error {
	ruta := filepath.Join(raiz(), "mimus.toml")
	b, err := os.ReadFile(ruta)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	linea := regexp.MustCompile(`(?m)^mod\s*=.*$`)
	nuevo := fmt.Sprintf("mod = %q", id)
	if linea.Match(b) {
		b = linea.ReplaceAll(b, []byte(nuevo))
	} else {
		b = append([]byte(nuevo+"\n"), b...)
	}
	return os.WriteFile(ruta, b, 0o644)
}

// cambiarGlobal cambia de personaje desde fuera del agente (MCP): guarda la
// elección y, si el agente está corriendo, lo reinicia con el nuevo.
func cambiarGlobal(id string) error {
	pid, corriendo := sistema.AgenteActivo(dirDatos())
	if err := guardarPersonaje(id); err != nil {
		return err
	}
	if !corriendo {
		return nil
	}
	if _, err := sistema.Detener(dirDatos()); err != nil {
		return err
	}
	return relanzar(id, pid)
}

// relanzar actualiza el arranque con Windows y abre el agente con id cuando
// termine el proceso tras.
func relanzar(id string, tras int) error {
	exe, err := exeFondo()
	if err != nil {
		return err
	}
	if _, ok := sistema.Inicio(); ok {
		if err := sistema.ActivarInicio(fmt.Sprintf(`"%s" fondo`, exe)); err != nil {
			return err
		}
	}
	return sistema.Separar(exe, "fondo", "-mod", id, "-tras", strconv.Itoa(tras))
}

// resumenCorto cuenta lo pendiente en una frase para el diálogo.
func resumenCorto(alm *estado.Almacen) string {
	e, err := alm.Leer()
	if err != nil {
		return "No pude leer tus pendientes..."
	}
	var tareas []string
	for _, t := range e.Tareas {
		if !t.Hecha {
			tareas = append(tareas, t.Texto)
		}
	}
	var b strings.Builder
	switch len(tareas) {
	case 0:
		b.WriteString("No tienes tareas pendientes.")
	case 1:
		b.WriteString("Te queda una tarea: " + tareas[0] + ".")
	default:
		if len(tareas) > 4 {
			tareas = append(tareas[:4], "…")
		}
		b.WriteString("Te quedan estas tareas: " + strings.Join(tareas, ", ") + ".")
	}
	var prox *estado.Alarma
	for i := range e.Alarmas {
		if a := &e.Alarmas[i]; a.Activa && (prox == nil || a.Proxima.Before(prox.Proxima)) {
			prox = a
		}
	}
	if prox != nil {
		b.WriteString("||Tu próxima alarma es a las " + prox.Proxima.Format("15:04"))
		if prox.Mensaje != "" {
			b.WriteString(": " + prox.Mensaje)
		}
		b.WriteString(".")
	}
	return b.String()
}

// elecciones da los botones de respuesta de un evento (como en una novela
// visual) y qué hacer con cada uno. Sin opciones, el diálogo es normal.
func elecciones(m *mod.Mod, alm *estado.Almacen, evento string, vars map[string]string) ([]string, func(int) error) {
	switch evento {
	case "alarma.disparo", "alarma.perdida":
		return []string{m.Texto("eleccion.listo", "Listo"), m.Texto("eleccion.otra_vez", "Otra vez en 5 min")}, func(i int) error {
			if i != 1 {
				return nil
			}
			return alm.Modificar(func(e *estado.Estado) error {
				e.NuevaAlarmaEn(time.Now().Add(5*time.Minute), vars["texto"])
				return nil
			})
		}
	case "tarea.vence":
		id := vars["id"]
		if id == "" {
			return nil, nil
		}
		return []string{m.Texto("eleccion.hecha", "Hecha"), m.Texto("eleccion.posponer", "En 30 min")}, func(i int) error {
			return alm.Modificar(func(e *estado.Estado) error {
				if i == 0 {
					e.Completar(id)
				} else {
					e.PosponerTarea(id, time.Now().Add(30*time.Minute))
				}
				return nil
			})
		}
	}
	return nil, nil
}

// escritorLog escribe siempre en datos/mimus.log (recortado al pasar de 1 MB)
// y además en la consola si hay una.
func escritorLog() io.Writer {
	p := filepath.Join(dirDatos(), "mimus.log")
	if st, err := os.Stat(p); err == nil && st.Size() > 1<<20 {
		os.Remove(p)
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return os.Stderr
	}
	if hayConsola() {
		return io.MultiWriter(f, os.Stderr)
	}
	return f
}

func hayConsola() bool {
	st, err := os.Stderr.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func cmdInicio(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("uso: mimus inicio activar | desactivar | estado")
	}
	switch args[0] {
	case "activar":
		exe, err := exeFondo()
		if err != nil {
			return err
		}
		if filepath.Base(exe) != "mimusw.exe" {
			fmt.Fprintln(os.Stderr, "aviso: no encontré mimusw.exe; al iniciar sesión se verá una consola.")
			fmt.Fprintln(os.Stderr, "  compílalo con: go build -ldflags -H=windowsgui -o bin/mimusw.exe ./cmd/mimus")
		}
		cmd := fmt.Sprintf(`"%s" fondo`, exe)
		if err := sistema.ActivarInicio(cmd); err != nil {
			return err
		}
		fmt.Println("Mimus arrancará al iniciar sesión:", cmd)
		return nil
	case "desactivar":
		if err := sistema.DesactivarInicio(); err != nil {
			return err
		}
		fmt.Println("Mimus ya no arranca con Windows")
		return nil
	case "estado":
		if c, ok := sistema.Inicio(); ok {
			fmt.Println("arranca con Windows:", c)
		} else {
			fmt.Println("no arranca con Windows")
		}
		return nil
	}
	return fmt.Errorf("uso: mimus inicio activar | desactivar | estado")
}

// cmdAbrir es lo que hace un doble clic: arranca el agente o, si ya está
// corriendo, abre el chat con el personaje activo.
func cmdAbrir() error {
	exe, err := exeFondo()
	if err != nil {
		return err
	}
	if _, ok := sistema.AgenteActivo(dirDatos()); ok {
		return sistema.Separar(exe, "chat", "-mod", modActivo(""))
	}
	return sistema.Separar(exe, "fondo")
}
