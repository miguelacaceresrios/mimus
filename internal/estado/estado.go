// Paquete estado: alarmas y tareas persistentes en un JSON local,
// compartido entre el agente en segundo plano, la CLI y el servidor MCP.
package estado

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Repeticiones válidas de una alarma.
const (
	Unica      = ""
	Diaria     = "diaria"
	Laborables = "laborables"
)

// Alarma suena a una hora; si se repite, se reprograma sola.
type Alarma struct {
	ID      string    `json:"id"`
	Hora    string    `json:"hora"` // HH:MM
	Repetir string    `json:"repetir,omitempty"`
	Mensaje string    `json:"mensaje,omitempty"`
	Proxima time.Time `json:"proxima"`
	Activa  bool      `json:"activa"`
}

// Tarea es un pendiente con fecha de vencimiento opcional.
type Tarea struct {
	ID      string     `json:"id"`
	Texto   string     `json:"texto"`
	Vence   *time.Time `json:"vence,omitempty"`
	Hecha   bool       `json:"hecha"`
	Avisada bool       `json:"avisada"`
	Creada  time.Time  `json:"creada"`
}

// Estado es todo lo que se guarda en disco.
type Estado struct {
	Alarmas []Alarma `json:"alarmas"`
	Tareas  []Tarea  `json:"tareas"`
}

// Evento es algo que el personaje debe decir.
type Evento struct {
	Nombre string
	Vars   map[string]string
}

// Almacen guarda el estado en dir/estado.json con un candado de archivo.
type Almacen struct{ dir string }

// Abrir prepara la carpeta de datos.
func Abrir(dir string) (*Almacen, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Almacen{dir: dir}, nil
}

// Dir devuelve la carpeta de datos.
func (a *Almacen) Dir() string { return a.dir }

func (a *Almacen) ruta() string { return filepath.Join(a.dir, "estado.json") }

// Leer devuelve el estado actual (vacío si aún no existe).
func (a *Almacen) Leer() (Estado, error) {
	var e Estado
	b, err := os.ReadFile(a.ruta())
	if errors.Is(err, os.ErrNotExist) {
		return e, nil
	}
	if err != nil {
		return e, err
	}
	if err := json.Unmarshal(b, &e); err != nil {
		return e, fmt.Errorf("estado.json dañado: %w", err)
	}
	return e, nil
}

// Modificar lee, aplica fn y guarda de forma atómica, con exclusión entre procesos.
func (a *Almacen) Modificar(fn func(*Estado) error) error {
	soltar, err := a.candado()
	if err != nil {
		return err
	}
	defer soltar()
	e, err := a.Leer()
	if err != nil {
		return err
	}
	if err := fn(&e); err != nil {
		return err
	}
	b, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	tmp := a.ruta() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, a.ruta())
}

func (a *Almacen) candado() (func(), error) {
	p := filepath.Join(a.dir, "estado.lock")
	for i := 0; i < 150; i++ {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			f.Close()
			return func() { os.Remove(p) }, nil
		}
		// Un candado viejo es de un proceso que murió a medias.
		if st, err := os.Stat(p); err == nil && time.Since(st.ModTime()) > 10*time.Second {
			os.Remove(p)
			continue
		}
		time.Sleep(20 * time.Millisecond)
	}
	return nil, errors.New("estado ocupado por otro proceso")
}

func nuevoID(usado func(string) bool) string {
	for {
		b := make([]byte, 3)
		rand.Read(b)
		id := hex.EncodeToString(b)
		if !usado(id) {
			return id
		}
	}
}

// ProximaOcurrencia calcula la siguiente vez que suena "HH:MM" después de desde.
func ProximaOcurrencia(hora, repetir string, desde time.Time) (time.Time, error) {
	h, err := time.ParseInLocation("15:04", hora, desde.Location())
	if err != nil {
		return time.Time{}, fmt.Errorf("hora inválida %q, usa HH:MM", hora)
	}
	t := time.Date(desde.Year(), desde.Month(), desde.Day(), h.Hour(), h.Minute(), 0, 0, desde.Location())
	for !t.After(desde) || (repetir == Laborables && (t.Weekday() == time.Saturday || t.Weekday() == time.Sunday)) {
		t = t.AddDate(0, 0, 1)
	}
	return t, nil
}

// NuevaAlarma agrega una alarma a una hora del día.
func (e *Estado) NuevaAlarma(hora, repetir, mensaje string, ahora time.Time) (Alarma, error) {
	if !slices.Contains([]string{Unica, Diaria, Laborables}, repetir) {
		return Alarma{}, fmt.Errorf("repetir debe ser %q o %q", Diaria, Laborables)
	}
	prox, err := ProximaOcurrencia(hora, repetir, ahora)
	if err != nil {
		return Alarma{}, err
	}
	a := Alarma{ID: nuevoID(e.usado), Hora: prox.Format("15:04"), Repetir: repetir,
		Mensaje: strings.TrimSpace(mensaje), Proxima: prox, Activa: true}
	e.Alarmas = append(e.Alarmas, a)
	return a, nil
}

