package aviso

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// Cuadro de diálogo estilo novela visual con WPF: sprite, placa con el nombre y
// texto que se escribe letra a letra. Todo dato variable llega por variables de
// entorno y se asigna por código, nunca dentro del XAML ni del script.
// Con MIMUS_CAPTURA no abre ventana: dibuja el diálogo completo en ese PNG.
const scriptDialogo = `
$ErrorActionPreference = 'Stop'
function Anotar($t) { if ($env:MIMUS_REGISTRO) { Add-Content -LiteralPath $env:MIMUS_REGISTRO -Value ((Get-Date -Format 'yyyy-MM-dd HH:mm:ss') + ' dialogo: ' + $t) } }
trap { Anotar ("error: " + $_); exit 1 }
Add-Type -AssemblyName PresentationFramework, PresentationCore, WindowsBase

$xaml = @'
<Window xmlns="http://schemas.microsoft.com/winfx/2006/xaml/presentation"
        xmlns:x="http://schemas.microsoft.com/winfx/2006/xaml"
        WindowStyle="None" AllowsTransparency="True" Background="Transparent"
        Topmost="True" ShowInTaskbar="False" ShowActivated="False"
        ResizeMode="NoResize" Opacity="0" Cursor="Hand">
  <Grid x:Name="Raiz">
    <Image x:Name="Sprite" VerticalAlignment="Bottom" Stretch="Uniform"
           RenderOptions.BitmapScalingMode="HighQuality" RenderTransformOrigin="0.5,1">
      <Image.RenderTransform>
        <TransformGroup>
          <ScaleTransform x:Name="SpriteEscala"/>
          <TranslateTransform x:Name="SpriteY" Y="18"/>
        </TransformGroup>
      </Image.RenderTransform>
    </Image>
    <Image x:Name="Marca" HorizontalAlignment="Left" VerticalAlignment="Top" Stretch="Uniform"
           Visibility="Collapsed" Opacity="0" RenderTransformOrigin="0.5,0.5"
           RenderOptions.BitmapScalingMode="HighQuality">
      <Image.RenderTransform>
        <TransformGroup>
          <ScaleTransform x:Name="MarcaEscala"/>
          <TranslateTransform x:Name="MarcaY"/>
        </TransformGroup>
      </Image.RenderTransform>
    </Image>
    <TextBlock x:Name="Onoma" HorizontalAlignment="Left" VerticalAlignment="Top"
               Visibility="Collapsed" Opacity="0" FontWeight="Black" RenderTransformOrigin="0.5,0.5">
      <TextBlock.RenderTransform>
        <TransformGroup>
          <ScaleTransform x:Name="OnomaEscala"/>
          <RotateTransform Angle="-12"/>
        </TransformGroup>
      </TextBlock.RenderTransform>
    </TextBlock>
    <Border x:Name="Caja" VerticalAlignment="Bottom" Margin="8,0,8,8" BorderThickness="1.5">
      <Border.RenderTransform><TranslateTransform x:Name="CajaX"/></Border.RenderTransform>
      <Border.Effect><DropShadowEffect BlurRadius="22" ShadowDepth="3" Opacity="0.45"/></Border.Effect>
      <Grid>
        <TextBlock x:Name="Texto" TextWrapping="Wrap">
          <TextBlock.RenderTransform><TranslateTransform x:Name="TextoT"/></TextBlock.RenderTransform>
        </TextBlock>
        <TextBlock x:Name="Indicador" Text="&#x25BC;" FontSize="11" Opacity="0"
                   HorizontalAlignment="Right" VerticalAlignment="Bottom"/>
      </Grid>
    </Border>
    <StackPanel x:Name="Opciones" VerticalAlignment="Bottom" HorizontalAlignment="Center"
                Orientation="Horizontal" Visibility="Collapsed"/>
    <Border x:Name="Placa" VerticalAlignment="Bottom" CornerRadius="9" Padding="16,5,16,6">
      <Border.Effect><DropShadowEffect BlurRadius="10" ShadowDepth="1" Opacity="0.35"/></Border.Effect>
      <TextBlock x:Name="Nombre" FontWeight="SemiBold"/>
    </Border>
  </Grid>
</Window>
'@

$win = [Windows.Markup.XamlReader]::Parse($xaml)
$f = { param($n) $win.FindName($n) }
$conv = [Windows.Media.BrushConverter]::new()
$colores = [Windows.Media.ColorConverter]
$fuente = [Windows.Media.FontFamily]::new($env:MIMUS_FUENTE)
$n = { param($v) [double]::Parse($v, [Globalization.CultureInfo]::InvariantCulture) }

$ancho     = & $n $env:MIMUS_ANCHO
$cajaAlto  = & $n $env:MIMUS_CAJA_ALTO
$spriteAlto = & $n $env:MIMUS_SPRITE_ALTO
$redondeo  = & $n $env:MIMUS_REDONDEO
$tamTexto  = & $n $env:MIMUS_TAM_TEXTO
$izq       = $env:MIMUS_SPRITE_LADO -eq 'izquierda'

$caja = & $f 'Caja'
$caja.Height = $cajaAlto
$caja.CornerRadius = [Windows.CornerRadius]::new($redondeo)
$base = $colores::ConvertFromString($env:MIMUS_FONDO)
# Degradado por brillo, no por transparencia: así no se transparenta el sprite.
$arriba = [Windows.Media.Color]::FromArgb($base.A, [byte][Math]::Min(255, $base.R + 22), [byte][Math]::Min(255, $base.G + 16), [byte][Math]::Min(255, $base.B + 26))
$caja.Background = [Windows.Media.LinearGradientBrush]::new($arriba, $base, 90)
$caja.BorderBrush = $conv.ConvertFromString($env:MIMUS_ACENTO)
$caja.BorderThickness = [Windows.Thickness]::new((& $n $env:MIMUS_BORDE))
$caja.Padding = [Windows.Thickness]::new(24, ($tamTexto + 12), 24, 14)

$placa = & $f 'Placa'
$placa.Background = $conv.ConvertFromString($env:MIMUS_ACENTO)
$placa.CornerRadius = [Windows.CornerRadius]::new([Math]::Min($redondeo, 12))
$placa.Margin = [Windows.Thickness]::new(30, 0, 30, ($cajaAlto - 7))
$placa.HorizontalAlignment = if ($izq) { 'Right' } else { 'Left' }
$nombre = & $f 'Nombre'
$nombre.Text = $env:MIMUS_NOMBRE; $nombre.FontFamily = $fuente
$nombre.FontSize = [Math]::Max(11, $tamTexto - 2)
$nombre.Foreground = $conv.ConvertFromString($env:MIMUS_PLACA_TINTA)

$texto = & $f 'Texto'
$tinta = if ($env:MIMUS_FX_COLOR) { $conv.ConvertFromString($env:MIMUS_FX_COLOR) } else { $conv.ConvertFromString($env:MIMUS_TINTA) }
$texto.Foreground = $tinta
function Resplandor($color, $radio) {
  $ef = [Windows.Media.Effects.DropShadowEffect]::new()
  $ef.Color = $colores::ConvertFromString($color); $ef.ShadowDepth = 0; $ef.BlurRadius = $radio; $ef.Opacity = 0.95
  $ef
}
if ($env:MIMUS_FX_BRILLO) { $texto.Effect = Resplandor $env:MIMUS_FX_BRILLO 14 }
$texto.FontFamily = $fuente; $texto.FontSize = $tamTexto; $texto.LineHeight = $tamTexto * 1.45
$ind = & $f 'Indicador'; $ind.Foreground = $conv.ConvertFromString($env:MIMUS_ACENTO)

$sprite = & $f 'Sprite'
$hayImagen = [bool]$env:MIMUS_IMAGEN -and $spriteAlto -gt 0
if ($hayImagen) {
  $bmp = [Windows.Media.Imaging.BitmapImage]::new()
  $bmp.BeginInit(); $bmp.CacheOption = 'OnLoad'; $bmp.UriSource = [Uri]::new($env:MIMUS_IMAGEN); $bmp.EndInit()
  $sprite.Source = $bmp
  if ($env:MIMUS_FX_AURA) { $sprite.Effect = Resplandor $env:MIMUS_FX_AURA 32 }
  # Parpadeo opcional: <emocion>_parpadeo.png junto a la imagen, cada 3-6 s.
  $rutaParpadeo = [IO.Path]::Combine([IO.Path]::GetDirectoryName($env:MIMUS_IMAGEN), [IO.Path]::GetFileNameWithoutExtension($env:MIMUS_IMAGEN) + '_parpadeo.png')
  if (-not $env:MIMUS_CAPTURA -and (Test-Path -LiteralPath $rutaParpadeo)) {
    $cerrado = [Windows.Media.Imaging.BitmapImage]::new()
    $cerrado.BeginInit(); $cerrado.CacheOption = 'OnLoad'; $cerrado.UriSource = [Uri]::new($rutaParpadeo); $cerrado.EndInit()
    $azar = [Random]::new()
    $ojos = [Windows.Threading.DispatcherTimer]::new()
    $ojos.Interval = [TimeSpan]::FromMilliseconds($azar.Next(3000, 6000))
    $ojos.Add_Tick({
      if ($sprite.Source -eq $bmp) {
        $sprite.Source = $cerrado; $ojos.Interval = [TimeSpan]::FromMilliseconds(140)
      } else {
        $sprite.Source = $bmp; $ojos.Interval = [TimeSpan]::FromMilliseconds($azar.Next(3000, 6000))
      }
    })
    $ojos.Start()
  }
  $sprite.Height = $spriteAlto
  $sprite.Width = [Math]::Min($spriteAlto * $bmp.PixelWidth / [Math]::Max(1, $bmp.PixelHeight), $ancho * 0.45)
  $sprite.HorizontalAlignment = if ($izq) { 'Left' } else { 'Right' }
  # El personaje queda detrás de la caja, que tapa la parte baja (como en una novela visual).
  $sprite.Margin = [Windows.Thickness]::new(14, 0, 14, ($cajaAlto * 0.45))
  $alto = $spriteAlto + $cajaAlto * 0.45 + 6
} else {
  $sprite.Visibility = 'Collapsed'
  $alto = $cajaAlto + 30
}
$win.Width = $ancho
$win.Height = [Math]::Max($alto, $cajaAlto + 30)

# Marca (vena, gota, líneas...) y onomatopeya, colocadas sobre la cabeza del sprite.
$marca = & $f 'Marca'; $onoma = & $f 'Onoma'
if ($hayImagen) {
  $asp = $bmp.PixelWidth / [Math]::Max(1, $bmp.PixelHeight)
  $rw = [Math]::Min($sprite.Width, $spriteAlto * $asp); $rh = $rw / $asp
  $sx = if ($izq) { 14 + ($sprite.Width - $rw) / 2 } else { $ancho - 14 - $sprite.Width + ($sprite.Width - $rw) / 2 }
  $sy = $win.Height - $cajaAlto * 0.45 - $spriteAlto + ($spriteAlto - $rh) / 2
  if ($env:MIMUS_MARCA) {
    $mb = [Windows.Media.Imaging.BitmapImage]::new()
    $mb.BeginInit(); $mb.CacheOption = 'OnLoad'; $mb.UriSource = [Uri]::new($env:MIMUS_MARCA); $mb.EndInit()
    $marca.Source = $mb
    $mw = $rw * (& $n $env:MIMUS_MARCA_TAM); $mh = $mw * $mb.PixelHeight / [Math]::Max(1, $mb.PixelWidth)
    $marca.Width = $mw; $marca.Height = $mh
    $mx = $sx + $rw * (& $n $env:MIMUS_MARCA_X) - $mw / 2
    $my = $sy + $rh * (& $n $env:MIMUS_MARCA_Y) - $mh / 2
    if ($izq) { $mx = $sx + $rw * (& $n $env:MIMUS_MARCA_X) - $mw / 2 }
    $marca.Margin = [Windows.Thickness]::new([Math]::Max(0, $mx), [Math]::Max(0, $my), 0, 0)
    $marca.Visibility = 'Visible'
  }
  if ($env:MIMUS_ONOMATOPEYA) {
    $onoma.Text = $env:MIMUS_ONOMATOPEYA
    $onoma.FontFamily = $fuente; $onoma.FontSize = [Math]::Max(15, $tamTexto * 1.7)
    $onoma.Foreground = $conv.ConvertFromString($env:MIMUS_ACENTO)
    # Contorno oscuro (color de la caja) para que se lea sobre cualquier escritorio.
    $borde = [Windows.Media.Effects.DropShadowEffect]::new()
    $cb = $colores::ConvertFromString($env:MIMUS_FONDO)
    $borde.Color = [Windows.Media.Color]::FromRgb($cb.R, $cb.G, $cb.B); $borde.ShadowDepth = 0; $borde.BlurRadius = 5; $borde.Opacity = 1
    $onoma.Effect = $borde
    # Al lado contrario de la marca, cerca de la cabeza; si no cabe, hacia el centro.
    $ox = if ($izq) { $sx + $rw * 0.92 } else { [Math]::Max(0, $sx - $onoma.FontSize * 3) }
    $onoma.Margin = [Windows.Thickness]::new($ox, [Math]::Max(0, $sy + $rh * 0.04), 0, 0)
    $onoma.Visibility = 'Visible'
  }
}

# El texto se divide en páginas con "||"; cada página se escribe letra a letra.
$paginas = @($env:MIMUS_TEXTO -split '\s*\|\|\s*' | Where-Object { $_ -ne '' })
if ($paginas.Count -eq 0) { $paginas = @('') }
$script:pagina = 0
$letras = [Collections.Generic.List[string]]::new()
function CargarPagina($t) {
  $letras.Clear()
  $e = [Globalization.StringInfo]::GetTextElementEnumerator($t)
  while ($e.MoveNext()) { $letras.Add($e.GetTextElement()) }
}
CargarPagina $paginas[0]
$opciones = @(if ($env:MIMUS_OPCIONES) { $env:MIMUS_OPCIONES -split '\|' | Where-Object { $_ -ne '' } })

if ($env:MIMUS_CAPTURA) {
  $texto.Text = $paginas[-1]
  (& $f 'SpriteY').Y = 0; $ind.Opacity = 1; $marca.Opacity = 1; $onoma.Opacity = 1
  $raiz = & $f 'Raiz'
  $tam = [Windows.Size]::new($win.Width, $win.Height)
  $raiz.Measure($tam); $raiz.Arrange([Windows.Rect]::new($tam)); $raiz.UpdateLayout()
  $rtb = [Windows.Media.Imaging.RenderTargetBitmap]::new([int]$win.Width, [int]$win.Height, 96, 96, [Windows.Media.PixelFormats]::Pbgra32)
  $rtb.Render($raiz)
  $enc = [Windows.Media.Imaging.PngBitmapEncoder]::new()
  $enc.Frames.Add([Windows.Media.Imaging.BitmapFrame]::Create($rtb))
  $fs = [IO.File]::Create($env:MIMUS_CAPTURA); $enc.Save($fs); $fs.Close()
  exit 0
}

$wa = [Windows.SystemParameters]::WorkArea
switch ($env:MIMUS_POSICION) {
  'abajo-izquierda'  { $win.Left = $wa.Left + 12; $win.Top = $wa.Bottom - $win.Height - 8 }
  'abajo-centro'     { $win.Left = $wa.Left + ($wa.Width - $win.Width) / 2; $win.Top = $wa.Bottom - $win.Height - 8 }
  'arriba-derecha'   { $win.Left = $wa.Right - $win.Width - 12; $win.Top = $wa.Top + 8 }
  'arriba-izquierda' { $win.Left = $wa.Left + 12; $win.Top = $wa.Top + 8 }
  default            { $win.Left = $wa.Right - $win.Width - 12; $win.Top = $wa.Bottom - $win.Height - 8 }
}

$script:i = 0
$script:saltar = 0
$script:escribiendo = $true
$pausa = & $n $env:MIMUS_PAUSA
$intervalo = [double]$env:MIMUS_VELOCIDAD

# Cada letra entra con un pequeño fundido.
function Letra($t, $fundido) {
  $run = [Windows.Documents.Run]::new($t)
  $b = $tinta.Clone()
  $run.Foreground = $b
  $texto.Inlines.Add($run)
  if ($fundido) {
    $b.Opacity = 0
    $b.BeginAnimation([Windows.Media.Brush]::OpacityProperty,
      [Windows.Media.Animation.DoubleAnimation]::new(0, 1, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(160))))
  }
}

function Animar($obj, $prop, $desde, $hasta, $ms) {
  $a = [Windows.Media.Animation.DoubleAnimation]::new($desde, $hasta, [Windows.Duration]::new([TimeSpan]::FromMilliseconds($ms)))
  $a.EasingFunction = [Windows.Media.Animation.CubicEase]::new()
  $obj.BeginAnimation($prop, $a)
}

$cerrar = {
  $a = [Windows.Media.Animation.DoubleAnimation]::new(0, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(280)))
  $a.Add_Completed({ $win.Close() })
  $win.BeginAnimation([Windows.Window]::OpacityProperty, $a)
}

$espera = [Windows.Threading.DispatcherTimer]::new()
$espera.Interval = [TimeSpan]::FromMilliseconds([double]$env:MIMUS_PERMANENCIA)
$espera.Add_Tick({ $espera.Stop(); & $avanzar })

$panel = & $f 'Opciones'
$panel.Margin = [Windows.Thickness]::new(0, 0, 0, ($cajaAlto + 22))
$acento = $conv.ConvertFromString($env:MIMUS_ACENTO)
function Elegir($i) { [Console]::Out.WriteLine("opcion:" + $i); [Console]::Out.Flush(); $espera.Stop(); & $cerrar }
for ($k = 0; $k -lt $opciones.Count; $k++) {
  $b = [Windows.Controls.Border]::new()
  $b.Background = $caja.Background; $b.BorderBrush = $acento
  $b.BorderThickness = [Windows.Thickness]::new(1.5)
  $b.CornerRadius = [Windows.CornerRadius]::new([Math]::Min($redondeo, 14))
  $b.Padding = [Windows.Thickness]::new(22, 8, 22, 9)
  $b.Margin = [Windows.Thickness]::new(8, 0, 8, 0)
  $b.Effect = Resplandor $env:MIMUS_ACENTO 10
  $b.Tag = $k
  $t = [Windows.Controls.TextBlock]::new()
  $t.Text = $opciones[$k]; $t.FontFamily = $fuente; $t.FontSize = $tamTexto; $t.Foreground = $tinta
  $b.Child = $t
  $b.Add_MouseEnter({ param($o) $o.Background = $acento })
  $b.Add_MouseLeave({ param($o) $o.Background = $caja.Background })
  $b.Add_MouseLeftButtonDown({ param($o, $ev) $ev.Handled = $true; Elegir $o.Tag })
  [void]$panel.Children.Add($b)
}

# Tras una página: si quedan, pasa a la siguiente; si no, muestra opciones o cierra.
$avanzar = {
  if ($script:pagina -lt $paginas.Count - 1) {
    $script:pagina++
    $ind.BeginAnimation([Windows.UIElement]::OpacityProperty, $null); $ind.Opacity = 0
    $texto.Inlines.Clear()
    CargarPagina $paginas[$script:pagina]
    $script:i = 0; $script:escribiendo = $true
    $maquina.Start()
  } elseif ($opciones.Count -gt 0 -and $panel.Visibility -ne 'Visible') {
    $panel.Visibility = 'Visible'
    Animar $panel ([Windows.UIElement]::OpacityProperty) 0 1 220
    $espera.Interval = [TimeSpan]::FromSeconds([double]$env:MIMUS_DURACION_MAX + 20)
    $espera.Start()
  } else {
    & $cerrar
  }
}

$terminar = {
  $script:escribiendo = $false
  $maquina.Stop()
  if ($script:i -lt $letras.Count) {
    Letra ([string]::Concat($letras.GetRange($script:i, $letras.Count - $script:i))) $false
    $script:i = $letras.Count
  }
  $parpadeo = [Windows.Media.Animation.DoubleAnimation]::new(0.2, 1, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(600)))
  $parpadeo.AutoReverse = $true
  $parpadeo.RepeatBehavior = [Windows.Media.Animation.RepeatBehavior]::Forever
  $ind.BeginAnimation([Windows.UIElement]::OpacityProperty, $parpadeo)
  # Con opciones y en la última página, aparecen enseguida.
  if ($opciones.Count -gt 0 -and $script:pagina -ge $paginas.Count - 1) { & $avanzar } else { $espera.Start() }
}

$maquina = [Windows.Threading.DispatcherTimer]::new()
$maquina.Interval = [TimeSpan]::FromMilliseconds([double]$env:MIMUS_VELOCIDAD)
$maquina.Add_Tick({
  if ($script:saltar -gt 0) { $script:saltar--; return }
  if ($script:i -ge $letras.Count) { & $terminar; return }
  $l = $letras[$script:i]
  Letra $l $true
  $script:i++
  # Pausas dramáticas: larga en . ! ? …, corta en , ; :
  if ($l -match '^[\.!\?…]$') { $script:saltar = [int]($pausa / $intervalo) }
  elseif ($l -match '^[,;:]$') { $script:saltar = [int]($pausa / 2 / $intervalo) }
})

$temblor = & $n $env:MIMUS_FX_TEMBLOR
if ($temblor -gt 0) {
  $azar = [Random]::new()
  $tt = & $f 'TextoT'
  $vibra = [Windows.Threading.DispatcherTimer]::new()
  $vibra.Interval = [TimeSpan]::FromMilliseconds(45)
  $vibra.Add_Tick({ $tt.X = ($azar.NextDouble() * 2 - 1) * $temblor; $tt.Y = ($azar.NextDouble() * 2 - 1) * $temblor })
}

$win.Add_MouseLeftButtonDown({
  if ($script:escribiendo) { & $terminar }
  elseif ($panel.Visibility -ne 'Visible') { $espera.Stop(); & $avanzar }
})
$win.Add_PreviewKeyDown({
  param($s, $e)
  if ($panel.Visibility -eq 'Visible') { return }
  if (@('Return', 'Space', 'Right') -contains [string]$e.Key) {
    $e.Handled = $true
    if ($script:escribiendo) { & $terminar } else { $espera.Stop(); & $avanzar }
  }
})

$win.Add_ContentRendered({
  Anotar ("visible=" + $win.IsVisible + " en " + [int]$win.Left + "," + [int]$win.Top)
  Animar $win ([Windows.Window]::OpacityProperty) 0 1 260
  $salto = & $n $env:MIMUS_FX_SALTO
  if ($salto -gt 0) {
    $a = [Windows.Media.Animation.DoubleAnimation]::new(-$salto, 0, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(750)))
    $ease = [Windows.Media.Animation.BounceEase]::new(); $ease.Bounces = 2; $ease.Bounciness = 2.5
    $a.EasingFunction = $ease
    (& $f 'SpriteY').BeginAnimation([Windows.Media.TranslateTransform]::YProperty, $a)
  } else {
    Animar (& $f 'SpriteY') ([Windows.Media.TranslateTransform]::YProperty) 18 0 420
  }
  $sacudida = & $n $env:MIMUS_FX_SACUDIDA
  if ($sacudida -gt 0) {
    $a = [Windows.Media.Animation.DoubleAnimation]::new($sacudida, 0, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(650)))
    $ease = [Windows.Media.Animation.ElasticEase]::new(); $ease.Oscillations = 5; $ease.Springiness = 3
    $a.EasingFunction = $ease
    (& $f 'CajaX').BeginAnimation([Windows.Media.TranslateTransform]::XProperty, $a)
  }
  $latido = & $n $env:MIMUS_FX_LATIDO
  if ($latido -gt 0) {
    foreach ($p in @([Windows.Media.ScaleTransform]::ScaleXProperty, [Windows.Media.ScaleTransform]::ScaleYProperty)) {
      $a = [Windows.Media.Animation.DoubleAnimation]::new(1, 1 + $latido / 100, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(520)))
      $a.AutoReverse = $true; $a.RepeatBehavior = [Windows.Media.Animation.RepeatBehavior]::Forever
      $a.EasingFunction = [Windows.Media.Animation.SineEase]::new()
      (& $f 'SpriteEscala').BeginAnimation($p, $a)
    }
  } elseif ($hayImagen -and -not $env:MIMUS_CAPTURA) {
    # Respiración: un vaivén vertical apenas perceptible mientras habla.
    $a = [Windows.Media.Animation.DoubleAnimation]::new(1, 1.012, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(1700)))
    $a.AutoReverse = $true; $a.RepeatBehavior = [Windows.Media.Animation.RepeatBehavior]::Forever
    $a.EasingFunction = [Windows.Media.Animation.SineEase]::new()
    (& $f 'SpriteEscala').BeginAnimation([Windows.Media.ScaleTransform]::ScaleYProperty, $a)
  }
  if ($temblor -gt 0) { $vibra.Start() }
  # La marca y la onomatopeya entran de golpe, con un pequeño rebote.
  $pop = {
    param($el, $esc)
    $el.BeginAnimation([Windows.UIElement]::OpacityProperty, [Windows.Media.Animation.DoubleAnimation]::new(0, 1, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(160))))
    foreach ($p in @([Windows.Media.ScaleTransform]::ScaleXProperty, [Windows.Media.ScaleTransform]::ScaleYProperty)) {
      $a = [Windows.Media.Animation.DoubleAnimation]::new(0.3, 1, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(420)))
      $e = [Windows.Media.Animation.BackEase]::new(); $e.Amplitude = 0.6; $a.EasingFunction = $e
      $esc.BeginAnimation($p, $a)
    }
  }
  if ($marca.Visibility -eq 'Visible') {
    if ($env:MIMUS_MARCA -like '*lineas.png') {
      # Las líneas de bajón bajan despacio en vez de rebotar.
      $marca.BeginAnimation([Windows.UIElement]::OpacityProperty, [Windows.Media.Animation.DoubleAnimation]::new(0, 1, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(900))))
      (& $f 'MarcaY').BeginAnimation([Windows.Media.TranslateTransform]::YProperty, [Windows.Media.Animation.DoubleAnimation]::new(-14, 0, [Windows.Duration]::new([TimeSpan]::FromMilliseconds(900))))
    } else { & $pop $marca (& $f 'MarcaEscala') }
  }
  if ($onoma.Visibility -eq 'Visible') { & $pop $onoma (& $f 'OnomaEscala') }
  $maquina.Start()
})

[void]$win.ShowDialog()
`

