package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"mimus/internal/aviso"
)

// Entrada del historial de avisos.
type Entrada struct {
	Hora    time.Time `json:"hora"`
	Mod     string    `json:"mod"`
	Nombre  string    `json:"nombre"`
	Emocion string    `json:"emocion"`
	Texto   string    `json:"texto"`
}

const maxHistorial = 200

var muHistorial sync.Mutex

func rutaHistorial() string { return filepath.Join(dirDatos(), "historial.jsonl") }

// anotar agrega un aviso al historial y lo recorta a las últimas entradas.
func anotar(e Entrada) {
	muHistorial.Lock()
	defer muHistorial.Unlock()
	if e.Hora.IsZero() {
		e.Hora = time.Now()
	}
	todas := leerHistorial()
	todas = append(todas, e)
	if len(todas) > maxHistorial {
		todas = todas[len(todas)-maxHistorial:]
	}
	if err := os.MkdirAll(dirDatos(), 0o755); err != nil {
		return
	}
	tmp := rutaHistorial() + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return
	}
	enc := json.NewEncoder(f)
	for _, x := range todas {
		enc.Encode(x)
	}
	if f.Close() == nil {
		os.Rename(tmp, rutaHistorial())
	}
}

// leerHistorial devuelve las entradas guardadas, de la más vieja a la más nueva.
func leerHistorial() []Entrada {
	f, err := os.Open(rutaHistorial())
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []Entrada
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var e Entrada
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.Texto != "" {
			out = append(out, e)
		}
	}
	return out
}

// cmdHistorial abre la ventana con los últimos avisos (o los imprime con -consola).
func cmdHistorial(args []string) error {
	consola := len(args) > 0 && args[0] == "-consola"
	todas := leerHistorial()
	if consola {
		for _, e := range todas {
			fmt.Printf("%s  %-10s %s\n", e.Hora.Format("02/01 15:04"), e.Nombre, e.Texto)
		}
		return nil
	}
	m, err := cargarMod(modPorDefecto())
	if err != nil {
		return err
	}
	if len(todas) > 60 {
		todas = todas[len(todas)-60:]
	}
	var av []aviso.Aviso
	for _, e := range todas {
		hora := e.Hora.Format("15:04")
		if e.Hora.YearDay() != time.Now().YearDay() {
			hora = e.Hora.Format("02/01 15:04")
		}
		if e.Mod != m.ID {
			hora += " · " + e.Nombre
		}
		av = append(av, aviso.Aviso{Hora: hora, Texto: e.Texto})
	}
	return m.VerHistorial(av)
}
