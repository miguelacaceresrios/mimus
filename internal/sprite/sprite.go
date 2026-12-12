// Paquete sprite: prepara imágenes para el diálogo (quitar fondo liso y recortar).
package sprite

import (
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"slices"
	"strconv"
)

// Abrir decodifica PNG, JPG o GIF.
func Abrir(ruta string) (image.Image, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

// Guardar escribe un PNG.
func Guardar(ruta string, img image.Image) error {
	f, err := os.Create(ruta)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func rgb(c color.Color) (int, int, int) {
	r, g, b, _ := c.RGBA()
	return int(r >> 8), int(g >> 8), int(b >> 8)
}

func dist(r, g, b int, f [3]int) int {
	return max(abs(r-f[0]), abs(g-f[1]), abs(b-f[2]))
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// QuitarFondo vuelve transparente el fondo liso conectado a los bordes
// (el interior del personaje no se toca aunque sea del mismo color),
// suaviza el contorno y recorta al contenido.
func QuitarFondo(src image.Image, tol int, extra ...Zona) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()

	fondo := colorFondo(src)

	d := make([]int, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bb := rgb(src.At(b.Min.X+x, b.Min.Y+y))
			d[y*w+x] = dist(r, g, bb, fondo)
		}
	}

	// Relleno desde los bordes por píxeles parecidos al fondo.
	esFondo := make([]bool, w*h)
	cola := make([]int, 0, w*4)
	sembrar := func(i int) {
		if !esFondo[i] && d[i] <= tol {
			esFondo[i] = true
			cola = append(cola, i)
		}
	}
	for x := 0; x < w; x++ {
		sembrar(x)
		sembrar((h-1)*w + x)
	}
	for y := 0; y < h; y++ {
		sembrar(y * w)
		sembrar(y*w + w - 1)
	}
	// Zonas encerradas elegidas a mano: se tratan como fondo.
	for _, z := range extra {
		for _, p := range z.pixeles {
			esFondo[p] = true
		}
	}
	for len(cola) > 0 {
		i := cola[len(cola)-1]
		cola = cola[:len(cola)-1]
		x, y := i%w, i/w
		if x > 0 {
			sembrar(i - 1)
		}
		if x < w-1 {
			sembrar(i + 1)
		}
		if y > 0 {
			sembrar(i - w)
		}
		if y < h-1 {
			sembrar(i + w)
		}
	}

	const banda = 90 // distancia al fondo a partir de la cual un píxel de borde es opaco
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if esFondo[i] {
				continue
			}
			r, g, bb := rgb(src.At(b.Min.X+x, b.Min.Y+y))
			a := 255
			if tocaFondo(esFondo, w, h, x, y) && d[i] < banda {
				// Píxel de antialias mezclado con el fondo: se estima su opacidad
				// y se le quita el tinte del fondo para que no quede halo.
				a = max(d[i]*255/banda, 40)
				r = desmezclar(r, fondo[0], a)
				g = desmezclar(g, fondo[1], a)
				bb = desmezclar(bb, fondo[2], a)
			}
			out.SetNRGBA(x, y, color.NRGBA{uint8(r), uint8(g), uint8(bb), uint8(a)})
			minX, minY = min(minX, x), min(minY, y)
			maxX, maxY = max(maxX, x), max(maxY, y)
		}
	}
	if maxX < 0 {
		return out
	}
	const margen = 4
	rect := image.Rect(max(minX-margen, 0), max(minY-margen, 0), min(maxX+margen+1, w), min(maxY+margen+1, h))
	return out.SubImage(rect).(*image.NRGBA)
}

func tocaFondo(m []bool, w, h, x, y int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			nx, ny := x+dx, y+dy
			if nx >= 0 && ny >= 0 && nx < w && ny < h && m[ny*w+nx] {
				return true
			}
		}
	}
	return false
}

func desmezclar(c, f, a int) int {
	v := (c*255 - f*(255-a)) / a
	return min(max(v, 0), 255)
}

// Desvanecer difumina hacia transparente las últimas n filas, para que un
// personaje cortado abajo no termine en una línea recta.
func Desvanecer(img *image.NRGBA, n int) {
	b := img.Bounds()
	n = min(n, b.Dy())
	for i := 0; i < n; i++ {
		y := b.Max.Y - 1 - i
		f := float64(i) / float64(n) // 0 en el borde, 1 al final de la franja
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			c.A = uint8(float64(c.A) * f)
			img.SetNRGBA(x, y, c)
		}
	}
}

// Zona es una región encerrada del color del fondo (hueco entre pelo y cuello,
// o una parte blanca del personaje, como un cuello de uniforme).
type Zona struct {
	N              int
	Area           int
	X0, Y0, X1, Y1 int
	pixeles        []int
}