// El script es demasiado largo para -EncodedCommand (límite de la línea de
// comandos de Windows), así que se escribe una vez a un .ps1 en la carpeta
// temporal, con el hash en el nombre para que cada versión tenga el suyo.
var (
	scriptsMu sync.Mutex
	scripts   = map[string]string{}
)

// archivoScript escribe contenido en %TEMP%\mimus-<nombre>-<hash>.ps1 (una vez
// por versión) y devuelve la ruta.
func archivoScript(nombre, contenido string) (string, error) {
	scriptsMu.Lock()
	defer scriptsMu.Unlock()
	if r, ok := scripts[nombre]; ok {
		return r, nil
	}
	// PowerShell 5.1 lee los .ps1 sin BOM como ANSI y rompería los acentos.
	datos := append([]byte{0xEF, 0xBB, 0xBF}, contenido...)
	suma := sha256.Sum256(datos)
	ruta := filepath.Join(os.TempDir(), "mimus-"+nombre+"-"+hex.EncodeToString(suma[:6])+".ps1")
	igual := func() bool { b, err := os.ReadFile(ruta); return err == nil && bytes.Equal(b, datos) }
	if !igual() {
		tmp, err := os.CreateTemp(os.TempDir(), "mimus-"+nombre+"-*.tmp")
		if err != nil {
			return "", err
		}
		_, err = tmp.Write(datos)
		if cerr := tmp.Close(); err == nil {
			err = cerr
		}
		if err == nil {
			err = os.Rename(tmp.Name(), ruta)
		}
		if err != nil {
			os.Remove(tmp.Name())
			if !igual() { // otro proceso pudo haberlo escrito ya
				return "", err
			}
		}
	}
	scripts[nombre] = ruta
	return ruta, nil
}

