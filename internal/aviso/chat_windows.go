package aviso

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// Ventana de chat: escribes, Claude Code (claude -p) responde con la voz del
// personaje y el sprite cambia según la emoción que marque al inicio
// ("[feliz] ..."). La conversación sigue con -c dentro de su carpeta.
const scriptChat = `
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName PresentationFramework, PresentationCore, WindowsBase, System.Windows.Forms
# ID de aplicación propio: así la barra de tareas no la agrupa con PowerShell
# y muestra el icono del personaje en vez del de powershell.exe.
Add-Type -Namespace Mimus -Name Shell -MemberDefinition '[DllImport("shell32.dll", CharSet = CharSet.Unicode)] public static extern int SetCurrentProcessExplicitAppUserModelID(string id);'
[void][Mimus.Shell]::SetCurrentProcessExplicitAppUserModelID('Mimus.Chat')

$xaml = @'
<Window xmlns="http://schemas.microsoft.com/winfx/2006/xaml/presentation"
        xmlns:x="http://schemas.microsoft.com/winfx/2006/xaml"
        WindowStyle="None" AllowsTransparency="True" Background="Transparent"
        Topmost="True" Width="680" Height="540" MinWidth="420" MinHeight="320"
        ResizeMode="CanResizeWithGrip" ShowInTaskbar="True" WindowStartupLocation="CenterScreen">
  <Window.Resources>
    <Style x:Key="Titulo" TargetType="Button">
      <Setter Property="Width" Value="40"/>
      <Setter Property="Height" Value="30"/>
      <Setter Property="FontFamily" Value="Segoe MDL2 Assets"/>
      <Setter Property="FontSize" Value="11"/>
      <Setter Property="Cursor" Value="Hand"/>
      <Setter Property="Focusable" Value="False"/>
      <Setter Property="Template">
        <Setter.Value>
          <ControlTemplate TargetType="Button">
            <Border x:Name="Fondo" Background="Transparent" CornerRadius="8">
              <ContentPresenter HorizontalAlignment="Center" VerticalAlignment="Center"/>
            </Border>
            <ControlTemplate.Triggers>
              <Trigger Property="IsMouseOver" Value="True">
                <Setter TargetName="Fondo" Property="Background" Value="#33FFFFFF"/>
              </Trigger>
              <Trigger Property="IsPressed" Value="True">
                <Setter TargetName="Fondo" Property="Background" Value="#55FFFFFF"/>
              </Trigger>
              <MultiTrigger>
                <MultiTrigger.Conditions>
                  <Condition Property="IsMouseOver" Value="True"/>
                  <Condition Property="Tag" Value="cerrar"/>
                </MultiTrigger.Conditions>
                <Setter TargetName="Fondo" Property="Background" Value="#E81123"/>
                <Setter Property="Foreground" Value="White"/>
              </MultiTrigger>
            </ControlTemplate.Triggers>
          </ControlTemplate>
        </Setter.Value>
      </Setter>
    </Style>
    <Style x:Key="Principal" TargetType="Button">
      <Setter Property="Cursor" Value="Hand"/>
      <Setter Property="Template">
        <Setter.Value>
          <ControlTemplate TargetType="Button">
            <Border x:Name="Fondo" Background="{TemplateBinding Background}" CornerRadius="10" Padding="16,6">
              <ContentPresenter HorizontalAlignment="Center" VerticalAlignment="Center"/>
            </Border>
            <ControlTemplate.Triggers>
              <Trigger Property="IsMouseOver" Value="True"><Setter TargetName="Fondo" Property="Opacity" Value="0.85"/></Trigger>
              <Trigger Property="IsPressed" Value="True"><Setter TargetName="Fondo" Property="Opacity" Value="0.7"/></Trigger>
              <Trigger Property="IsEnabled" Value="False"><Setter TargetName="Fondo" Property="Opacity" Value="0.45"/></Trigger>
            </ControlTemplate.Triggers>
          </ControlTemplate>
        </Setter.Value>
      </Setter>
    </Style>
    <Style x:Key="Caja" TargetType="TextBox">
      <Setter Property="Template">
        <Setter.Value>
          <ControlTemplate TargetType="TextBox">
            <Border x:Name="Borde" CornerRadius="10" Background="{TemplateBinding Background}"
                    BorderBrush="{TemplateBinding BorderBrush}" BorderThickness="1" Padding="{TemplateBinding Padding}">
              <ScrollViewer x:Name="PART_ContentHost" VerticalScrollBarVisibility="Auto"/>
            </Border>
            <ControlTemplate.Triggers>
              <Trigger Property="IsKeyboardFocused" Value="True"><Setter TargetName="Borde" Property="BorderThickness" Value="1.6"/></Trigger>
            </ControlTemplate.Triggers>
          </ControlTemplate>
        </Setter.Value>
      </Setter>
    </Style>
  </Window.Resources>
  <Border x:Name="Marco" CornerRadius="16" BorderThickness="1.5" Padding="14">
    <Border.Effect><DropShadowEffect BlurRadius="24" ShadowDepth="3" Opacity="0.5"/></Border.Effect>
    <Grid>
      <Grid.RowDefinitions>
        <RowDefinition Height="Auto"/><RowDefinition Height="*"/><RowDefinition Height="Auto"/>
      </Grid.RowDefinitions>
      <Grid.ColumnDefinitions>
        <ColumnDefinition Width="190"/><ColumnDefinition Width="*"/>
      </Grid.ColumnDefinitions>
      <DockPanel Grid.ColumnSpan="2" x:Name="Barra" Margin="0,0,0,10">
        <Button x:Name="Cerrar" DockPanel.Dock="Right" Style="{StaticResource Titulo}" Tag="cerrar" Content="&#xE8BB;" ToolTip="Cerrar (Esc)"/>
        <Button x:Name="Maxi" DockPanel.Dock="Right" Style="{StaticResource Titulo}" Content="&#xE922;" ToolTip="Maximizar"/>
        <Button x:Name="Mini" DockPanel.Dock="Right" Style="{StaticResource Titulo}" Content="&#xE921;" ToolTip="Minimizar"/>
        <Button x:Name="Fijar" DockPanel.Dock="Right" Style="{StaticResource Titulo}" Content="&#xE840;" ToolTip="Siempre visible: activado" Margin="0,0,6,0"/>
        <StackPanel Orientation="Horizontal" VerticalAlignment="Center">
          <TextBlock x:Name="Corazon" Text="&#x2661;" FontSize="18" Margin="2,0,8,0" VerticalAlignment="Center"/>
          <TextBlock x:Name="Nombre" FontSize="17" FontWeight="SemiBold" VerticalAlignment="Center"/>
          <TextBlock x:Name="Sub" Text="" FontSize="12" Opacity="0.6" VerticalAlignment="Center" Margin="0,2,0,0"/>
        </StackPanel>
      </DockPanel>
      <Image x:Name="Sprite" Grid.Row="1" Grid.RowSpan="2" VerticalAlignment="Bottom" Stretch="Uniform"
             RenderOptions.BitmapScalingMode="HighQuality" Margin="0,0,10,0"/>
      <ScrollViewer x:Name="Desliza" Grid.Row="1" Grid.Column="1" VerticalScrollBarVisibility="Auto">
        <StackPanel x:Name="Historial"/>
      </ScrollViewer>
      <Grid Grid.Row="2" Grid.Column="1" Margin="0,10,0,0">
        <Grid.ColumnDefinitions><ColumnDefinition Width="*"/><ColumnDefinition Width="Auto"/></Grid.ColumnDefinitions>
        <TextBox x:Name="Entrada" Style="{StaticResource Caja}" Padding="10,7" BorderThickness="1" TextWrapping="Wrap"
                 AcceptsReturn="False" MaxHeight="90" VerticalScrollBarVisibility="Auto"/>
        <Button x:Name="Enviar" Grid.Column="1" Content="Enviar" Margin="8,0,0,0" Style="{StaticResource Principal}" FontWeight="SemiBold"/>
      </Grid>
    </Grid>
  </Border>
</Window>
'@

$win = [Windows.Markup.XamlReader]::Parse($xaml)
$f = { param($n) $win.FindName($n) }
$conv = [Windows.Media.BrushConverter]::new()
$acento = $conv.ConvertFromString($env:MIMUS_ACENTO)
$tinta = $conv.ConvertFromString($env:MIMUS_TINTA)
$fuente = [Windows.Media.FontFamily]::new($env:MIMUS_FUENTE)

$marco = & $f 'Marco'
$marco.BorderBrush = $acento
$nombre = & $f 'Nombre'; $nombre.Text = $env:MIMUS_NOMBRE; $nombre.Foreground = $tinta; $nombre.FontFamily = $fuente
(& $f 'Corazon').Foreground = $acento
$sub = & $f 'Sub'; $sub.Foreground = $tinta; $sub.FontFamily = $fuente
if ($env:MIMUS_SUBTITULO) { $sub.Text = '  ·  ' + $env:MIMUS_SUBTITULO }
# Fondo con degradado suave y línea de acento bajo la barra.
$base = [Windows.Media.ColorConverter]::ConvertFromString($env:MIMUS_FONDO)
$ac = [Windows.Media.ColorConverter]::ConvertFromString($env:MIMUS_ACENTO)
$tope = [Windows.Media.Color]::FromArgb($base.A, [byte][Math]::Min(255, $base.R + 30), [byte][Math]::Min(255, $base.G + 14), [byte][Math]::Min(255, $base.B + 30))
$marco.Background = [Windows.Media.LinearGradientBrush]::new($tope, $base, 90)
$barra = & $f 'Barra'
$barra.Margin = [Windows.Thickness]::new(0, 0, 0, 12)
$cerrar = & $f 'Cerrar'; $cerrar.Foreground = $tinta
$entrada = & $f 'Entrada'; $entrada.FontFamily = $fuente; $entrada.FontSize = 14
$entrada.Background = $conv.ConvertFromString('#1FFFFFFF'); $entrada.Foreground = $tinta
$entrada.ToolTip = $env:MIMUS_PISTA
$entrada.Resources.Add([Windows.SystemColors]::HighlightBrushKey, $acento)
$entrada.Add_GotFocus({ $entrada.BorderBrush = $acento })

$entrada.CaretBrush = $tinta; $entrada.BorderBrush = $acento
$enviar = & $f 'Enviar'; if ($env:MIMUS_ENVIAR) { $enviar.Content = $env:MIMUS_ENVIAR }; $enviar.Background = $acento; $enviar.Foreground = $conv.ConvertFromString($env:MIMUS_PLACA_TINTA)
$historial = & $f 'Historial'; $desliza = & $f 'Desliza'

# Sprites por emoción: "emocion=ruta" separados por "|".
$sprites = @{}
foreach ($par in ($env:MIMUS_SPRITES -split '\|')) {
  $k = $par.IndexOf('='); if ($k -gt 0) { $sprites[$par.Substring(0, $k)] = $par.Substring($k + 1) }
}
$sprite = & $f 'Sprite'
$win.Title = $env:MIMUS_NOMBRE + ' · chat'
if ($env:MIMUS_ICONO) {
  try {
    $ic = [Windows.Media.Imaging.BitmapImage]::new()
    $ic.BeginInit(); $ic.CacheOption = 'OnLoad'; $ic.UriSource = [Uri]::new($env:MIMUS_ICONO); $ic.EndInit()
    $lado = [Math]::Min($ic.PixelWidth, $ic.PixelHeight)
    $win.Icon = [Windows.Media.Imaging.CroppedBitmap]::new($ic, [Windows.Int32Rect]::new([int](($ic.PixelWidth - $lado) / 2), 0, $lado, $lado))
  } catch {}
}
function PonerSprite($emo) {
  $ruta = $sprites[$emo]; if (-not $ruta) { $ruta = $sprites['neutral'] }
  if (-not $ruta) { return }
  $bmp = [Windows.Media.Imaging.BitmapImage]::new()
  $bmp.BeginInit(); $bmp.CacheOption = 'OnLoad'; $bmp.UriSource = [Uri]::new($ruta); $bmp.EndInit()
  $sprite.Source = $bmp
}
PonerSprite 'neutral'

function Burbuja($quien, $texto, $mia) {
  $b = [Windows.Controls.Border]::new()
  $b.CornerRadius = [Windows.CornerRadius]::new(12)
  $b.Padding = [Windows.Thickness]::new(12, 8, 12, 9)
  $b.Margin = if ($mia) { [Windows.Thickness]::new(60, 4, 4, 4) } else { [Windows.Thickness]::new(4, 4, 40, 4) }
  $b.HorizontalAlignment = if ($mia) { 'Right' } else { 'Left' }
  $b.CornerRadius = if ($mia) { [Windows.CornerRadius]::new(14, 14, 4, 14) } else { [Windows.CornerRadius]::new(14, 14, 14, 4) }
  if ($mia) {
    $b.Background = [Windows.Media.SolidColorBrush]::new([Windows.Media.Color]::FromArgb(70, $ac.R, $ac.G, $ac.B))
  } else {
    $b.Background = $conv.ConvertFromString('#2A000000')
    $b.BorderBrush = [Windows.Media.SolidColorBrush]::new([Windows.Media.Color]::FromArgb(140, $ac.R, $ac.G, $ac.B))
    $b.BorderThickness = [Windows.Thickness]::new(1)
  }
  $t = [Windows.Controls.TextBox]::new()
  $t.Text = $texto; $t.TextWrapping = 'Wrap'; $t.IsReadOnly = $true
  $t.Background = [Windows.Media.Brushes]::Transparent; $t.BorderThickness = [Windows.Thickness]::new(0)
  $t.Foreground = $tinta; $t.FontFamily = $fuente; $t.FontSize = 14
  $b.Child = $t
  [void]$historial.Children.Add($b)
  $desliza.ScrollToEnd()
  $t
}

$script:sesion = ''
$script:proc = $null
$script:pensando = $null
$script:puntos = 0
$script:texto = ''
$script:emo = ''
$script:linea = $null
$script:inicio = [DateTime]::Now

# Muestra lo recibido hasta ahora: la etiqueta [emocion] del inicio cambia el
# sprite y no se muestra.
function Pintar {
  $t = $script:texto.TrimStart()
  if ($t.StartsWith('[')) {
    $k = $t.IndexOf(']')
    if ($k -lt 0) { return }  # la etiqueta aún no llega completa
    $e = $t.Substring(1, $k - 1).Trim().ToLower()
    if ($e -match '^[a-z_-]{1,32}$' -and $e -ne $script:emo) { $script:emo = $e; PonerSprite $e }
    $t = $t.Substring($k + 1).TrimStart()
  }
  if ($t) { $script:pensando.Text = $t; $desliza.ScrollToEnd() }
}

function Terminar($error) {
  $reloj.Stop()
  if ($script:proc -and -not $script:proc.HasExited) { try { $script:proc.Kill() } catch {} }
  $script:proc = $null; $script:linea = $null
  if (-not $script:texto.Trim()) {
    $err = ''
    try { $err = $script:errores.Result.Trim() } catch {}
    $script:pensando.Text = if ($error) { $error } elseif ($err) { 'No pude hablar con Claude: ' + $err } else { 'No me llegó respuesta...' }
    PonerSprite 'triste'
  }
  $entrada.IsEnabled = $true; $enviar.IsEnabled = $true; [void]$entrada.Focus()
}

# Lee la salida de Claude (una línea JSON por evento) sin bloquear la ventana.
$reloj = [Windows.Threading.DispatcherTimer]::new()
$reloj.Interval = [TimeSpan]::FromMilliseconds(40)
$reloj.Add_Tick({
  $p = $script:proc
  if ($p -eq $null) { $reloj.Stop(); return }
  if (-not $script:texto) {
    $script:puntos = ($script:puntos + 1) % 30
    $script:pensando.Text = '.' * ([int][Math]::Floor($script:puntos / 10) + 1)
  }
  if (([DateTime]::Now - $script:inicio).TotalSeconds -gt 300) { Terminar 'Claude tardó demasiado. Inténtalo otra vez.'; return }
  for ($n = 0; $n -lt 50; $n++) {
    if ($script:linea -eq $null) { $script:linea = $p.StandardOutput.ReadLineAsync() }
    if (-not $script:linea.IsCompleted) { return }
    $l = $script:linea.Result
    $script:linea = $null
    if ($l -eq $null) { Terminar $null; return }  # fin de la salida
    if (-not $l.Trim()) { continue }
    try { $ev = $l | ConvertFrom-Json } catch { continue }
    switch ($ev.type) {
      'system' { if ($ev.session_id) { $script:sesion = $ev.session_id } }
      'stream_event' {
        $d = $ev.event.delta
        if ($ev.event.type -eq 'content_block_delta' -and $d.type -eq 'text_delta') { $script:texto += $d.text; Pintar }
      }
      'result' {
        if ($ev.session_id) { $script:sesion = $ev.session_id }
        if ($ev.result -and $ev.result.Length -gt $script:texto.Length) { $script:texto = [string]$ev.result; Pintar }
        if ($ev.is_error -and -not $script:texto) { Terminar ('Claude respondió con un error: ' + $ev.result); return }
      }
    }
  }
})

$mandar = {
  $msg = $entrada.Text.Trim()
  if (-not $msg -or $script:proc -ne $null) { return }
  $entrada.Text = ''
  [void](Burbuja 'yo' $msg $true)
  $script:pensando = Burbuja $env:MIMUS_NOMBRE '.' $false
  $script:texto = ''; $script:emo = ''; $script:puntos = 0; $script:inicio = [DateTime]::Now
  $entrada.IsEnabled = $false; $enviar.IsEnabled = $false
  $psi = [Diagnostics.ProcessStartInfo]::new($env:MIMUS_CLAUDE)
  $args = @('-p', '--output-format', 'stream-json', '--verbose', '--include-partial-messages',
            '--permission-mode', 'default', '--append-system-prompt', ('"' + ($env:MIMUS_PERSONA -replace '"', "'") + '"'))
  # Sigue la misma conversación mientras la ventana esté abierta.
  if ($script:sesion -match '^[0-9a-fA-F-]{8,64}$') { $args += @('--resume', $script:sesion) }
  $psi.Arguments = $args -join ' '
  $psi.WorkingDirectory = $env:MIMUS_CHAT_DIR
  $psi.UseShellExecute = $false; $psi.CreateNoWindow = $true
  $psi.RedirectStandardInput = $true; $psi.RedirectStandardOutput = $true; $psi.RedirectStandardError = $true
  $psi.StandardOutputEncoding = [Text.UTF8Encoding]::new($false); $psi.StandardErrorEncoding = [Text.UTF8Encoding]::new($false)
  try {
    $p = [Diagnostics.Process]::Start($psi)
    $w = [IO.StreamWriter]::new($p.StandardInput.BaseStream, [Text.UTF8Encoding]::new($false))
    $w.Write($msg); $w.Close()
    $script:errores = $p.StandardError.ReadToEndAsync()
    $script:proc = $p
    PonerSprite 'neutral'
    $reloj.Start()
  } catch {
    $script:pensando.Text = 'No encontré Claude Code: ' + $_
    PonerSprite 'triste'
    $entrada.IsEnabled = $true; $enviar.IsEnabled = $true
  }
}

$enviar.Add_Click($mandar)
$entrada.Add_KeyDown({ param($s, $e) if ($e.Key -eq 'Return') { $e.Handled = $true; & $mandar } })
$cerrar.Add_Click({ $win.Close() })
$mini = & $f 'Mini'; $maxi = & $f 'Maxi'; $fijar = & $f 'Fijar'
foreach ($b in @($mini, $maxi)) { $b.Foreground = $tinta }
$fijar.Foreground = $acento
$mini.Add_Click({ $win.WindowState = 'Minimized' })
$alternar = { if ($win.WindowState -eq 'Maximized') { $win.WindowState = 'Normal' } else { $win.WindowState = 'Maximized' } }
$maxi.Add_Click($alternar)
$fijar.Add_Click({
  $win.Topmost = -not $win.Topmost
  $fijar.Foreground = if ($win.Topmost) { $acento } else { $tinta }
  $fijar.Content = if ($win.Topmost) { [string][char]0xE840 } else { [string][char]0xE718 }
  $fijar.ToolTip = if ($win.Topmost) { 'Siempre visible: activado' } else { 'Siempre visible: desactivado' }
})
# Al maximizar: sin esquinas redondeadas, sin margen y con el icono de restaurar.
$win.Add_StateChanged({
  $max = $win.WindowState -eq 'Maximized'
  $marco.CornerRadius = [Windows.CornerRadius]::new($(if ($max) { 0 } else { 16 }))
  $maxi.Content = if ($max) { [string][char]0xE923 } else { [string][char]0xE922 }
  $maxi.ToolTip = if ($max) { 'Restaurar' } else { 'Maximizar' }
})
# Maximizada no debe tapar la barra de tareas.
$win.MaxHeight = [Windows.SystemParameters]::WorkArea.Height + 8
(& $f 'Barra').Add_MouseLeftButtonDown({
  param($s, $e)
  if ($e.ClickCount -eq 2) { & $alternar; return }
  if ($e.OriginalSource -is [Windows.Controls.Button]) { return }
  if ($win.WindowState -eq 'Maximized') {
    # Restaurar bajo el cursor, como una ventana normal.
    $pos = $e.GetPosition($win); $rel = $pos.X / $win.ActualWidth
    $win.WindowState = 'Normal'
    $win.Left = [Windows.Forms.Cursor]::Position.X - $win.Width * $rel
    $win.Top = [Windows.Forms.Cursor]::Position.Y - 20
  }
  try { $win.DragMove() } catch {}
})
$win.Add_KeyDown({ param($s, $e) if ($e.Key -eq 'Escape') { $win.Close() } })
$win.Add_Closed({ if ($script:proc -ne $null -and -not $script:proc.HasExited) { try { $script:proc.Kill() } catch {} } })
$win.Add_ContentRendered({ [void]$entrada.Focus() })

if ($env:MIMUS_HISTORIAL) {
  # Modo historial: solo lectura, cada aviso con su hora; sin caja de texto.
  $entrada.Parent.Visibility = 'Collapsed'
  foreach ($e in ($env:MIMUS_HISTORIAL -split [char]0x1E)) {
    $k = $e.IndexOf([char]0x1F); if ($k -lt 0) { continue }
    $t = Burbuja '' ($e.Substring($k + 1)) $false
    $hora = [Windows.Controls.TextBlock]::new(); $hora.Text = $e.Substring(0, $k)
    $hora.FontSize = 11; $hora.Opacity = 0.55; $hora.Foreground = $tinta; $hora.Margin = [Windows.Thickness]::new(8, 0, 0, 6)
    [void]$historial.Children.Add($hora)
  }
  if ($historial.Children.Count -eq 0) { [void](Burbuja '' $env:MIMUS_SALUDO $false) }
  $win.Add_ContentRendered({ $desliza.ScrollToEnd() })
} else {
  [void](Burbuja $env:MIMUS_NOMBRE $env:MIMUS_SALUDO $false)
}
[void]$win.ShowDialog()
`

