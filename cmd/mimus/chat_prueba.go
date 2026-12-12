package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"mimus/internal/mod"
)

// probarChat hace lo mismo que la ventana de chat (misma llamada a Claude,
// misma persona) pero en la consola, para comprobar que todo funciona.
func probarChat(m *mod.Mod, claude, dir, mensaje string) error {
	if os.Getenv("CLAUDECODE") != "" {
		return fmt.Errorf("estás dentro de una sesión de Claude Code; ejecútalo desde una terminal normal")
	}
	fmt.Printf("claude: %s\ncarpeta: %s\npersonaje: %s\n\n> %s\n\n", claude, dir, m.Nombre, mensaje)
	cmd := exec.Command(claude, "-p", "--output-format", "stream-json", "--verbose",
		"--include-partial-messages", "--permission-mode", "default",
		"--append-system-prompt", m.PersonaChat())
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(mensaje)
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	inicio := time.Now()
	if err := cmd.Start(); err != nil {
		return err
	}
	var primero time.Duration
	var texto strings.Builder
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var ev struct {
			Type  string `json:"type"`
			Event struct {
				Type  string `json:"type"`
				Delta struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"delta"`
			} `json:"event"`
			Result  string `json:"result"`
			IsError bool   `json:"is_error"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		switch {
		case ev.Type == "stream_event" && ev.Event.Delta.Type == "text_delta":
			if primero == 0 {
				primero = time.Since(inicio)
			}
			fmt.Print(ev.Event.Delta.Text)
			texto.WriteString(ev.Event.Delta.Text)
		case ev.Type == "result" && ev.IsError:
			fmt.Println("\n✗ error de Claude:", ev.Result)
		case ev.Type == "result" && texto.Len() == 0:
			fmt.Print(ev.Result)
			texto.WriteString(ev.Result)
		}
	}
	err = cmd.Wait()
	fmt.Println()
	if err != nil {
		return fmt.Errorf("claude terminó con error: %w", err)
	}
	t := strings.TrimSpace(texto.String())
	switch {
	case t == "":
		return fmt.Errorf("Claude no devolvió texto")
	case !strings.HasPrefix(t, "["):
		fmt.Println("\n· respondió sin la etiqueta de emoción: el sprite quedará en neutral")
	}
	fmt.Printf("\n✓ primera letra en %.1f s, respuesta completa en %.1f s\n", primero.Seconds(), time.Since(inicio).Seconds())
	return nil
}