func comandoDialogo(d Dialogo) (*exec.Cmd, error) {
	d.completar()
	script, err := archivoScript("dialogo", scriptDialogo)
	if err != nil {
		return nil, fmt.Errorf("script del diálogo: %w", err)
	}
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Sta",
		"-ExecutionPolicy", "Bypass", "-File", script)
	cmd.Env = append(os.Environ(),
		"MIMUS_NOMBRE="+d.Nombre,
		"MIMUS_TEXTO="+d.Texto,
		"MIMUS_IMAGEN="+d.Imagen,
		"MIMUS_ACENTO="+d.Acento,
		"MIMUS_FONDO="+d.Fondo,
		"MIMUS_TINTA="+d.Tinta,
		"MIMUS_PLACA_TINTA="+d.PlacaTinta,
		"MIMUS_FUENTE="+d.Fuente,
		"MIMUS_VELOCIDAD="+strconv.Itoa(d.VelocidadMs),
		"MIMUS_PERMANENCIA="+strconv.Itoa(d.permanencia()),
		"MIMUS_ANCHO="+f(d.Ancho),
		"MIMUS_CAJA_ALTO="+f(d.CajaAlto),
		"MIMUS_SPRITE_ALTO="+f(d.SpriteAlto),
		"MIMUS_SPRITE_LADO="+d.SpriteLado,
		"MIMUS_POSICION="+d.Posicion,
		"MIMUS_REDONDEO="+f(d.Redondeo),
		"MIMUS_BORDE="+f(d.Borde),
		"MIMUS_TAM_TEXTO="+f(d.TamTexto),
		"MIMUS_PAUSA="+f(d.PausaMs),
		"MIMUS_FX_BRILLO="+d.Efecto.Brillo,
		"MIMUS_FX_COLOR="+d.Efecto.Color,
		"MIMUS_FX_AURA="+d.Efecto.Aura,
		"MIMUS_FX_TEMBLOR="+f(d.Efecto.Temblor),
		"MIMUS_FX_SACUDIDA="+f(d.Efecto.Sacudida),
		"MIMUS_FX_SALTO="+f(d.Efecto.Salto),
		"MIMUS_FX_LATIDO="+f(d.Efecto.Latido),
		"MIMUS_OPCIONES="+strings.Join(d.Opciones, "|"),
		"MIMUS_MARCA="+d.Marca,
		"MIMUS_MARCA_X="+f(d.Efecto.MarcaX),
		"MIMUS_MARCA_Y="+f(d.Efecto.MarcaY),
		"MIMUS_MARCA_TAM="+f(d.Efecto.MarcaTam),
		"MIMUS_ONOMATOPEYA="+d.Efecto.Onomatopeya,
		"MIMUS_DURACION_MAX="+f(d.DuracionMax),
		"MIMUS_CAPTURA=",
	)
	// Solo CREATE_NO_WINDOW: con HideWindow, Windows ocultaría también la
	// primera ventana del proceso, que es justo el diálogo.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	return cmd, nil
}

