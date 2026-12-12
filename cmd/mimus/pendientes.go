package main

import (
	"flag"
	"fmt"
	"strings"
	"time"

	"mimus/internal/estado"
	"mimus/internal/sistema"
)

func avisoSinAgente() {
	if _, ok := sistema.AgenteActivo(dirDatos()); !ok {
		fmt.Println("ojo: el agente no está corriendo; inícialo con: mimus fondo -separar")
	}
}

func cmdAlarma(args []string) error {
	fs := flag.NewFlagSet("alarma", flag.ExitOnError)
	repetir := fs.String("repetir", "", "diaria | laborables")
	en := fs.Duration("en", 0, "sonar dentro de este tiempo (p. ej. 25m)")
	fs.Parse(args)
	alm, err := almacen()
	if err != nil {
		return err
	}
	var a estado.Alarma
	err = alm.Modificar(func(e *estado.Estado) error {
		if *en > 0 {
			a = e.NuevaAlarmaEn(time.Now().Add(*en), strings.Join(fs.Args(), " "))
			return nil
		}
		if fs.NArg() < 1 {
			return fmt.Errorf("uso: mimus alarma [-repetir diaria] <HH:MM> [mensaje]  o  mimus alarma -en 25m [mensaje]")
		}
		var err error
		a, err = e.NuevaAlarma(fs.Arg(0), *repetir, strings.Join(fs.Args()[1:], " "), time.Now())
		return err
	})
	if err != nil {
		return err
	}
	fmt.Printf("alarma %s para %s\n", a.ID, a.Proxima.Format("02/01 15:04"))
	avisoSinAgente()
	return nil
}

func cmdTarea(args []string) error {
	fs := flag.NewFlagSet("tarea", flag.ExitOnError)
	en := fs.Duration("en", 0, "vence dentro de este tiempo (p. ej. 2h)")
	vence := fs.String("vence", "", `fecha de vencimiento "2026-12-10 18:00"`)
	fs.Parse(args)
	var cuando *time.Time
	switch {
	case *en > 0:
		t := time.Now().Add(*en)
		cuando = &t
	case *vence != "":
		t, err := time.ParseInLocation("2006-01-02 15:04", *vence, time.Local)
		if err != nil {
			return fmt.Errorf(`fecha inválida, usa "2026-12-10 18:00"`)
		}
		cuando = &t
	}
	alm, err := almacen()
	if err != nil {
		return err
	}
	var t estado.Tarea
	err = alm.Modificar(func(e *estado.Estado) error {
		var err error
		t, err = e.NuevaTarea(strings.Join(fs.Args(), " "), cuando, time.Now())
		return err
	})
	if err != nil {
		return err
	}
	fmt.Printf("tarea %s: %s\n", t.ID, t.Texto)
	if cuando != nil {
		avisoSinAgente()
	}
	return nil
}

func cmdPendientes() error {
	alm, err := almacen()
	if err != nil {
		return err
	}
	e, err := alm.Leer()
	if err != nil {
		return err
	}
	fmt.Println(e.Resumen())
	return nil
}

func cmdHecha(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("uso: mimus hecha <id>")
	}
	alm, err := almacen()
	if err != nil {
		return err
	}
	return alm.Modificar(func(e *estado.Estado) error {
		t, ok := e.Completar(args[0])
		if !ok {
			return fmt.Errorf("no hay tarea %q", args[0])
		}
		fmt.Println("hecha:", t.Texto)
		return nil
	})
}

func cmdBorrar(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("uso: mimus borrar <id>")
	}
	alm, err := almacen()
	if err != nil {
		return err
	}
	return alm.Modificar(func(e *estado.Estado) error {
		if !e.Borrar(args[0]) {
			return fmt.Errorf("no hay alarma ni tarea %q", args[0])
		}
		fmt.Println("borrado", args[0])
		return nil
	})
}
