package aviso

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// Icono en el área de notificación (junto al reloj) con un menú. Cada clic se
// escribe en stdout ("clic" o "menu:<opción>") y lo lee el agente. El proceso
// se cierra solo si el agente muere.
const scriptBandeja = `
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
[Windows.Forms.Application]::EnableVisualStyles()

# UTF-8 explícito: si no, "mañana" o "♡" llegan rotos y el clic no coincide.
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
function Enviar($t) { [Console]::Out.WriteLine($t); [Console]::Out.Flush() }

# Icono: la parte de arriba de la imagen (la cara) en 32x32; si no hay, uno genérico.
$icono = [Drawing.SystemIcons]::Information
if ($env:MIMUS_ICONO -and (Test-Path -LiteralPath $env:MIMUS_ICONO)) {
  $src = [Drawing.Bitmap]::FromFile($env:MIMUS_ICONO)
  $lado = [Math]::Min($src.Width, $src.Height)
  $bmp = [Drawing.Bitmap]::new(32, 32)
  $g = [Drawing.Graphics]::FromImage($bmp)
  $g.InterpolationMode = 'HighQualityBicubic'; $g.SmoothingMode = 'HighQuality'; $g.PixelOffsetMode = 'HighQuality'
  $g.DrawImage($src, [Drawing.Rectangle]::new(0, 0, 32, 32), [Drawing.Rectangle]::new([int](($src.Width - $lado) / 2), 0, $lado, $lado), 'Pixel')
  $g.Dispose(); $src.Dispose()
  $icono = [Drawing.Icon]::FromHandle($bmp.GetHicon())
}

$ni = [Windows.Forms.NotifyIcon]::new()
$ni.Icon = $icono
$t = $env:MIMUS_NOMBRE; if ($t.Length -gt 60) { $t = $t.Substring(0, 60) }
$ni.Text = $t

$menu = [Windows.Forms.ContextMenuStrip]::new()
$menu.ShowImageMargin = $false; $menu.ShowCheckMargin = $true
$menu.Font = [Drawing.Font]::new('Segoe UI', 10)
# Colores del mod: fondo oscuro, texto claro, resaltado con el acento.
function Col($h, $def) { try { [Drawing.ColorTranslator]::FromHtml($h) } catch { $def } }
$cFondo = Col $env:MIMUS_MENU_FONDO ([Drawing.Color]::FromArgb(36, 26, 40))
$cTexto = Col $env:MIMUS_MENU_TEXTO ([Drawing.Color]::WhiteSmoke)
$cAcento = Col $env:MIMUS_MENU_ACENTO ([Drawing.Color]::HotPink)
Add-Type -ReferencedAssemblies System.Windows.Forms, System.Drawing -TypeDefinition @"
using System.Drawing; using System.Drawing.Drawing2D; using System.Windows.Forms;
public class MimusRender : ToolStripProfessionalRenderer {
  Color fondo, acento, texto;
  public MimusRender(Color f, Color a, Color t) : base(new ProfessionalColorTable()) { fondo = f; acento = a; texto = t; RoundedEdges = true; }
  static GraphicsPath Redondo(Rectangle r, int rad) {
    var p = new GraphicsPath(); int d = rad * 2;
    p.AddArc(r.X, r.Y, d, d, 180, 90); p.AddArc(r.Right - d, r.Y, d, d, 270, 90);
    p.AddArc(r.Right - d, r.Bottom - d, d, d, 0, 90); p.AddArc(r.X, r.Bottom - d, d, d, 90, 90);
    p.CloseFigure(); return p;
  }
  protected override void OnRenderToolStripBackground(ToolStripRenderEventArgs e) {
    using (var b = new SolidBrush(fondo)) e.Graphics.FillRectangle(b, e.AffectedBounds);
  }
  protected override void OnRenderToolStripBorder(ToolStripRenderEventArgs e) {
    var r = new Rectangle(0, 0, e.ToolStrip.Width - 1, e.ToolStrip.Height - 1);
    using (var p = new Pen(Color.FromArgb(170, acento))) e.Graphics.DrawRectangle(p, r);
  }
  protected override void OnRenderImageMargin(ToolStripRenderEventArgs e) { }
  protected override void OnRenderMenuItemBackground(ToolStripItemRenderEventArgs e) {
    if (!e.Item.Selected || !e.Item.Enabled) return;
    e.Graphics.SmoothingMode = SmoothingMode.AntiAlias;
    var r = new Rectangle(4, 1, e.Item.Width - 8, e.Item.Height - 2);
    using (var p = Redondo(r, 6)) using (var b = new SolidBrush(Color.FromArgb(70, acento))) e.Graphics.FillPath(b, p);
  }
  protected override void OnRenderSeparator(ToolStripSeparatorRenderEventArgs e) {
    int y = e.Item.Height / 2;
    using (var p = new Pen(Color.FromArgb(80, acento))) e.Graphics.DrawLine(p, 12, y, e.Item.Width - 12, y);
  }
  protected override void OnRenderArrow(ToolStripArrowRenderEventArgs e) { e.ArrowColor = acento; base.OnRenderArrow(e); }
  protected override void OnRenderItemCheck(ToolStripItemImageRenderEventArgs e) {
    e.Graphics.SmoothingMode = SmoothingMode.AntiAlias;
    var r = e.ImageRectangle; int d = 8;
    using (var b = new SolidBrush(acento)) e.Graphics.FillEllipse(b, r.X + (r.Width - d) / 2, r.Y + (r.Height - d) / 2, d, d);
  }
  protected override void OnRenderItemText(ToolStripItemTextRenderEventArgs e) { e.TextColor = texto; base.OnRenderItemText(e); }
}
"@
$render = [MimusRender]::new($cFondo, $cAcento, $cTexto)
$menu.Renderer = $render
$menu.Padding = [Windows.Forms.Padding]::new(2, 6, 2, 6)
$menu.BackColor = $cFondo; $menu.ForeColor = $cTexto

# Opciones: "texto", "-" (separador), "grupo>texto" (submenú), "*" al inicio = marcada.
$grupos = @{}
foreach ($op in @($env:MIMUS_MENU -split '\|' | Where-Object { $_ -ne '' })) {
  $marcada = $op.StartsWith('*'); $limpia = $op.TrimStart('*')
  $destino = $menu.Items
  $texto = $limpia
  $k = $limpia.IndexOf('>')
  if ($k -gt 0) {
    $g = $limpia.Substring(0, $k); $texto = $limpia.Substring($k + 1)
    if (-not $grupos.ContainsKey($g)) {
      $padre = [Windows.Forms.ToolStripMenuItem]::new($g)
      $padre.ForeColor = $cTexto
      $padre.Padding = [Windows.Forms.Padding]::new(4, 5, 12, 5)
      $padre.DropDown.Padding = [Windows.Forms.Padding]::new(2, 6, 2, 6)
      $padre.DropDown.BackColor = $cFondo
      $padre.DropDown.Renderer = $render
      [void]$menu.Items.Add($padre); $grupos[$g] = $padre
    }
    $destino = $grupos[$g].DropDownItems
  }
  if ($texto -eq '-') { [void]$destino.Add([Windows.Forms.ToolStripSeparator]::new()); continue }
  $item = [Windows.Forms.ToolStripMenuItem]::new($texto)
  $item.ForeColor = $cTexto; $item.Checked = $marcada; $item.Tag = $limpia
  $item.Padding = [Windows.Forms.Padding]::new(4, 5, 12, 5)
  if ($k -lt 0 -and $menu.Items.Count -eq 0) { $item.Font = [Drawing.Font]::new($menu.Font, [Drawing.FontStyle]::Bold) }
  $item.Add_Click({ param($s, $e) Enviar ('menu:' + $s.Tag) })
  [void]$destino.Add($item)
}
$ni.ContextMenuStrip = $menu
$ni.Add_MouseClick({ param($s, $e) if ($e.Button -eq 'Left') { Enviar 'clic' } })
$ni.Visible = $true
# Depuración: MIMUS_MENU_ABRIR="x,y" abre el menú ahí al arrancar (para capturas).
if ($env:MIMUS_MENU_ABRIR) {
  $xy = $env:MIMUS_MENU_ABRIR -split ','
  $menu.Show([int]$xy[0], [int]$xy[1])
}

# Atajo global Ctrl+Alt+M: abre el chat desde cualquier ventana.
Add-Type -ReferencedAssemblies System.Windows.Forms -TypeDefinition @"
using System;
using System.Runtime.InteropServices;
using System.Windows.Forms;
public class MimusAtajo : NativeWindow {
  [DllImport("user32.dll")] static extern bool RegisterHotKey(IntPtr h, int id, uint mods, uint vk);
  [DllImport("user32.dll")] static extern bool UnregisterHotKey(IntPtr h, int id);
  public event Action Pulsado;
  public bool Activo;
  public MimusAtajo(uint mods, uint vk) {
    CreateHandle(new CreateParams());
    Activo = RegisterHotKey(Handle, 1, mods | 0x4000, vk);
  }
  protected override void WndProc(ref Message m) {
    if (m.Msg == 0x0312 && Pulsado != null) Pulsado();
    base.WndProc(ref m);
  }
  public void Soltar() { UnregisterHotKey(Handle, 1); DestroyHandle(); }
}
"@
$atajo = $null
if ($env:MIMUS_ATAJO -ne 'no') {
  $atajo = [MimusAtajo]::new(3, 0x4D)  # MOD_ALT | MOD_CONTROL, tecla M
  if ($atajo.Activo) { $atajo.add_Pulsado({ Enviar 'atajo' }) }
}

$padre = [int]$env:MIMUS_PADRE
$reloj = [Windows.Forms.Timer]::new(); $reloj.Interval = 2000
$reloj.Add_Tick({
  if (-not (Get-Process -Id $padre -ErrorAction SilentlyContinue)) {
    $ni.Visible = $false; [Windows.Forms.Application]::Exit()
  }
})
$reloj.Start()
[Windows.Forms.Application]::Run()
if ($atajo) { $atajo.Soltar() }
$ni.Visible = $false
$ni.Dispose()
`

