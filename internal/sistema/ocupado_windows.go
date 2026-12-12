package sistema

import "golang.org/x/sys/windows"

var notificaciones = windows.NewLazySystemDLL("shell32.dll").NewProc("SHQueryUserNotificationState")

// Ocupado indica si Windows considera que no es buen momento para avisos:
// juego o app a pantalla completa, presentación o "no molestar" del sistema.
func Ocupado() bool {
	if notificaciones.Find() != nil {
		return false
	}
	var estado int32
	if r, _, _ := notificaciones.Call(uintptr(unsafePointer(&estado))); r != 0 {
		return false
	}
	switch estado {
	case 2, // QUNS_BUSY: app a pantalla completa
		3, // QUNS_RUNNING_D3D_FULL_SCREEN: juego
		4, // QUNS_PRESENTATION_MODE
		6: // QUNS_QUIET_TIME
		return true
	}
	return false
}
