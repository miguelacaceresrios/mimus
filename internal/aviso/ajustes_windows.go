package aviso

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// Ventana de ajustes: cada lista es "valor=Texto visible" separados por "|".
// Al guardar escribe "clave=valor" por línea en stdout.
const scriptAjustes = `
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName PresentationFramework, PresentationCore, WindowsBase
Add-Type -Namespace Mimus -Name Shell -MemberDefinition '[DllImport("shell32.dll", CharSet = CharSet.Unicode)] public static extern int SetCurrentProcessExplicitAppUserModelID(string id);'
[void][Mimus.Shell]::SetCurrentProcessExplicitAppUserModelID('Mimus.Ajustes')

$xaml = @'
<Window xmlns="http://schemas.microsoft.com/winfx/2006/xaml/presentation"
        xmlns:x="http://schemas.microsoft.com/winfx/2006/xaml"
        WindowStyle="None" AllowsTransparency="True" Background="Transparent"
        Width="460" SizeToContent="Height" WindowStartupLocation="CenterScreen" Title="Mimus · ajustes">
  <Window.Resources>
    <Style x:Key="Titulo" TargetType="Button">
      <Setter Property="Width" Value="40"/><Setter Property="Height" Value="30"/>
      <Setter Property="FontFamily" Value="Segoe MDL2 Assets"/><Setter Property="FontSize" Value="11"/>
      <Setter Property="Cursor" Value="Hand"/><Setter Property="Focusable" Value="False"/>
      <Setter Property="Template"><Setter.Value>
        <ControlTemplate TargetType="Button">
          <Border x:Name="F" Background="Transparent" CornerRadius="8"><ContentPresenter HorizontalAlignment="Center" VerticalAlignment="Center"/></Border>
          <ControlTemplate.Triggers>
            <Trigger Property="IsMouseOver" Value="True"><Setter TargetName="F" Property="Background" Value="#E81123"/><Setter Property="Foreground" Value="White"/></Trigger>
          </ControlTemplate.Triggers>
        </ControlTemplate>
      </Setter.Value></Setter>
    </Style>
    <Style x:Key="Boton" TargetType="Button">
      <Setter Property="Cursor" Value="Hand"/><Setter Property="FontWeight" Value="SemiBold"/>
      <Setter Property="Template"><Setter.Value>
        <ControlTemplate TargetType="Button">
          <Border x:Name="F" Background="{TemplateBinding Background}" BorderBrush="{TemplateBinding BorderBrush}" BorderThickness="1" CornerRadius="10" Padding="18,7">
            <ContentPresenter HorizontalAlignment="Center"/>
          </Border>
          <ControlTemplate.Triggers>
            <Trigger Property="IsMouseOver" Value="True"><Setter TargetName="F" Property="Opacity" Value="0.85"/></Trigger>
            <Trigger Property="IsPressed" Value="True"><Setter TargetName="F" Property="Opacity" Value="0.7"/></Trigger>
          </ControlTemplate.Triggers>
        </ControlTemplate>
      </Setter.Value></Setter>
    </Style>
  </Window.Resources>
  <Border x:Name="Marco" CornerRadius="16" BorderThickness="1.5" Padding="20,14,20,20">
    <Border.Effect><DropShadowEffect BlurRadius="24" ShadowDepth="3" Opacity="0.5"/></Border.Effect>
    <StackPanel>
      <DockPanel x:Name="Barra" Margin="0,0,0,14" Background="Transparent">
        <Button x:Name="Cerrar" DockPanel.Dock="Right" Style="{StaticResource Titulo}" Content="&#xE8BB;"/>
        <StackPanel Orientation="Horizontal" VerticalAlignment="Center">
          <TextBlock x:Name="Icono" Text="&#xE713;" FontFamily="Segoe MDL2 Assets" FontSize="16" Margin="0,2,10,0"/>
          <TextBlock x:Name="Titulo" Text="Ajustes" FontSize="17" FontWeight="SemiBold"/>
        </StackPanel>
      </DockPanel>
      <StackPanel x:Name="Campos"/>
      <StackPanel Orientation="Horizontal" HorizontalAlignment="Right" Margin="0,18,0,0">
        <Button x:Name="Cancelar" Content="Cancelar" Style="{StaticResource Boton}" Margin="0,0,10,0"/>
        <Button x:Name="Guardar" Content="Guardar" Style="{StaticResource Boton}" IsDefault="True"/>
      </StackPanel>
    </StackPanel>
  </Border>
</Window>
'@

$win = [Windows.Markup.XamlReader]::Parse($xaml)
$f = { param($n) $win.FindName($n) }
$conv = [Windows.Media.BrushConverter]::new()
$acento = $conv.ConvertFromString($env:MIMUS_ACENTO)
$tinta = $conv.ConvertFromString($env:MIMUS_TINTA)
$fuente = [Windows.Media.FontFamily]::new($env:MIMUS_FUENTE)
$base = [Windows.Media.ColorConverter]::ConvertFromString($env:MIMUS_FONDO)
$tope = [Windows.Media.Color]::FromArgb(255, [byte][Math]::Min(255, $base.R + 30), [byte][Math]::Min(255, $base.G + 14), [byte][Math]::Min(255, $base.B + 30))
$fondo = [Windows.Media.Color]::FromArgb(255, $base.R, $base.G, $base.B)

$marco = & $f 'Marco'
$marco.Background = [Windows.Media.LinearGradientBrush]::new($tope, $fondo, 90)
$marco.BorderBrush = $acento
$win.FontFamily = $fuente; $win.Foreground = $tinta
(& $f 'Icono').Foreground = $acento
(& $f 'Cerrar').Foreground = $tinta
$guardar = & $f 'Guardar'; $guardar.Background = $acento; $guardar.Foreground = $conv.ConvertFromString($env:MIMUS_PLACA_TINTA); $guardar.BorderBrush = $acento
$cancelar = & $f 'Cancelar'; $cancelar.Background = [Windows.Media.Brushes]::Transparent; $cancelar.Foreground = $tinta; $cancelar.BorderBrush = $conv.ConvertFromString('#55FFFFFF')

# Lista desplegable con estilo propio: fondo de la caja, texto claro, acento al pasar.
$comboXaml = @'
<ComboBox xmlns="http://schemas.microsoft.com/winfx/2006/xaml/presentation"
          xmlns:x="http://schemas.microsoft.com/winfx/2006/xaml" Height="34" Cursor="Hand">
  <ComboBox.Template>
    <ControlTemplate TargetType="ComboBox">
      <Grid>
        <ToggleButton IsChecked="{Binding IsDropDownOpen, RelativeSource={RelativeSource TemplatedParent}, Mode=TwoWay}" Focusable="False">
          <ToggleButton.Template>
            <ControlTemplate TargetType="ToggleButton">
              <Border x:Name="B" CornerRadius="10" Background="#1FFFFFFF" BorderBrush="#40FFFFFF" BorderThickness="1">
                <TextBlock Text="&#xE70D;" FontFamily="Segoe MDL2 Assets" FontSize="10" HorizontalAlignment="Right" VerticalAlignment="Center" Margin="0,0,12,0" Opacity="0.8"/>
              </Border>
              <ControlTemplate.Triggers>
                <Trigger Property="IsMouseOver" Value="True"><Setter TargetName="B" Property="Background" Value="#33FFFFFF"/></Trigger>
              </ControlTemplate.Triggers>
            </ControlTemplate>
          </ToggleButton.Template>
        </ToggleButton>
        <ContentPresenter Content="{TemplateBinding SelectionBoxItem}" Margin="12,0,30,0" VerticalAlignment="Center" IsHitTestVisible="False"/>
        <Popup IsOpen="{TemplateBinding IsDropDownOpen}" Placement="Bottom" AllowsTransparency="True" Focusable="False" PopupAnimation="Fade">
          <Border x:Name="Lista" CornerRadius="10" BorderThickness="1" Margin="0,4,0,0" Padding="4"
                  MinWidth="{Binding ActualWidth, RelativeSource={RelativeSource TemplatedParent}}">
            <ScrollViewer MaxHeight="260" VerticalScrollBarVisibility="Auto"><ItemsPresenter/></ScrollViewer>
          </Border>
        </Popup>
      </Grid>
    </ControlTemplate>
  </ComboBox.Template>
</ComboBox>
'@
$itemXaml = @'
<Style xmlns="http://schemas.microsoft.com/winfx/2006/xaml/presentation" TargetType="ComboBoxItem">
  <Setter Property="Padding" Value="10,6"/>
  <Setter Property="Cursor" Value="Hand"/>
  <Setter Property="Template"><Setter.Value>
    <ControlTemplate TargetType="ComboBoxItem">
      <Border x:Name="B" xmlns:x="http://schemas.microsoft.com/winfx/2006/xaml" CornerRadius="7" Padding="{TemplateBinding Padding}" Background="Transparent">
        <ContentPresenter/>
      </Border>
      <ControlTemplate.Triggers>
        <Trigger Property="IsHighlighted" Value="True"><Setter TargetName="B" Property="Background" Value="#33FFFFFF"/></Trigger>
        <Trigger Property="IsSelected" Value="True"><Setter Property="FontWeight" Value="SemiBold"/></Trigger>
      </ControlTemplate.Triggers>
    </ControlTemplate>
  </Setter.Value></Setter>
</Style>
'@
$estiloItem = [Windows.Markup.XamlReader]::Parse($itemXaml)
$campos = & $f 'Campos'
$controles = @{}

function Etiqueta($texto, $ayuda) {
  $sp = [Windows.Controls.StackPanel]::new(); $sp.Margin = [Windows.Thickness]::new(0, 10, 0, 6)
  $t = [Windows.Controls.TextBlock]::new(); $t.Text = $texto; $t.FontSize = 13.5; $t.FontWeight = 'SemiBold'
  [void]$sp.Children.Add($t)
  if ($ayuda) { $a = [Windows.Controls.TextBlock]::new(); $a.Text = $ayuda; $a.FontSize = 11.5; $a.Opacity = 0.6; $a.TextWrapping = 'Wrap'; [void]$sp.Children.Add($a) }
  [void]$campos.Children.Add($sp)
}

function Lista($clave, $texto, $ayuda, $opciones, $actual) {
  Etiqueta $texto $ayuda
  $c = [Windows.Markup.XamlReader]::Parse($comboXaml)
  $c.Foreground = $tinta; $c.FontSize = 13.5; $c.ItemContainerStyle = $estiloItem
  $c.ApplyTemplate() | Out-Null
  foreach ($op in ($opciones -split '\|')) {
    $k = $op.IndexOf('='); if ($k -lt 0) { continue }
    $it = [Windows.Controls.ComboBoxItem]::new()
    $it.Tag = $op.Substring(0, $k); $it.Content = $op.Substring($k + 1); $it.Foreground = $tinta
    [void]$c.Items.Add($it)
    if ($it.Tag -eq $actual) { $c.SelectedItem = $it }
  }
  if ($c.SelectedIndex -lt 0 -and $c.Items.Count -gt 0) { $c.SelectedIndex = 0 }
  $c.Add_Loaded({ param($s, $e)
    $l = $s.Template.FindName('Lista', $s)
    if ($l) { $l.Background = [Windows.Media.SolidColorBrush]::new($fondo); $l.BorderBrush = $acento }
  })
  [void]$campos.Children.Add($c)
  $controles[$clave] = $c
}

function Interruptor($clave, $texto, $ayuda, $actual) {
  $g = [Windows.Controls.Grid]::new(); $g.Margin = [Windows.Thickness]::new(0, 16, 0, 0)
  [void]$g.ColumnDefinitions.Add([Windows.Controls.ColumnDefinition]::new())
  $cd = [Windows.Controls.ColumnDefinition]::new(); $cd.Width = 'Auto'; [void]$g.ColumnDefinitions.Add($cd)
  $sp = [Windows.Controls.StackPanel]::new()
  $t = [Windows.Controls.TextBlock]::new(); $t.Text = $texto; $t.FontSize = 13.5; $t.FontWeight = 'SemiBold'; [void]$sp.Children.Add($t)
  if ($ayuda) { $a = [Windows.Controls.TextBlock]::new(); $a.Text = $ayuda; $a.FontSize = 11.5; $a.Opacity = 0.6; [void]$sp.Children.Add($a) }
  [void]$g.Children.Add($sp)
  # Interruptor dibujado: pista redondeada y bolita que se desliza.
  $pista = [Windows.Controls.Border]::new(); $pista.Width = 44; $pista.Height = 24; $pista.CornerRadius = [Windows.CornerRadius]::new(12)
  $pista.Cursor = 'Hand'; $pista.VerticalAlignment = 'Center'; $pista.BorderThickness = [Windows.Thickness]::new(1)
  $bola = [Windows.Shapes.Ellipse]::new(); $bola.Width = 16; $bola.Height = 16; $bola.HorizontalAlignment = 'Left'
  $bola.RenderTransform = [Windows.Media.TranslateTransform]::new()
  $pista.Child = $bola
  [Windows.Controls.Grid]::SetColumn($pista, 1)
  [void]$g.Children.Add($pista)
  $pista.Tag = [bool]($actual -eq 'si')
  $pintar = {
    param($p)
    $on = [bool]$p.Tag
    $p.Background = if ($on) { $acento } else { $conv.ConvertFromString('#22FFFFFF') }
    $p.BorderBrush = if ($on) { $acento } else { $conv.ConvertFromString('#55FFFFFF') }
    $p.Child.Fill = if ($on) { $conv.ConvertFromString($env:MIMUS_PLACA_TINTA) } else { $tinta }
    $p.Child.RenderTransform.X = if ($on) { 23 } else { 3 }
  }.GetNewClosure()
  & $pintar $pista
  $pista.Add_MouseLeftButtonUp({ param($s, $e) $s.Tag = -not [bool]$s.Tag; & $pintar $s }.GetNewClosure())
  [void]$campos.Children.Add($g)
  $controles[$clave] = $pista
}

Lista 'mod' 'Personaje' 'Quién te acompaña.' $env:MIMUS_A_MODS $env:MIMUS_V_MOD
# Vista previa del personaje elegido, debajo del selector.
$imgs = @{}
foreach ($par in ($env:MIMUS_A_IMGS -split '\|')) { $k = $par.IndexOf('='); if ($k -gt 0) { $imgs[$par.Substring(0, $k)] = $par.Substring($k + 1) } }
$vista = [Windows.Controls.Image]::new()
$vista.Height = 120; $vista.Margin = [Windows.Thickness]::new(0, 10, 0, 0); $vista.HorizontalAlignment = 'Center'
[Windows.Media.RenderOptions]::SetBitmapScalingMode($vista, 'HighQuality')
[void]$campos.Children.Add($vista)
$mostrarVista = {
  $sel = $controles['mod'].SelectedItem
  $ruta = if ($sel) { $imgs[[string]$sel.Tag] }
  if ($ruta -and (Test-Path -LiteralPath $ruta)) {
    $b = [Windows.Media.Imaging.BitmapImage]::new()
    $b.BeginInit(); $b.CacheOption = 'OnLoad'; $b.UriSource = [Uri]::new($ruta); $b.EndInit()
    $vista.Source = $b; $vista.Visibility = 'Visible'
  } else { $vista.Visibility = 'Collapsed' }
}
& $mostrarVista
$controles['mod'].Add_SelectionChanged({ & $mostrarVista })
Lista 'tamano' 'Tamaño del diálogo' '' 'personaje=Lo que diga el personaje|pequeno=Pequeño, en una esquina|novela=Grande, estilo novela visual' $env:MIMUS_V_TAMANO
Lista 'posicion' 'Posición' '' 'personaje=Lo que diga el personaje|abajo-derecha=Abajo a la derecha|abajo-izquierda=Abajo a la izquierda|abajo-centro=Abajo al centro|arriba-derecha=Arriba a la derecha|arriba-izquierda=Arriba a la izquierda' $env:MIMUS_V_POSICION
Lista 'charla' 'Charla espontánea' 'Cada cuánto habla sin que pase nada.' 'personaje=Lo que diga el personaje|no=Nunca (solo avisos)|15m=Cada 15 minutos|30m=Cada 30 minutos|1h=Cada hora|2h=Cada 2 horas' $env:MIMUS_V_CHARLA
Lista 'tranquilas' 'Horas tranquilas' 'Cada día, sin avisos ni charla en este horario.' 'no=Ninguna|22:00-08:00=De 22:00 a 08:00|23:00-08:00=De 23:00 a 08:00|00:00-09:00=De 00:00 a 09:00|13:00-14:00=De 13:00 a 14:00' $env:MIMUS_V_TRANQUILAS
Interruptor 'inicio' 'Arrancar con Windows' 'Al iniciar sesión, en segundo plano.' $env:MIMUS_V_INICIO

$cerrar = { $win.Close() }
(& $f 'Cerrar').Add_Click($cerrar)
$cancelar.Add_Click($cerrar)
$guardar.Add_Click({
  foreach ($k in $controles.Keys) {
    $c = $controles[$k]
    if ($c -is [Windows.Controls.ComboBox]) { if ($c.SelectedItem) { [Console]::Out.WriteLine($k + '=' + $c.SelectedItem.Tag) } }
    else { [Console]::Out.WriteLine($k + '=' + $(if ([bool]$c.Tag) { 'si' } else { 'no' })) }
  }
  [Console]::Out.WriteLine('guardar=1'); [Console]::Out.Flush()
  $win.Close()
})
(& $f 'Barra').Add_MouseLeftButtonDown({ param($s, $e) if ($e.OriginalSource -isnot [Windows.Controls.Button]) { try { $win.DragMove() } catch {} } })
$win.Add_KeyDown({ param($s, $e) if ($e.Key -eq 'Escape') { $win.Close() } })
if ($env:MIMUS_ICONO) {
  try {
    $ic = [Windows.Media.Imaging.BitmapImage]::new()
    $ic.BeginInit(); $ic.CacheOption = 'OnLoad'; $ic.UriSource = [Uri]::new($env:MIMUS_ICONO); $ic.EndInit()
    $lado = [Math]::Min($ic.PixelWidth, $ic.PixelHeight)
    $win.Icon = [Windows.Media.Imaging.CroppedBitmap]::new($ic, [Windows.Int32Rect]::new([int](($ic.PixelWidth - $lado) / 2), 0, $lado, $lado))
  } catch {}
}
if ($env:MIMUS_CAPTURA) {
  # Vista previa: dibuja la ventana en un PNG sin mostrarla.
  $win.Measure([Windows.Size]::new(460, [double]::PositiveInfinity))
  $tam = $win.Content.DesiredSize; if ($tam.Height -lt 100) { $tam = [Windows.Size]::new(460, 520) }
  $win.Content.Measure([Windows.Size]::new(460, [double]::PositiveInfinity))
  $tam = [Windows.Size]::new(460, $win.Content.DesiredSize.Height)
  $win.Content.Arrange([Windows.Rect]::new($tam)); $win.Content.UpdateLayout()
  $rtb = [Windows.Media.Imaging.RenderTargetBitmap]::new(460, [int]$tam.Height, 96, 96, [Windows.Media.PixelFormats]::Pbgra32)
  $rtb.Render($win.Content)
  $enc = [Windows.Media.Imaging.PngBitmapEncoder]::new(); $enc.Frames.Add([Windows.Media.Imaging.BitmapFrame]::Create($rtb))
  $fs = [IO.File]::Create($env:MIMUS_CAPTURA); $enc.Save($fs); $fs.Close()
  exit 0
}
[void]$win.ShowDialog()
`

