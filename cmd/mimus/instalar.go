package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"mimus/internal/sistema"
)

// Instalación "de un clic": copia Mimus a %LOCALAPPDATA%\Mimus, crea el acceso
// en el menú Inicio, lo registra al iniciar sesión y lo arranca. No pide
// permisos de administrador: todo queda en la carpeta del usuario.

func dirInstalacion() string {
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "Mimus")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".mimus")
}

func accesoMenu() string {
	return filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\Mimus.lnk`)
}

func cmdInstalar(args []string) error {
	fl := flag.NewFlagSet("instalar", flag.ExitOnError)
	destino := fl.String("destino", dirInstalacion(), "carpeta de instalación")
	sinInicio := fl.Bool("sin-inicio", false, "no arrancar con Windows")
	sinAcceso := fl.Bool("sin-acceso", false, "no crear acceso en el menú Inicio")
	sinAbrir := fl.Bool("no-abrir", false, "no arrancar Mimus al terminar")
	fl.Parse(args)
	dst := abs(*destino)

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	origen := raiz()
	binDst := filepath.Join(dst, "bin")
	if mismaRuta(filepath.Dir(exe), binDst) {
		return fmt.Errorf("Mimus ya se está ejecutando desde %s", dst)
	}

	// Un agente viejo de esta instalación tendría los .exe bloqueados.
	sistema.Detener(filepath.Join(dst, "datos"))

	fmt.Println("Instalando Mimus en", dst)
	if err := os.MkdirAll(binDst, 0o755); err != nil {
		return err
	}
	// Restos de actualizaciones anteriores (exe que estaban en uso).
	if viejos, _ := filepath.Glob(filepath.Join(binDst, "*.viejo-*")); len(viejos) > 0 {
		for _, v := range viejos {
			os.Remove(v)
		}
	}
	for _, n := range []string{"mimus.exe", "mimusw.exe"} {
		src := filepath.Join(filepath.Dir(exe), n)
		if _, err := os.Stat(src); err != nil {
			if n == "mimus.exe" {
				src = exe // compilado con otro nombre
			} else {
				fmt.Fprintln(os.Stderr, "aviso: no encontré mimusw.exe; el agente mostrará una consola")
				continue
			}
		}
		if err := copiarExe(src, filepath.Join(binDst, n)); err != nil {
			return err
		}
	}
	// Personajes: se copian encima, sin borrar los que el usuario ya tenga.
	if err := copiarArbol(dirMods(), filepath.Join(dst, "mods")); err != nil {
		return err
	}
	conf := filepath.Join(dst, "mimus.toml")
	if _, err := os.Stat(conf); errors.Is(err, fs.ErrNotExist) {
		for _, c := range []string{"mimus.toml", "mimus.toml.ejemplo"} {
			if err := copiarArchivo(filepath.Join(origen, c), conf); err == nil {
				break
			}
		}
	}
	fmt.Println("  ✓ archivos copiados")

	agente := filepath.Join(binDst, "mimusw.exe")
	if _, err := os.Stat(agente); err != nil {
		agente = filepath.Join(binDst, "mimus.exe")
	}
	if !*sinAcceso {
		if err := crearAcceso(accesoMenu(), agente, "fondo", dst); err != nil {
			fmt.Fprintln(os.Stderr, "  aviso: no pude crear el acceso:", err)
		} else {
			fmt.Println("  ✓ acceso en el menú Inicio")
		}
	}
	if !*sinInicio {
		if err := sistema.ActivarInicio(fmt.Sprintf(`"%s" fondo`, agente)); err != nil {
			return err
		}
		fmt.Println("  ✓ arranca al iniciar sesión")
	}
	if !*sinAbrir {
		// Si había un agente de otra copia (por ejemplo, la del repo), lo relevamos.
		sistema.Detener(dirDatos())
		os.Setenv("MIMUS_DIR", filepath.Join(dst, "mods")) // que no tome la carpeta actual
		if err := sistema.Separar(agente, "fondo"); err != nil {
			return err
		}
		fmt.Println("  ✓ Mimus está en la bandeja, junto al reloj")
	}
	fmt.Printf(`
Listo. Para conectarlo con Claude Code:
  claude mcp add mimus -s user -- "%s" mcp

Para quitarlo: "%s" desinstalar
`, filepath.Join(binDst, "mimus.exe"), filepath.Join(binDst, "mimus.exe"))
	return nil
}

func cmdDesinstalar(args []string) error {
	fl := flag.NewFlagSet("desinstalar", flag.ExitOnError)
	todo := fl.Bool("todo", false, "borrar también datos y configuración")
	destino := fl.String("destino", dirInstalacion(), "carpeta de instalación")
	fl.Parse(args)
	dst := abs(*destino)

	sistema.Detener(filepath.Join(dst, "datos"))
	if c, ok := sistema.Inicio(); ok && strings.Contains(strings.ToLower(c), strings.ToLower(dst)) {
		sistema.DesactivarInicio()
		fmt.Println("  ✓ ya no arranca con Windows")
	}
	if os.Remove(accesoMenu()) == nil {
		fmt.Println("  ✓ acceso del menú Inicio quitado")
	}
	quitar := []string{filepath.Join(dst, "bin"), filepath.Join(dst, "mods")}
	if *todo {
		quitar = []string{dst}
	}
	exe, _ := os.Executable()
	for _, q := range quitar {
		if exe != "" && dentroDe(exe, q) {
			// El .exe en uso no se puede borrar, pero sí mover: va a %TEMP%.
			os.Rename(exe, filepath.Join(os.TempDir(), fmt.Sprintf("mimus-borrar-%d.exe", time.Now().UnixNano())))
		}
		if err := os.RemoveAll(q); err != nil {
			return err
		}
	}
	if *todo {
		fmt.Println("  ✓ Mimus borrado por completo")
	} else {
		fmt.Println("  ✓ Mimus desinstalado (tus datos y mimus.toml quedan en", dst+")")
	}
	return nil
}

func mismaRuta(a, b string) bool {
	return strings.EqualFold(filepath.Clean(abs(a)), filepath.Clean(abs(b)))
}

func dentroDe(p, dir string) bool {
	r, err := filepath.Rel(abs(dir), abs(p))
	return err == nil && !strings.HasPrefix(r, "..")
}

func copiarArchivo(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

// copiarExe reemplaza un .exe que puede estar en uso (por ejemplo, el
// servidor MCP de Claude Code): Windows deja renombrarlo aunque no borrarlo.
func copiarExe(src, dst string) error {
	if err := copiarArchivo(src, dst); err == nil {
		return nil
	}
	viejo := fmt.Sprintf("%s.viejo-%d", dst, time.Now().Unix())
	if err := os.Rename(dst, viejo); err != nil {
		return fmt.Errorf("%s está en uso; cierra Mimus y Claude Code e inténtalo otra vez", filepath.Base(dst))
	}
	return copiarArchivo(src, dst)
}

func copiarArbol(src, dst string) error {
	if mismaRuta(src, dst) {
		return nil
	}
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		return copiarArchivo(p, filepath.Join(dst, rel))
	})
}

// crearAcceso crea un .lnk con WScript.Shell (sin dependencias).
func crearAcceso(lnk, destino, args, dir string) error {
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	ps := fmt.Sprintf(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut(%s);`+
		`$s.TargetPath=%s;$s.Arguments=%s;$s.WorkingDirectory=%s;$s.IconLocation=%s;`+
		`$s.Description='Mimus, tu mascota de escritorio';$s.Save()`,
		q(lnk), q(destino), q(args), q(dir), q(destino+",0"))
	if err := os.MkdirAll(filepath.Dir(lnk), 0o755); err != nil {
		return err
	}
	out, err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
