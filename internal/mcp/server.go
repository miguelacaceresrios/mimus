// Paquete mcp: servidor MCP mínimo por stdio (JSON-RPC 2.0, una línea por mensaje)
// para que Claude pueda hablar a través del personaje y dejar recordatorios.
package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"mimus/internal/estado"
	"mimus/internal/mod"
	"mimus/internal/sistema"
)

const (
	versionProtocolo = "2025-06-18"
	maxRecordatorios = 50
	maxEspera        = 24 * time.Hour
	maxTexto         = 300
)

// Servidor atiende peticiones MCP con un personaje activo.
type Servidor struct {
	ModsDir string
	Version string
	Almacen *estado.Almacen

	// Activo devuelve el personaje elegido por el usuario (mimus.toml). Si se
	// define, el servidor lo sigue en cada llamada: un solo personaje a la vez.
	Activo func() string
	// Cambiar aplica un cambio de personaje a todo Mimus (agente incluido).
	Cambiar func(id string) error
	// Silencio indica si toca callar (no molestar, horas tranquilas...).
	Silencio func() (bool, string)

	mu       sync.Mutex
	m        *mod.Mod
	salida   *json.Encoder
	pendient int
}

// Nuevo crea el servidor con el personaje inicial.
func Nuevo(modsDir, id, version string, alm *estado.Almacen) (*Servidor, error) {
	m, err := mod.Cargar(modsDir, id)
	if err != nil {
		return nil, err
	}
	return &Servidor{ModsDir: modsDir, Version: version, Almacen: alm, m: m}, nil
}

type peticion struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type errorRPC struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type respuesta struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *errorRPC       `json:"error,omitempty"`
}

// Servir lee peticiones de r y responde en w hasta EOF.
func (s *Servidor) Servir(r io.Reader, w io.Writer) error {
	s.salida = json.NewEncoder(w)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	for sc.Scan() {
		linea := strings.TrimSpace(sc.Text())
		if linea == "" {
			continue
		}
		var p peticion
		if err := json.Unmarshal([]byte(linea), &p); err != nil {
			s.responder(respuesta{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &errorRPC{-32700, "JSON inválido"}})
			continue
		}
		if len(p.ID) == 0 {
			continue // notificación: no lleva respuesta
		}
		res, err := s.atender(p)
		r := respuesta{JSONRPC: "2.0", ID: p.ID, Result: res}
		if err != nil {
			r.Result, r.Error = nil, err
		}
		s.responder(r)
	}
	return sc.Err()
}

func (s *Servidor) responder(r respuesta) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.salida.Encode(r); err != nil {
		fmt.Fprintln(os.Stderr, "mimus mcp:", err)
	}
}

func (s *Servidor) atender(p peticion) (any, *errorRPC) {
	switch p.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		json.Unmarshal(p.Params, &params)
		v := params.ProtocolVersion
		if v == "" {
			v = versionProtocolo
		}
		return map[string]any{
			"protocolVersion": v,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "mimus", "version": s.Version},
			"instructions":    s.instrucciones(),
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": herramientas}, nil
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(p.Params, &params); err != nil {
			return nil, &errorRPC{-32602, "parámetros inválidos"}
		}
		texto, err := s.llamar(params.Name, params.Arguments)
		if err != nil {
			return map[string]any{"content": []any{map[string]any{"type": "text", "text": err.Error()}}, "isError": true}, nil
		}
		return map[string]any{"content": []any{map[string]any{"type": "text", "text": texto}}}, nil
	}
	return nil, &errorRPC{-32601, "método no soportado: " + p.Method}
}

func (s *Servidor) instrucciones() string {
	s.sincronizar()
	s.mu.Lock()
	m := s.m
	s.mu.Unlock()
	return fmt.Sprintf("Mimus es la mascota de escritorio del usuario. Personaje activo: %s. %s "+
		"Al usar 'avisar' o 'recordar', escribe el mensaje con la voz de ese personaje, breve (1-2 frases), "+
		"y elige la emoción que encaje. Emociones: %s. "+
		"Úsalo para avisos útiles (tarea terminada, algo que requiere atención), no para cada paso. "+
		"Para recordatorios que deban sobrevivir a la sesión usa 'alarma' o 'tarea'; 'pendientes' lista lo guardado.",
		m.Nombre, strings.Join(strings.Fields(m.Rellenar(m.Personaje.Descripcion, nil)), " "), listarEmociones(m))
}

