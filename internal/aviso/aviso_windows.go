// Paquete aviso: muestra los mensajes del personaje como pop-up del sistema.
package aviso

import (
	"encoding/base64"
	"os"
	"os/exec"
	"syscall"
	"unicode/utf16"
)

// Toast nativo de Windows vía PowerShell. Los textos viajan por variables de
// entorno, nunca dentro del script, para que una frase no pueda inyectar código.
const script = `
$ErrorActionPreference = 'Stop'
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null
$tipo = if ($env:MIMUS_ICONO) { 'ToastImageAndText02' } else { 'ToastText02' }
$xml = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::$tipo)
$t = $xml.GetElementsByTagName('text')
$t.Item(0).AppendChild($xml.CreateTextNode($env:MIMUS_TITULO)) > $null
$t.Item(1).AppendChild($xml.CreateTextNode($env:MIMUS_MENSAJE)) > $null
if ($env:MIMUS_ICONO) { $xml.GetElementsByTagName('image').Item(0).SetAttribute('src', $env:MIMUS_ICONO) }
$n = [Windows.UI.Notifications.ToastNotification]::new($xml)
$app = '{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe'
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($app).Show($n)
`

var codificado = func() string {
	u := utf16.Encode([]rune(script))
	b := make([]byte, len(u)*2)
	for i, c := range u {
		b[2*i], b[2*i+1] = byte(c), byte(c>>8)
	}
	return base64.StdEncoding.EncodeToString(b)
}()

// Mostrar lanza un pop-up con título, mensaje e icono opcional (ruta absoluta).
func Mostrar(titulo, mensaje, icono string) error {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
		"-ExecutionPolicy", "Bypass", "-EncodedCommand", codificado)
	cmd.Env = append(os.Environ(),
		"MIMUS_TITULO="+titulo,
		"MIMUS_MENSAJE="+mensaje,
		"MIMUS_ICONO="+icono,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return cmd.Run()
}