// Bandeja es el icono del área de notificación.
type Bandeja struct {
	cmd *exec.Cmd
	// Eventos recibe "clic" o el texto de la opción del menú elegida.
	Eventos <-chan string
}

// Colores del menú (#RRGGBB); vacíos = tonos por defecto.
type ColoresMenu struct{ Fondo, Texto, Acento string }

// NuevaBandeja muestra el icono con un menú. En opciones: "-" separador,
// "grupo>texto" submenú y "*" al inicio para marcarla. Eventos devuelve
// el texto sin "*" (con "grupo>" si lo tiene).
func NuevaBandeja(nombre, icono string, opciones []string, colores ColoresMenu) (*Bandeja, error) {
	script, err := archivoScript("bandeja", scriptBandeja)
	if err != nil {
		return nil, err
	}
	limpias := make([]string, 0, len(opciones))
	for _, o := range opciones {
		limpias = append(limpias, strings.ReplaceAll(o, "|", "/"))
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Sta",
		"-ExecutionPolicy", "Bypass", "-File", script)
	cmd.Env = append(os.Environ(),
		"MIMUS_NOMBRE="+nombre,
		"MIMUS_ICONO="+icono,
		"MIMUS_MENU="+strings.Join(limpias, "|"),
		"MIMUS_PADRE="+strconv.Itoa(os.Getpid()),
		"MIMUS_MENU_FONDO="+hex6(colores.Fondo),
		"MIMUS_MENU_TEXTO="+hex6(colores.Texto),
		"MIMUS_MENU_ACENTO="+hex6(colores.Acento),
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	ev := make(chan string, 8)
	go func() {
		defer close(ev)
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			l := strings.TrimSpace(sc.Text())
			if l == "clic" || l == "atajo" {
				ev <- l
			} else if o, ok := strings.CutPrefix(l, "menu:"); ok {
				ev <- o
			}
		}
		cmd.Wait()
	}()
	return &Bandeja{cmd: cmd, Eventos: ev}, nil
}

// Cerrar quita el icono.
func (b *Bandeja) Cerrar() {
	if b != nil && b.cmd.Process != nil {
		b.cmd.Process.Kill()
	}
}

// hex6 deja "#RRGGBB" (quita el alfa de "#AARRGGBB"); otra cosa se descarta.
func hex6(c string) string {
	if !colorHex.MatchString(c) {
		return ""
	}
	if len(c) == 9 {
		return "#" + c[3:]
	}
	return c
}