func listarEmociones(m *mod.Mod) string {
	es := m.ListaEmociones()
	if len(es) == 0 {
		return "ninguna"
	}
	partes := make([]string, len(es))
	for i, e := range es {
		partes[i] = e
		if c := m.Emociones[e]; c != "" {
			partes[i] += " (" + c + ")"
		}
	}
	return strings.Join(partes, ", ")
}

var herramientas = []map[string]any{
	{
		"name":        "avisar",
		"description": "Muestra un pop-up de escritorio con un mensaje dicho por el personaje activo.",
		"inputSchema": esquema(map[string]any{
			"mensaje": prop("string", "Texto del aviso, en la voz del personaje. Máx. 300 caracteres."),
			"emocion": prop("string", "Expresión del personaje en el pop-up (ver 'personaje' para la lista)."),
		}, "mensaje"),
	},
	{
		"name":        "decir",
		"description": "Dispara un evento del personaje (usa sus frases predefinidas). Eventos: saludo.inicio, charla, alarma.disparo, tarea.vence, proceso.caido, proceso.ram_alta, claude.listo, claude.permiso, claude.error.",
		"inputSchema": esquema(map[string]any{
			"evento":    prop("string", "Nombre del evento, p. ej. tarea.vence"),
			"variables": map[string]any{"type": "object", "description": "Variables de la frase, p. ej. {\"tarea\": \"pagar la luz\"}", "additionalProperties": map[string]any{"type": "string"}},
		}, "evento"),
	},
	{
		"name":        "recordar",
		"description": "Programa un aviso dentro de N minutos. Si el agente en segundo plano está activo se guarda como alarma; si no, vive mientras dure esta sesión.",
		"inputSchema": esquema(map[string]any{
			"minutos": map[string]any{"type": "number", "minimum": 0.1, "maximum": 1440, "description": "Minutos hasta el aviso"},
			"mensaje": prop("string", "Texto del recordatorio, en la voz del personaje."),
			"emocion": prop("string", "Expresión del personaje en el pop-up."),
		}, "minutos", "mensaje"),
	},
	{
		"name":        "alarma",
		"description": "Crea una alarma persistente que dispara el agente en segundo plano (mimus fondo). Indica 'hora' (HH:MM) o 'en_minutos'.",
		"inputSchema": esquema(map[string]any{
			"hora":       prop("string", "Hora del día HH:MM"),
			"en_minutos": map[string]any{"type": "number", "minimum": 1, "maximum": 10080, "description": "Alternativa a hora: sonar dentro de N minutos"},
			"repetir":    map[string]any{"type": "string", "enum": []string{"", "diaria", "laborables"}, "description": "Vacío = una sola vez"},
			"mensaje":    prop("string", "Qué recordar"),
		}),
	},
	{
		"name":        "tarea",
		"description": "Agrega un pendiente persistente. Con vencimiento, el agente avisa cuando vence.",
		"inputSchema": esquema(map[string]any{
			"texto":            prop("string", "Descripción de la tarea"),
			"vence":            prop("string", "Fecha y hora local 'AAAA-MM-DD HH:MM' (opcional)"),
			"vence_en_minutos": map[string]any{"type": "number", "minimum": 1, "description": "Alternativa a vence (opcional)"},
		}, "texto"),
	},
	{
		"name":        "pendientes",
		"description": "Lista alarmas y tareas pendientes con sus ids, e indica si el agente en segundo plano está activo.",
		"inputSchema": esquema(map[string]any{}),
	},
	{
		"name":        "completar",
		"description": "Marca una tarea como hecha, o borra una alarma o tarea si borrar=true.",
		"inputSchema": esquema(map[string]any{
			"id":     prop("string", "Id de la tarea o alarma"),
			"borrar": map[string]any{"type": "boolean", "description": "Eliminar en vez de completar"},
		}, "id"),
	},
	{
		"name":        "personaje",
		"description": "Sin argumentos devuelve el personaje activo, su contexto y los instalados. Con 'id' cambia de personaje.",
		"inputSchema": esquema(map[string]any{
			"id": prop("string", "Id del mod a activar (opcional)"),
		}),
	},
}

func prop(tipo, desc string) map[string]any { return map[string]any{"type": tipo, "description": desc} }

func esquema(props map[string]any, requeridos ...string) map[string]any {
	e := map[string]any{"type": "object", "properties": props}
	if len(requeridos) > 0 {
		e["required"] = requeridos
	}
	return e
}

