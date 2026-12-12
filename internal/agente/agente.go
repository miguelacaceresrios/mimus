// Paquete agente: el bucle en segundo plano. Revisa alarmas y tareas, vigila
// procesos y hace charlar al personaje, gastando casi nada en reposo.
package agente

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"strings"
	"time"

	"mimus/internal/estado"
	"mimus/internal/sistema"
)

const (
	tick        = 15 * time.Second
	tolerancia  = 2 * time.Minute
	pausaRAM    = 15 * time.Minute // no repetir el aviso de RAM antes de esto
	cadaProceso = 2                // revisa procesos cada 2 ticks (30 s)
)

// Vigilancia define un proceso a vigilar (en mimus.toml).
type Vigilancia struct {
	Proceso  string  `toml:"proceso"`    // p. ej. "obs64.exe"
	RAMMaxMB float64 `toml:"ram_max_mb"` // 0 = no vigilar RAM
}

// Opciones del agente.
type Opciones struct {
	Almacen *estado.Almacen
	Vigilar []Vigilancia
	Charla  time.Duration // 0 = sin charla
	// Decir pide al personaje que hable de un evento.
	Decir func(evento string, vars map[string]string)
	Log   *log.Logger
}

// Franja da el momento del día: manana, tarde o noche.
func Franja(t time.Time) string {
	switch h := t.Hour(); {
	case h >= 6 && h < 12:
		return "manana"
	case h >= 12 && h < 20:
		return "tarde"
	default:
		return "noche"
	}
}

// Correr ejecuta el agente hasta que se cancele ctx.
func Correr(ctx context.Context, o Opciones) error {
	o.Decir("saludo.inicio", nil)
	t := time.NewTicker(tick)
	defer t.Stop()

	var charla <-chan time.Time
	programarCharla := func() {
		if o.Charla > 0 {
			// ±25 % de azar para que no hable como un reloj.
			charla = time.After(time.Duration(float64(o.Charla) * (0.75 + rand.Float64()*0.5)))
		}
	}
	programarCharla()

	v := vigia{o: o, visto: map[string]bool{}, avisoRAM: map[string]time.Time{}}
	o.revisar(time.Now())
	v.revisar(time.Now())
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			return nil
		case ahora := <-charla:
			o.Decir("charla."+Franja(ahora), nil)
			programarCharla()
		case ahora := <-t.C:
			o.revisar(ahora)
			if n%cadaProceso == 0 {
				v.revisar(ahora)
			}
		}
	}
}

func (o Opciones) revisar(ahora time.Time) {
	var eventos []estado.Evento
	err := o.Almacen.Modificar(func(e *estado.Estado) error {
		eventos = e.Revisar(ahora, tolerancia)
		return nil
	})
	if err != nil {
		o.Log.Println("estado:", err)
		return
	}
	for _, ev := range eventos {
		o.Decir(ev.Nombre, ev.Vars)
	}
}

type vigia struct {
	o        Opciones
	visto    map[string]bool
	avisoRAM map[string]time.Time
}

func (v *vigia) revisar(ahora time.Time) {
	if len(v.o.Vigilar) == 0 {
		return
	}
	procs, err := sistema.Procesos()
	if err != nil {
		v.o.Log.Println("procesos:", err)
		return
	}
	for _, w := range v.o.Vigilar {
		nombre := strings.ToLower(w.Proceso)
		mb, corre := procs[nombre]
		if v.visto[nombre] && !corre {
			v.o.Decir("proceso.caido", map[string]string{"proceso": w.Proceso})
		}
		v.visto[nombre] = corre
		if corre && w.RAMMaxMB > 0 && mb > w.RAMMaxMB && ahora.Sub(v.avisoRAM[nombre]) > pausaRAM {
			v.avisoRAM[nombre] = ahora
			v.o.Decir("proceso.ram_alta", map[string]string{"proceso": w.Proceso, "ram": fmt.Sprintf("%.0f MB", mb)})
		}
	}
}
