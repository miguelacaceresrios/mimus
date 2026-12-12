package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"mimus/internal/aviso"
	"mimus/internal/mod"
	"mimus/internal/sistema"
)

// cmdAjustes abre la ventana de ajustes, guarda en mimus.toml y reinicia el
// agente si estaba corriendo para que se note el cambio.
func cmdAjustes(args []string) error {
	captura := ""
	if len(args) == 2 && args[0] == "-vista" {
		captura, _ = filepath.Abs(args[1])
	}
	cfg, _ := leerConfig()
	actual := modPorDefecto()
	m, err := cargarMod(actual)
	if err != nil {
		return err
	}
	metas, err := mod.Listar(dirMods())
	if err != nil {
		return err
	}
	var mods []aviso.Opcion
	for _, mt := range metas {
		if mt.ID == mod.Base {
			continue
		}
		nombre := mt.Nombre
		if nombre == "" {
			nombre = mt.ID
		}
		img := ""
		if mm, err := mod.Cargar(dirMods(), mt.ID); err == nil {
			if p, ok := mm.Imagen("neutral"); ok {
				img, _ = filepath.Abs(p)
			}
		}
		mods = append(mods, aviso.Opcion{Valor: mt.ID, Texto: nombre, Imagen: img})
	}
	valores := map[string]string{
		"mod": actual, "tamano": cfg.Tamano, "posicion": cfg.Posicion,
		"charla": cfg.CharlaCada, "inicio": "no", "tranquilas": cfg.HorasTranquilas,
	}
	if valores["tranquilas"] == "" {
		valores["tranquilas"] = "no"
	}
	for k, v := range map[string]string{"tamano": "personaje", "posicion": "personaje", "charla": "personaje"} {
		if valores[k] == "" {
			valores[k] = v
		}
	}
	if cfg.Charla != nil && !*cfg.Charla {
		valores["charla"] = "no"
	}
	if _, ok := sistema.Inicio(); ok {
		valores["inicio"] = "si"
	}
	icono, _ := m.Recurso("img/icono.png")
	if icono != "" {
		icono, _ = filepath.Abs(icono)
	}
	res, err := aviso.AbrirAjustes(aviso.Ajustes{Dialogo: m.Dialogo("", "", "neutral"), Icono: icono, Mods: mods, Valores: valores, Captura: captura})
	if err != nil || res == nil || captura != "" {
		return err
	}

	// Guardar en mimus.toml (vacío = lo que diga el personaje).
	vacio := func(v string) string {
		if v == "personaje" {
			return ""
		}
		return v
	}
	cambios := map[string]string{
		"mod":         res["mod"],
		"tamano":      vacio(res["tamano"]),
		"posicion":    vacio(res["posicion"]),
		"charla_cada": "",
		"charla":      "true",
	}
	if t, ok := res["tranquilas"]; ok {
		if t == "no" {
			t = ""
		}
		cambios["horas_tranquilas"] = t
	}
	switch res["charla"] {
	case "no":
		cambios["charla"] = "false"
	case "personaje", "":
	default:
		cambios["charla_cada"] = res["charla"]
	}
	if err := escribirConfig(cambios); err != nil {
		return err
	}

	exe, err := exeFondo()
	if err != nil {
		return err
	}
	if res["inicio"] == "si" {
		if err := sistema.ActivarInicio(fmt.Sprintf(`"%s" fondo`, exe)); err != nil {
			return err
		}
	} else if _, ok := sistema.Inicio(); ok {
		if err := sistema.DesactivarInicio(); err != nil {
			return err
		}
	}

	// Reiniciar el agente con lo nuevo.
	if pid, ok := sistema.AgenteActivo(dirDatos()); ok {
		if _, err := sistema.Detener(dirDatos()); err != nil {
			return err
		}
		for i := 0; i < 50 && sistema.Vivo(pid); i++ {
			time.Sleep(100 * time.Millisecond)
		}
		if err := sistema.Separar(exe, "fondo", "-mod", res["mod"], "-tras", strconv.Itoa(pid)); err != nil {
			return err
		}
	}
	fmt.Println("ajustes guardados")
	return nil
}

// escribirConfig cambia claves de primer nivel en mimus.toml sin tocar el resto
// (comentarios, [[vigilar]]...). Valor "" borra la clave.
func escribirConfig(cambios map[string]string) error {
	ruta := filepath.Join(raiz(), "mimus.toml")
	b, err := os.ReadFile(ruta)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	texto := string(b)
	// Solo la parte antes de la primera tabla [..] tiene claves de primer nivel.
	cabeza, resto := texto, ""
	if loc := regexp.MustCompile(`(?m)^\s*\[`).FindStringIndex(texto); loc != nil {
		cabeza, resto = texto[:loc[0]], texto[loc[0]:]
	}
	for _, k := range []string{"mod", "tamano", "posicion", "charla", "charla_cada", "horas_tranquilas"} {
		v, ok := cambios[k]
		if !ok {
			continue
		}
		re := regexp.MustCompile(`(?m)^` + k + `\s*=.*\n?`)
		linea := ""
		if v != "" {
			if v == "true" || v == "false" {
				linea = k + " = " + v + "\n"
			} else {
				linea = fmt.Sprintf("%s = %q\n", k, v)
			}
		}
		if re.MatchString(cabeza) {
			cabeza = re.ReplaceAllLiteralString(cabeza, linea)
		} else if linea != "" {
			if cabeza != "" && cabeza[len(cabeza)-1] != '\n' {
				cabeza += "\n"
			}
			cabeza += linea
		}
	}
	if resto != "" && cabeza != "" && cabeza[len(cabeza)-1] != '\n' {
		cabeza += "\n"
	}
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, []byte(cabeza+resto), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}