// Chat describe la ventana de chat con Claude.
type Chat struct {
	Dialogo        // nombre, colores y fuente (se validan igual)
	Claude  string // ruta de claude.exe
	Persona string // instrucciones que se agregan al prompt de sistema
	Dir     string // carpeta de trabajo (ahí vive la conversación)
	Saludo  string // primera burbuja
	Sprites map[string]string

	// Textos de la interfaz, definidos por el mod.
	Subtitulo, Enviar, Pista, Pensando string

	// Historial: si no está vacío, la ventana muestra estos avisos y no chatea.
	Historial []Aviso
}

// Aviso ya mostrado, para la ventana de historial.
type Aviso struct{ Hora, Texto string }

// AbrirChat muestra la ventana y bloquea hasta que se cierra.
func AbrirChat(c Chat) error {
	c.Dialogo.completar()
	script, err := archivoScript("chat", scriptChat)
	if err != nil {
		return err
	}
	var sp []string
	for k, v := range c.Sprites {
		sp = append(sp, k+"="+strings.ReplaceAll(v, "|", ""))
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Sta",
		"-ExecutionPolicy", "Bypass", "-File", script)
	// Si Mimus se lanzó desde una sesión de Claude Code hereda CLAUDECODE y
	// claude -p se negaría a arrancar; el chat es una sesión independiente.
	var entorno []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(kv), "CLAUDECODE=") {
			entorno = append(entorno, kv)
		}
	}
	cmd.Env = append(entorno,
		"MIMUS_NOMBRE="+c.Nombre,
		"MIMUS_ACENTO="+c.Acento,
		"MIMUS_FONDO="+c.Fondo,
		"MIMUS_TINTA="+c.Tinta,
		"MIMUS_PLACA_TINTA="+c.PlacaTinta,
		"MIMUS_FUENTE="+c.Fuente,
		"MIMUS_CLAUDE="+c.Claude,
		"MIMUS_PERSONA="+c.Persona,
		"MIMUS_CHAT_DIR="+c.Dir,
		"MIMUS_SALUDO="+c.Saludo,
		"MIMUS_HISTORIAL="+unirHistorial(c.Historial),
		"MIMUS_SUBTITULO="+c.Subtitulo,
		"MIMUS_ENVIAR="+c.Enviar,
		"MIMUS_PISTA="+c.Pista,
		"MIMUS_ICONO="+c.Sprites["neutral"],
		"MIMUS_SPRITES="+strings.Join(sp, "|"),
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// unirHistorial empaqueta los avisos con separadores de control (no aparecen en texto normal).
func unirHistorial(h []Aviso) string {
	limpiar := strings.NewReplacer("\x1e", " ", "\x1f", " ")
	var b strings.Builder
	for i, a := range h {
		if i > 0 {
			b.WriteByte(0x1E)
		}
		b.WriteString(limpiar.Replace(a.Hora))
		b.WriteByte(0x1F)
		b.WriteString(limpiar.Replace(a.Texto))
	}
	return b.String()
}