// Zonas encuentra regiones del color del fondo que NO tocan el borde,
// ordenadas de mayor a menor. Ignora las de menos de minArea píxeles.
func Zonas(src image.Image, tol, minArea int) []Zona {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	fondo := colorFondo(src)
	cerca := func(i int) bool {
		r, g, bb := rgb(src.At(b.Min.X+i%w, b.Min.Y+i/w))
		return dist(r, g, bb, fondo) <= tol
	}
	visto := make([]bool, w*h)
	var zonas []Zona
	for i := range visto {
		if visto[i] || !cerca(i) {
			continue
		}
		z := Zona{X0: w, Y0: h, X1: -1, Y1: -1}
		borde := false
		pila := []int{i}
		visto[i] = true
		for len(pila) > 0 {
			p := pila[len(pila)-1]
			pila = pila[:len(pila)-1]
			x, y := p%w, p/w
			z.pixeles = append(z.pixeles, p)
			z.X0, z.Y0, z.X1, z.Y1 = min(z.X0, x), min(z.Y0, y), max(z.X1, x), max(z.Y1, y)
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				borde = true
			}
			for _, v := range [4]int{p - 1, p + 1, p - w, p + w} {
				if v < 0 || v >= w*h || (v == p-1 && x == 0) || (v == p+1 && x == w-1) {
					continue
				}
				if !visto[v] && cerca(v) {
					visto[v] = true
					pila = append(pila, v)
				}
			}
		}
		z.Area = len(z.pixeles)
		if !borde && z.Area >= minArea {
			zonas = append(zonas, z)
		}
	}
	slices.SortFunc(zonas, func(a, b Zona) int { return b.Area - a.Area })
	for i := range zonas {
		zonas[i].N = i + 1
	}
	return zonas
}

// Diagnostico pinta cada zona de un color con su número, para elegir cuáles borrar.
func Diagnostico(src image.Image, zonas []Zona) *image.NRGBA {
	b := src.Bounds()
	w := b.Dx()
	out := image.NewNRGBA(image.Rect(0, 0, w, b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < w; x++ {
			r, g, bb := rgb(src.At(b.Min.X+x, b.Min.Y+y))
			out.SetNRGBA(x, y, color.NRGBA{uint8(r), uint8(g), uint8(bb), 255})
		}
	}
	paleta := []color.NRGBA{{230, 40, 60, 255}, {30, 160, 70, 255}, {40, 90, 230, 255}, {240, 150, 0, 255},
		{150, 50, 200, 255}, {0, 170, 180, 255}, {200, 0, 130, 255}, {110, 110, 0, 255}}
	for _, z := range zonas {
		c := paleta[(z.N-1)%len(paleta)]
		for _, p := range z.pixeles {
			out.SetNRGBA(p%w, p/w, c)
		}
		numero(out, (z.X0+z.X1)/2-4, (z.Y0+z.Y1)/2-6, z.N)
	}
	return out
}

// numero dibuja dígitos simples de 3x5 escalados x2 en blanco con borde negro.
func numero(img *image.NRGBA, x, y, n int) {
	digitos := map[byte][5]string{
		'0': {"###", "#.#", "#.#", "#.#", "###"}, '1': {".#.", "##.", ".#.", ".#.", "###"},
		'2': {"###", "..#", "###", "#..", "###"}, '3': {"###", "..#", "###", "..#", "###"},
		'4': {"#.#", "#.#", "###", "..#", "..#"}, '5': {"###", "#..", "###", "..#", "###"},
		'6': {"###", "#..", "###", "#.#", "###"}, '7': {"###", "..#", "..#", "..#", "..#"},
		'8': {"###", "#.#", "###", "#.#", "###"}, '9': {"###", "#.#", "###", "..#", "###"},
	}
	s := strconv.Itoa(n)
	for k := 0; k < len(s); k++ {
		d := digitos[s[k]]
		for fy := -1; fy <= 10; fy++ {
			for fx := -1; fx <= 6; fx++ {
				img.SetNRGBA(x+k*8+fx, y+fy, color.NRGBA{0, 0, 0, 255})
			}
		}
		for fy, fila := range d {
			for fx := range fila {
				if fila[fx] == '#' {
					for sy := 0; sy < 2; sy++ {
						for sx := 0; sx < 2; sx++ {
							img.SetNRGBA(x+k*8+fx*2+sx, y+fy*2+sy, color.NRGBA{255, 255, 255, 255})
						}
					}
				}
			}
		}
	}
}

func colorFondo(src image.Image) [3]int {
	b := src.Bounds()
	var f [3]int
	for _, p := range []image.Point{b.Min, {b.Max.X - 1, b.Min.Y}, {b.Min.X, b.Max.Y - 1}, {b.Max.X - 1, b.Max.Y - 1}} {
		r, g, bb := rgb(src.At(p.X, p.Y))
		f[0] += r / 4
		f[1] += g / 4
		f[2] += bb / 4
	}
	return f
}
