package mod

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// Límites para que un mod descargado no pueda llenar el disco.
const (
	maxZip      = 64 << 20 // 64 MB descargados
	maxTotal    = 128 << 20
	maxArchivo  = 32 << 20
	maxArchivos = 1000
)

// Solo se aceptan datos: nada ejecutable entra en la carpeta de mods.
var extPermitidas = map[string]bool{
	".toml": true, ".txt": true, ".md": true, ".json": true,
	".png": true, ".gif": true, ".jpg": true, ".jpeg": true, ".webp": true, ".ico": true,
	".ogg": true, ".wav": true, ".mp3": true, ".onnx": true,
}

// Instalar instala un mod desde un .zip local o una URL https.
// Acepta zips con mod.toml en la raíz o dentro de una única carpeta.
func Instalar(ctx context.Context, modsDir, origen string, reemplazar bool) (Meta, error) {
	var datos []byte
	var err error
	switch {
	case strings.HasPrefix(origen, "https://"):
		datos, err = descargar(ctx, origen)
	case strings.HasPrefix(origen, "http://"):
		return Meta{}, errors.New("solo se aceptan descargas https")
	default:
		datos, err = leerLimitado(origen)
	}
	if err != nil {
		return Meta{}, err
	}

	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return Meta{}, fmt.Errorf("no es un zip válido: %w", err)
	}

	raiz, meta, err := buscarRaiz(zr)
	if err != nil {
		return Meta{}, err
	}

	dest := filepath.Join(modsDir, meta.ID)
	if _, err := os.Stat(dest); err == nil && !reemplazar {
		return meta, fmt.Errorf("el mod %q ya está instalado (usa -reemplazar)", meta.ID)
	}

	tmp, err := os.MkdirTemp(modsDir, ".instalando-")
	if err != nil {
		return meta, err
	}
	defer os.RemoveAll(tmp)

	if err := extraer(zr, raiz, tmp); err != nil {
		return meta, err
	}
	// Valida que el resultado cargue (sin herencia, que puede faltar aún).
	if _, err := LeerMeta(tmp); err != nil {
		return meta, err
	}
	if _, err := leerFrases(filepath.Join(tmp, "frases.toml")); err != nil {
		return meta, err
	}

	// Si ya existía, se aparta antes de colocar el nuevo y se restaura si algo falla.
	viejo := ""
	if _, err := os.Stat(dest); err == nil {
		viejo = filepath.Join(modsDir, ".viejo-"+meta.ID)
		os.RemoveAll(viejo)
		if err := os.Rename(dest, viejo); err != nil {
			return meta, err
		}
	}
	if err := os.Rename(tmp, dest); err != nil {
		if viejo != "" {
			os.Rename(viejo, dest)
		}
		return meta, err
	}
	if viejo != "" {
		os.RemoveAll(viejo)
	}
	return meta, nil
}

func descargar(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mimus")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("descarga: %s", res.Status)
	}
	if res.Request.URL.Scheme != "https" {
		return nil, errors.New("la descarga redirigió a una URL no https")
	}
	return leerHasta(res.Body, maxZip)
}

func leerLimitado(ruta string) ([]byte, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return leerHasta(f, maxZip)
}

func leerHasta(r io.Reader, max int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("el archivo supera %d MB", max>>20)
	}
	return b, nil
}

// buscarRaiz localiza el mod.toml menos profundo y devuelve su carpeta dentro del zip.
func buscarRaiz(zr *zip.Reader) (string, Meta, error) {
	var meta Meta
	mejor, prof := "", -1
	for _, f := range zr.File {
		n := strings.TrimPrefix(path.Clean(strings.ReplaceAll(f.Name, `\`, "/")), "/")
		if path.Base(n) != "mod.toml" {
			continue
		}
		d := strings.Count(n, "/")
		if prof == -1 || d < prof {
			mejor, prof = path.Dir(n), d
		}
	}
	if prof == -1 {
		return "", meta, errors.New("el zip no contiene mod.toml")
	}
	if mejor == "." {
		mejor = ""
	}
	f, err := zr.Open(path.Join(mejor, "mod.toml"))
	if err != nil {
		return "", meta, err
	}
	defer f.Close()
	if _, err := toml.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&meta); err != nil {
		return "", meta, fmt.Errorf("mod.toml: %w", err)
	}
	if err := ValidarID(meta.ID); err != nil {
		return "", meta, err
	}
	return mejor, meta, nil
}

func extraer(zr *zip.Reader, raiz, dest string) error {
	var total int64
	n := 0
	for _, f := range zr.File {
		nombre := strings.ReplaceAll(f.Name, `\`, "/")
		if f.FileInfo().IsDir() {
			continue
		}
		rel := path.Clean(nombre)
		if raiz != "" {
			if !strings.HasPrefix(rel, raiz+"/") {
				continue
			}
			rel = strings.TrimPrefix(rel, raiz+"/")
		}
		if rel == "" || path.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, "../") || strings.Contains(rel, ":") {
			return fmt.Errorf("ruta insegura en el zip: %q", f.Name)
		}
		if !f.Mode().IsRegular() {
			return fmt.Errorf("tipo de archivo no permitido: %q", f.Name)
		}
		if !extPermitidas[strings.ToLower(path.Ext(rel))] {
			return fmt.Errorf("extensión no permitida (los mods solo llevan datos): %q", rel)
		}
		if n++; n > maxArchivos {
			return errors.New("el zip tiene demasiados archivos")
		}

		destino := filepath.Join(dest, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			return err
		}
		escrito, err := copiarArchivo(f, destino)
		if err != nil {
			return err
		}
		if total += escrito; total > maxTotal {
			return errors.New("el mod descomprimido es demasiado grande")
		}
	}
	return nil
}

func copiarArchivo(f *zip.File, destino string) (int64, error) {
	rc, err := f.Open()
	if err != nil {
		return 0, err
	}
	defer rc.Close()
	out, err := os.OpenFile(destino, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, io.LimitReader(rc, maxArchivo+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxArchivo {
		err = fmt.Errorf("%s supera %d MB", f.Name, maxArchivo>>20)
	}
	return n, err
}

// Empaquetar crea un zip compartible con los datos del mod (sin herencia).
func Empaquetar(modsDir, id, salida string) error {
	if err := ValidarID(id); err != nil {
		return err
	}
	dir := filepath.Join(modsDir, id)
	if _, err := LeerMeta(dir); err != nil {
		return err
	}
	out, err := os.Create(salida)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(out)
	err = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !extPermitidas[strings.ToLower(filepath.Ext(p))] {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		w, err := zw.Create(id + "/" + filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(w, f)
		return err
	})
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(salida)
	}
	return err
}
