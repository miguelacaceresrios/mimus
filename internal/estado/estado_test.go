package estado

import (
	"testing"
	"time"
)

var loc = time.Local

func fecha(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err != nil {
		panic(err)
	}
	return t
}

func TestProximaOcurrencia(t *testing.T) {
	casos := []struct{ hora, rep, desde, quiere string }{
		{"07:30", Unica, "2026-12-09 06:00", "2026-12-09 07:30"},
		{"07:30", Unica, "2026-12-09 08:00", "2026-12-10 07:30"},
		{"07:30", Diaria, "2026-12-09 07:30", "2026-12-10 07:30"},
		{"07:30", Laborables, "2026-12-11 08:00", "2026-12-14 07:30"}, // viernes -> lunes
	}
	for _, c := range casos {
		got, err := ProximaOcurrencia(c.hora, c.rep, fecha(c.desde))
		if err != nil || !got.Equal(fecha(c.quiere)) {
			t.Errorf("%v: got %v err %v, quiere %s", c, got, err, c.quiere)
		}
	}
	if _, err := ProximaOcurrencia("25:00", "", time.Now()); err == nil {
		t.Error("hora inválida aceptada")
	}
}

func TestRevisar(t *testing.T) {
	var e Estado
	ahora := fecha("2026-12-09 07:00")
	diaria, _ := e.NuevaAlarma("07:30", Diaria, "agua", ahora)
	e.NuevaAlarma("08:00", Unica, "", ahora)
	vence := fecha("2026-12-09 09:00")
	e.NuevaTarea("pagar luz", &vence, ahora)

	if ev := e.Revisar(fecha("2026-12-09 07:29"), 2*time.Minute); len(ev) != 0 {
		t.Fatalf("nada debería sonar aún: %v", ev)
	}
	ev := e.Revisar(fecha("2026-12-09 07:31"), 2*time.Minute)
	if len(ev) != 1 || ev[0].Nombre != "alarma.disparo" || ev[0].Vars["mensaje"] != "agua." {
		t.Fatalf("disparo: %v", ev)
	}
	if !e.Alarmas[0].Proxima.Equal(fecha("2026-12-10 07:30")) || e.Alarmas[0].ID != diaria.ID {
		t.Fatalf("la diaria debería reprogramarse: %v", e.Alarmas[0])
	}
	// El PC estuvo apagado: la de las 08:00 se avisa como perdida y la tarea vence.
	ev = e.Revisar(fecha("2026-12-09 10:00"), 2*time.Minute)
	if len(ev) != 2 || ev[0].Nombre != "alarma.perdida" || ev[1].Nombre != "tarea.vence" {
		t.Fatalf("perdida + tarea: %v", ev)
	}
	if len(e.Alarmas) != 1 {
		t.Fatalf("la alarma única debería eliminarse: %v", e.Alarmas)
	}
	if ev := e.Revisar(fecha("2026-12-09 10:01"), 2*time.Minute); len(ev) != 0 {
		t.Fatalf("la tarea no debe avisarse dos veces: %v", ev)
	}
}

func TestAlmacen(t *testing.T) {
	a, err := Abrir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var id string
	err = a.Modificar(func(e *Estado) error {
		x, err := e.NuevaTarea("probar", nil, time.Now())
		id = x.ID
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	a.Modificar(func(e *Estado) error { e.Completar(id); return nil })
	e, _ := a.Leer()
	if len(e.Tareas) != 1 || !e.Tareas[0].Hecha {
		t.Fatalf("estado: %+v", e)
	}
}