func (s *Servidor) llamar(nombre string, raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		raw = json.RawMessage("{}")
	}
	s.sincronizar()
	switch nombre {
	case "avisar":
		var a struct{ Mensaje, Emocion string }
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		msg, err := limpiar(a.Mensaje)
		if err != nil {
			return "", err
		}
		if err := s.validarEmocion(a.Emocion); err != nil {
			return "", err
		}
		return "aviso mostrado", s.mostrar(msg, a.Emocion)

	case "decir":
		var a struct {
			Evento    string
			Variables map[string]string
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		s.mu.Lock()
		l, ok := s.m.Decir(a.Evento, a.Variables)
		s.mu.Unlock()
		if !ok {
			return "", fmt.Errorf("el personaje no tiene frases para %q", a.Evento)
		}
		return fmt.Sprintf("dijo [%s]: %s", l.Emocion, l.Texto), s.mostrar(l.Texto, l.Emocion)

	case "recordar":
		var a struct {
			Minutos          float64
			Mensaje, Emocion string
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		msg, err := limpiar(a.Mensaje)
		if err != nil {
			return "", err
		}
		if err := s.validarEmocion(a.Emocion); err != nil {
			return "", err
		}
		espera := time.Duration(a.Minutos * float64(time.Minute))
		if espera < 5*time.Second || espera > maxEspera {
			return "", fmt.Errorf("minutos fuera de rango (0.1 a 1440)")
		}
		if s.agenteActivo() {
			var al estado.Alarma
			err := s.Almacen.Modificar(func(e *estado.Estado) error {
				al = e.NuevaAlarmaEn(time.Now().Add(espera), msg)
				return nil
			})
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("guardado como alarma %s para las %s (lo dispara el agente)", al.ID, al.Hora), nil
		}
		s.mu.Lock()
		if s.pendient >= maxRecordatorios {
			s.mu.Unlock()
			return "", fmt.Errorf("demasiados recordatorios pendientes")
		}
		s.pendient++
		s.mu.Unlock()
		cuando := time.Now().Add(espera)
		time.AfterFunc(espera, func() {
			s.mu.Lock()
			s.pendient--
			s.mu.Unlock()
			if err := s.mostrar(msg, a.Emocion); err != nil {
				fmt.Fprintln(os.Stderr, "mimus mcp:", err)
			}
		})
		return "recordatorio programado para las " + cuando.Format("15:04"), nil

	case "alarma":
		var a struct {
			Hora, Repetir, Mensaje string
			EnMinutos              float64 `json:"en_minutos"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		var al estado.Alarma
		err := s.Almacen.Modificar(func(e *estado.Estado) error {
			if a.EnMinutos > 0 {
				al = e.NuevaAlarmaEn(time.Now().Add(time.Duration(a.EnMinutos*float64(time.Minute))), a.Mensaje)
				return nil
			}
			if a.Hora == "" {
				return fmt.Errorf("indica hora (HH:MM) o en_minutos")
			}
			var err error
			al, err = e.NuevaAlarma(a.Hora, a.Repetir, a.Mensaje, time.Now())
			return err
		})
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("alarma %s para %s%s", al.ID, al.Proxima.Format("02/01 15:04"), s.notaAgente()), nil

	case "tarea":
		var a struct {
			Texto, Vence   string
			VenceEnMinutos float64 `json:"vence_en_minutos"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		var cuando *time.Time
		switch {
		case a.VenceEnMinutos > 0:
			t := time.Now().Add(time.Duration(a.VenceEnMinutos * float64(time.Minute)))
			cuando = &t
		case a.Vence != "":
			t, err := time.ParseInLocation("2006-01-02 15:04", a.Vence, time.Local)
			if err != nil {
				return "", fmt.Errorf("vence debe ser 'AAAA-MM-DD HH:MM'")
			}
			cuando = &t
		}
		var t estado.Tarea
		err := s.Almacen.Modificar(func(e *estado.Estado) error {
			var err error
			t, err = e.NuevaTarea(a.Texto, cuando, time.Now())
			return err
		})
		if err != nil {
			return "", err
		}
		nota := ""
		if cuando != nil {
			nota = s.notaAgente()
		}
		return fmt.Sprintf("tarea %s guardada%s", t.ID, nota), nil

	case "pendientes":
		e, err := s.Almacen.Leer()
		if err != nil {
			return "", err
		}
		agente := "Agente en segundo plano: activo."
		if !s.agenteActivo() {
			agente = "Agente en segundo plano: detenido (las alarmas no sonarán hasta iniciar 'mimus fondo')."
		}
		return e.Resumen() + "\n" + agente, nil

	case "completar":
		var a struct {
			ID     string
			Borrar bool
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		var res string
		err := s.Almacen.Modificar(func(e *estado.Estado) error {
			if a.Borrar {
				if !e.Borrar(a.ID) {
					return fmt.Errorf("no existe %q", a.ID)
				}
				res = "borrado " + a.ID
				return nil
			}
			t, ok := e.Completar(a.ID)
			if !ok {
				return fmt.Errorf("no hay tarea %q", a.ID)
			}
			res = "hecha: " + t.Texto
			return nil
		})
		return res, err

	case "personaje":
		var a struct{ ID string }
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		if a.ID != "" {
			m, err := mod.Cargar(s.ModsDir, a.ID)
			if err != nil {
				return "", err
			}
			if s.Cambiar != nil {
				if err := s.Cambiar(a.ID); err != nil {
					return "", err
				}
			}
			s.mu.Lock()
			s.m = m
			s.mu.Unlock()
		}
		return s.describir(), nil
	}
	return "", fmt.Errorf("herramienta desconocida %q", nombre)
}

// sincronizar recarga el personaje si el usuario eligió otro desde el menú.
func (s *Servidor) sincronizar() {
	if s.Activo == nil {
		return
	}
	id := s.Activo()
	s.mu.Lock()
	actual := s.m.ID
	s.mu.Unlock()
	if id == "" || id == actual {
		return
	}
	if m, err := mod.Cargar(s.ModsDir, id); err == nil {
		s.mu.Lock()
		s.m = m
		s.mu.Unlock()
	}
}

func (s *Servidor) agenteActivo() bool {
	if s.Almacen == nil {
		return false
	}
	_, ok := sistema.AgenteActivo(s.Almacen.Dir())
	return ok
}

func (s *Servidor) notaAgente() string {
	if s.agenteActivo() {
		return ""
	}
	return " (ojo: el agente en segundo plano está detenido; el usuario debe iniciar 'mimus fondo -separar')"
}

func limpiar(t string) (string, error) {
	t = strings.TrimSpace(t)
	if t == "" {
		return "", fmt.Errorf("mensaje vacío")
	}
	if r := []rune(t); len(r) > maxTexto {
		t = string(r[:maxTexto]) + "…"
	}
	return t, nil
}

func (s *Servidor) validarEmocion(e string) error {
	if e == "" {
		return nil
	}
	s.mu.Lock()
	es := s.m.ListaEmociones()
	s.mu.Unlock()
	for _, x := range es {
		if x == e {
			return nil
		}
	}
	return fmt.Errorf("emoción desconocida %q; disponibles: %s", e, strings.Join(es, ", "))
}

func (s *Servidor) mostrar(texto, emocion string) error {
	s.mu.Lock()
	m := s.m
	s.mu.Unlock()
	// El no molestar también manda sobre Claude: no se muestra nada.
	silencio := s.Silencio
	if silencio == nil {
		silencio = func() (bool, string) {
			return sistema.NoMolestar(filepath.Join(filepath.Dir(s.ModsDir), "datos"), "")
		}
	}
	if ocupado, _ := silencio(); ocupado {
		return nil
	}
	return m.Hablar(texto, emocion, false)
}

func (s *Servidor) describir() string {
	s.mu.Lock()
	m := s.m
	s.mu.Unlock()
	var b strings.Builder
	fmt.Fprintf(&b, "Activo: %s (%s), herencia %s\n", m.Nombre, m.ID, strings.Join(m.Cadena(), " -> "))
	if d := strings.TrimSpace(m.Rellenar(m.Personaje.Descripcion, nil)); d != "" {
		fmt.Fprintf(&b, "Contexto: %s\n", strings.Join(strings.Fields(d), " "))
	}
	if m.Personaje.Tono != "" {
		fmt.Fprintf(&b, "Tono: %s\n", m.Personaje.Tono)
	}
	fmt.Fprintf(&b, "Emociones: %s\n", listarEmociones(m))
	if ms, err := mod.Listar(s.ModsDir); err == nil {
		ids := make([]string, len(ms))
		for i, x := range ms {
			ids[i] = x.ID
		}
		fmt.Fprintf(&b, "Instalados: %s", strings.Join(ids, ", "))
	}
	return b.String()
}
