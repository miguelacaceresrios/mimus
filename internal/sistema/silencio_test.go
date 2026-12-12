package sistema

import (
	"testing"
	"time"
)

func TestEnHorario(t *testing.T) {
	h := func(s string) time.Time { x, _ := time.Parse("15:04", s); return x }
	casos := []struct {
		rango, hora string
		quiere      bool
	}{
		{"23:00-08:00", "23:30", true},
		{"23:00-08:00", "07:59", true},
		{"23:00-08:00", "08:00", false},
		{"23:00-08:00", "12:00", false},
		{"13:00-14:00", "13:30", true},
		{"13:00-14:00", "14:30", false},
		{"", "13:30", false},
		{"basura", "13:30", false},
	}
	for _, c := range casos {
		if got := EnHorario(c.rango, h(c.hora)); got != c.quiere {
			t.Errorf("EnHorario(%q, %s) = %v", c.rango, c.hora, got)
		}
	}
}