// NuevaAlarmaEn agrega una alarma única en un momento concreto.
func (e *Estado) NuevaAlarmaEn(t time.Time, mensaje string) Alarma {
	t = t.Truncate(time.Second)
	a := Alarma{ID: nuevoID(e.usado), Hora: t.Format("15:04"), Mensaje: strings.TrimSpace(mensaje), Proxima: t, Activa: true}
	e.Alarmas = append(e.Alarmas, a)
	return a
}

// NuevaTarea agrega un pendiente.
func (e *Estado) NuevaTarea(texto string, vence *time.Time, ahora time.Time) (Tarea, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return Tarea{}, errors.New("la tarea necesita un texto")
	}
	t := Tarea{ID: nuevoID(e.usado), Texto: texto, Vence: vence, Creada: ahora}
	e.Tareas = append(e.Tareas, t)
	return t, nil
}

func (e *Estado) usado(id string) bool {
	for _, a := range e.Alarmas {
		if a.ID == id {
			return true
		}
	}
	for _, t := range e.Tareas {
		if t.ID == id {
			return true
		}
	}
	return false
}

// Borrar elimina una alarma o tarea por id.
func (e *Estado) Borrar(id string) bool {
	n := len(e.Alarmas) + len(e.Tareas)
	e.Alarmas = slices.DeleteFunc(e.Alarmas, func(a Alarma) bool { return a.ID == id })
	e.Tareas = slices.DeleteFunc(e.Tareas, func(t Tarea) bool { return t.ID == id })
	return len(e.Alarmas)+len(e.Tareas) < n
}

// Completar marca una tarea como hecha.
func (e *Estado) Completar(id string) (Tarea, bool) {
	for i := range e.Tareas {
		if e.Tareas[i].ID == id {
			e.Tareas[i].Hecha = true
			return e.Tareas[i], true
		}
	}
	return Tarea{}, false
}

// PosponerTarea vuelve a avisar de una tarea dentro de d.
func (e *Estado) PosponerTarea(id string, cuando time.Time) bool {
	for i := range e.Tareas {
		if e.Tareas[i].ID == id {
			e.Tareas[i].Vence = &cuando
			e.Tareas[i].Avisada = false
			return true
		}
	}
	return false
}

// Revisar dispara lo que toca a la hora ahora. Una alarma que pasó hace más
// de tolerancia (el PC estaba apagado) se avisa como perdida.
func (e *Estado) Revisar(ahora time.Time, tolerancia time.Duration) []Evento {
	var ev []Evento
	for i := range e.Alarmas {
		a := &e.Alarmas[i]
		if !a.Activa || a.Proxima.After(ahora) {
			continue
		}
		nombre := "alarma.disparo"
		if ahora.Sub(a.Proxima) > tolerancia {
			nombre = "alarma.perdida"
		}
		ev = append(ev, Evento{nombre, map[string]string{"hora": a.Hora, "mensaje": puntuar(a.Mensaje), "texto": a.Mensaje}})
		if a.Repetir == Unica {
			a.Activa = false
		} else if p, err := ProximaOcurrencia(a.Hora, a.Repetir, ahora); err == nil {
			a.Proxima = p
		}
	}
	e.Alarmas = slices.DeleteFunc(e.Alarmas, func(a Alarma) bool { return !a.Activa })

	for i := range e.Tareas {
		t := &e.Tareas[i]
		if t.Hecha || t.Avisada || t.Vence == nil || t.Vence.After(ahora) {
			continue
		}
		t.Avisada = true
		ev = append(ev, Evento{"tarea.vence", map[string]string{"tarea": t.Texto, "id": t.ID}})
	}
	// Las tareas hechas se guardan una semana para poder consultarlas.
	e.Tareas = slices.DeleteFunc(e.Tareas, func(t Tarea) bool {
		return t.Hecha && ahora.Sub(t.Creada) > 7*24*time.Hour
	})
	return ev
}

// puntuar cierra el mensaje con punto para que encaje dentro de una frase.
func puntuar(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s[len(s)-1:], ".!?…") || strings.HasSuffix(s, "…") {
		return s
	}
	return s + "."
}

// Resumen describe los pendientes en texto plano.
func (e Estado) Resumen() string {
	var b strings.Builder
	if len(e.Alarmas) == 0 {
		b.WriteString("Sin alarmas.\n")
	}
	for _, a := range e.Alarmas {
		rep := "una vez"
		if a.Repetir != "" {
			rep = a.Repetir
		}
		fmt.Fprintf(&b, "alarma %s  %s (%s, próxima %s)  %s\n", a.ID, a.Hora, rep, a.Proxima.Format("02/01 15:04"), a.Mensaje)
	}
	pend := 0
	for _, t := range e.Tareas {
		if t.Hecha {
			continue
		}
		pend++
		vence := "sin fecha"
		if t.Vence != nil {
			vence = "vence " + t.Vence.Format("02/01 15:04")
		}
		fmt.Fprintf(&b, "tarea  %s  %s (%s)\n", t.ID, t.Texto, vence)
	}
	if pend == 0 {
		b.WriteString("Sin tareas pendientes.\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
