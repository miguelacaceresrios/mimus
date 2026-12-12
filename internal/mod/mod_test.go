package mod

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func escribir(t *testing.T, ruta, contenido string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
}

func preparar(t *testing.T) string {
	d := t.TempDir()
	escribir(t, filepath.Join(d, "base/mod.toml"), "id=\"base\"\nnombre=\"Base\"\n[mascota]\ncharla_cada=\"45m\"\n")
	escribir(t, filepath.Join(d, "base/frases.toml"), "[charla]\nlineas=[\"base charla\"]\n[proceso.caido]\nlineas=[\"{proceso} cayó\"]\n")
	escribir(t, filepath.Join(d, "base/img/icono.png"), "png")
	escribir(t, filepath.Join(d, "gato/mod.toml"), "id=\"gato\"\nnombre=\"Gato\"\n[personaje]\nmuletillas=[\"miau\"]\n")
	escribir(t, filepath.Join(d, "gato/frases.toml"), "[charla.noche]\nlineas=[\"{muletilla} {nombre}\"]\n")
	return d
}

func TestHerenciaYFallback(t *testing.T) {
	d := preparar(t)
	m, err := Cargar(d, "gato")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(m.Cadena(), ","); got != "gato,base" {
		t.Fatalf("cadena = %s", got)
	}
	if l, _ := m.Decir("charla.noche", nil); l.Texto != "Miau Gato" {
		t.Fatalf("propia = %q", l.Texto)
	}
	if l, _ := m.Decir("charla.tarde", nil); l.Texto != "Base charla" {
		t.Fatalf("fallback general heredado = %q", l.Texto)
	}
	if l, _ := m.Decir("proceso.caido", map[string]string{"proceso": "obs"}); l.Texto != "Obs cayó" {
		t.Fatalf("heredada = %q", l.Texto)
	}
	m.Personaje.Apodo = "Mimi"
	if got := m.Rellenar("hola, {apodo}", nil); got != "hola, Mimi" {
		t.Fatalf("apodo = %q", got)
	}
	if _, ok := m.Decir("nada", nil); ok {
		t.Fatal("evento inexistente no debería tener frase")
	}
	if _, ok := m.Recurso("img/icono.png"); !ok {
		t.Fatal("el icono del padre debería reutilizarse")
	}
	if m.IntervaloCharla() == 0 {
		t.Fatal("charla_cada debería heredarse")
	}
}

func TestHerenciaCircular(t *testing.T) {
	d := t.TempDir()
	escribir(t, filepath.Join(d, "a/mod.toml"), "id=\"a\"\nhereda=\"b\"\n")
	escribir(t, filepath.Join(d, "b/mod.toml"), "id=\"b\"\nhereda=\"a\"\n")
	if _, err := Cargar(d, "a"); err == nil || !strings.Contains(err.Error(), "circular") {
		t.Fatalf("esperaba error circular, got %v", err)
	}
}

func crearZip(t *testing.T, archivos map[string]string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "m.zip")
	f, _ := os.Create(p)
	zw := zip.NewWriter(f)
	for n, c := range archivos {
		w, _ := zw.Create(n)
		w.Write([]byte(c))
	}
	zw.Close()
	f.Close()
	return p
}

func TestInstalarYEmpaquetar(t *testing.T) {
	d := preparar(t)
	if err := Empaquetar(d, "gato", filepath.Join(t.TempDir(), "x.zip")); err != nil {
		t.Fatal(err)
	}
	z := crearZip(t, map[string]string{
		"repo-main/zorro/mod.toml":    "id=\"zorro\"\nnombre=\"Zorro\"\n",
		"repo-main/zorro/frases.toml": "[charla]\nlineas=[\"yip\"]\n",
		"repo-main/README.md":         "fuera del mod, se ignora",
	})
	meta, err := Instalar(context.Background(), d, z, false)
	if err != nil || meta.ID != "zorro" {
		t.Fatalf("instalar: %v %v", meta, err)
	}
	if _, err := Cargar(d, "zorro"); err != nil {
		t.Fatal(err)
	}
	if _, err := Instalar(context.Background(), d, z, false); err == nil {
		t.Fatal("reinstalar sin -reemplazar debería fallar")
	}
	if _, err := Instalar(context.Background(), d, z, true); err != nil {
		t.Fatal(err)
	}
}

func TestInstalarRechaza(t *testing.T) {
	casos := map[string]map[string]string{
		"ejecutable": {"mod.toml": "id=\"x\"", "virus.exe": "MZ"},
		"zip slip":   {"mod.toml": "id=\"x\"", "../../fuera.txt": "hola"},
		"id malo":    {"mod.toml": "id=\"../x\""},
		"sin meta":   {"frases.toml": ""},
	}
	for nombre, archivos := range casos {
		d := t.TempDir()
		if _, err := Instalar(context.Background(), d, crearZip(t, archivos), false); err == nil {
			t.Errorf("%s: debería rechazarse", nombre)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(d), "fuera.txt")); err == nil {
			t.Errorf("%s: escribió fuera de la carpeta", nombre)
		}
	}
}

func TestEmociones(t *testing.T) {
	d := preparar(t)
	escribir(t, filepath.Join(d, "base/img/emociones/feliz.png"), "png")
	escribir(t, filepath.Join(d, "gato/mod.toml"), "id=\"gato\"\n[emociones]\nenojada=\"cuando algo falla\"\n")
	escribir(t, filepath.Join(d, "gato/frases.toml"), `
[charla]
emocion = "feliz"
lineas = ["hola", { texto = "grr", emocion = "enojada" }]
`)
	m, err := Cargar(d, "gato")
	if err != nil {
		t.Fatal(err)
	}
	vistas := map[string]string{}
	for i := 0; i < 50; i++ {
		l, _ := m.Decir("charla", nil)
		vistas[l.Texto] = l.Emocion
	}
	if vistas["Hola"] != "feliz" || vistas["Grr"] != "enojada" {
		t.Fatalf("emociones por línea: %v", vistas)
	}
	if p, _ := m.Imagen("feliz"); !strings.Contains(filepath.ToSlash(p), "base/img/emociones/feliz.png") {
		t.Fatalf("imagen heredada de la emoción: %s", p)
	}
	if p, _ := m.Imagen("enojada"); !strings.HasSuffix(filepath.ToSlash(p), "img/icono.png") {
		t.Fatalf("sin imagen debería caer al icono: %s", p)
	}
	if p, _ := m.Imagen("../../secreto"); !strings.HasSuffix(filepath.ToSlash(p), "img/icono.png") {
		t.Fatalf("nombre inseguro no debería usarse: %s", p)
	}
	if got := strings.Join(m.ListaEmociones(), ","); got != "enojada,feliz" {
		t.Fatalf("lista = %s", got)
	}
}
