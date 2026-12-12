package mcp

import (
	"bytes"
	"encoding/json"
	"mimus/internal/estado"
	"strings"
	"testing"
)

func TestProtocolo(t *testing.T) {
	alm, _ := estado.Abrir(t.TempDir())
	s, err := Nuevo("../../mods", "yuno", "test", alm)
	if err != nil {
		t.Fatal(err)
	}
	entrada := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"personaje","arguments":{"id":"michi"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"nada"}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"tarea","arguments":{"texto":"pagar luz","vence_en_minutos":30}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"pendientes","arguments":{}}}`,
		`no es json`,
	}, "\n")
	var out bytes.Buffer
	if err := s.Servir(strings.NewReader(entrada), &out); err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lineas) != 7 { // la notificación no responde
		t.Fatalf("esperaba 5 respuestas, hubo %d:\n%s", len(lineas), out.String())
	}
	var r []respuesta
	for _, l := range lineas {
		var x respuesta
		if err := json.Unmarshal([]byte(l), &x); err != nil {
			t.Fatal(err)
		}
		r = append(r, x)
	}
	if !strings.Contains(lineas[2], "Activo: Michi") {
		t.Fatalf("no cambió de personaje: %s", lineas[2])
	}
	if r[3].Error == nil || r[3].Error.Code != -32601 {
		t.Fatalf("método desconocido: %s", lineas[3])
	}
	if r[6].Error == nil || r[6].Error.Code != -32700 {
		t.Fatalf("json inválido: %s", lineas[6])
	}
	if !strings.Contains(lineas[4], "guardada") || !strings.Contains(lineas[5], "pagar luz") {
		t.Fatalf("tarea/pendientes: %s | %s", lineas[4], lineas[5])
	}
}