// Opcion de una lista de ajustes.
type Opcion struct{ Valor, Texto, Imagen string }

// Ajustes describe la ventana: colores del personaje activo, personajes
// disponibles y valores actuales.
type Ajustes struct {
	Dialogo
	Icono   string
	Mods    []Opcion
	Valores map[string]string // mod, tamano, posicion, charla, inicio (si/no)
	Captura string            // si no está vacío, dibuja la ventana en este PNG y no la abre
}

// AbrirAjustes muestra la ventana; devuelve los valores elegidos o nil si se canceló.
func AbrirAjustes(a Ajustes) (map[string]string, error) {
	a.Dialogo.completar()
	script, err := archivoScript("ajustes", scriptAjustes)
	if err != nil {
		return nil, err
	}
	limpiar := func(s string) string { return strings.NewReplacer("|", "/", "=", "-", "\n", " ").Replace(s) }
	var mods []string
	var imgs []string
	for _, o := range a.Mods {
		mods = append(mods, limpiar(o.Valor)+"="+limpiar(o.Texto))
		if o.Imagen != "" {
			imgs = append(imgs, limpiar(o.Valor)+"="+strings.ReplaceAll(o.Imagen, "|", ""))
		}
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Sta",
		"-ExecutionPolicy", "Bypass", "-File", script)
	cmd.Env = append(os.Environ(),
		"MIMUS_ACENTO="+a.Acento,
		"MIMUS_FONDO="+a.Fondo,
		"MIMUS_TINTA="+a.Tinta,
		"MIMUS_PLACA_TINTA="+a.PlacaTinta,
		"MIMUS_FUENTE="+a.Fuente,
		"MIMUS_ICONO="+a.Icono,
		"MIMUS_A_MODS="+strings.Join(mods, "|"),
		"MIMUS_A_IMGS="+strings.Join(imgs, "|"),
		"MIMUS_CAPTURA="+a.Captura,
	)
	for _, k := range []string{"mod", "tamano", "posicion", "charla", "tranquilas", "inicio"} {
		cmd.Env = append(cmd.Env, "MIMUS_V_"+strings.ToUpper(k)+"="+limpiar(a.Valores[k]))
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(string(ee.Stderr)))
		}
		return nil, err
	}
	res := map[string]string{}
	for _, l := range strings.Split(string(out), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(l), "="); ok {
			res[k] = v
		}
	}
	if res["guardar"] != "1" {
		return nil, nil
	}
	delete(res, "guardar")
	return res, nil
}