// MostrarDialogo abre el cuadro de diálogo. Con esperar=false vuelve en cuanto
// la ventana arranca, para no bloquear a quien llama (MCP, hooks).
func MostrarDialogo(d Dialogo, esperar bool) error {
	cmd, err := comandoDialogo(d)
	if err != nil {
		return err
	}
	if esperar {
		if out, err := cmd.CombinedOutput(); err != nil {
			respaldo(d)
			return fmt.Errorf("%w: %s", err, out)
		}
		return nil
	}
	if err := cmd.Start(); err != nil {
		respaldo(d)
		return err
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			respaldo(d)
		}
	}()
	return nil
}

// respaldo muestra el mensaje como notificación de Windows cuando el diálogo
// falla, para que el aviso no se pierda. El detalle queda en el registro.
func respaldo(d Dialogo) {
	texto := strings.ReplaceAll(d.Texto, "||", " ")
	Mostrar(d.Nombre, texto, d.Imagen)
}

// Preguntar muestra el diálogo con opciones y devuelve la elegida
// (-1 si se cerró sin elegir).
func Preguntar(d Dialogo) (int, error) {
	cmd, err := comandoDialogo(d)
	if err != nil {
		return -1, err
	}
	out, err := cmd.Output()
	if err != nil {
		respaldo(d)
		return -1, err
	}
	for _, l := range strings.Split(string(out), "\n") {
		if n, ok := strings.CutPrefix(strings.TrimSpace(l), "opcion:"); ok {
			if i, err := strconv.Atoi(n); err == nil && i >= 0 && i < len(d.Opciones) {
				return i, nil
			}
		}
	}
	return -1, nil
}

// Capturar dibuja el diálogo completo en un PNG sin abrir ventana (vista previa).
func Capturar(d Dialogo, salida string) error {
	cmd, err := comandoDialogo(d)
	if err != nil {
		return err
	}
	cmd.Env = append(cmd.Env, "MIMUS_CAPTURA="+salida)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, out)
	}
	return nil
}
