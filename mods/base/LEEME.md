# Base

Personaje raíz de [Mimus](https://github.com/miguelacaceresrios/mimus). Identificador: `base`.

Todos los personajes heredan de `base`, directa o indirectamente. Define los valores por defecto de cada sección, de modo que un personaje derivado solo necesita redefinir lo que cambia. También puede usarse como personaje: es un asistente neutro y breve, sin sprite propio.

Este personaje no debe modificarse para personalizar Mimus. Los cambios deben hacerse en un personaje derivado (`mimus mod nuevo`) o en `mimus.toml`.

## Valores por defecto

| Sección | Contenido |
| --- | --- |
| `[personaje]` | Descripción neutra, tono `neutro`. |
| `[mascota]` | Frases espontáneas cada 45 minutos. |
| `[voz]` | Motor `sistema`. |
| `[estilo]` | Diálogo de 600 × 128 px en la esquina inferior derecha, sprite de 300 px, fuente Segoe UI, acento `#8FA3BF`. Cada opción está documentada en `mod.toml`. |
| `[textos]` | Textos de menú, chat y botones de respuesta. |

## Frases

`frases.toml` cubre todos los eventos, de modo que ningún personaje queda sin respuesta:

`saludo.inicio`, `charla`, `charla.noche`, `alarma.disparo`, `alarma.perdida`, `tarea.vence`, `proceso.caido`, `proceso.ram_alta`, `claude.listo`, `claude.permiso`, `claude.error`.

`mimus mod revisar` advierte cuando un personaje usa las frases de `base` para algún evento.

## Marcas

Imágenes en `img/marcas/` disponibles para todos los personajes mediante `marca = "<nombre>"` en `[efectos.<emocion>]`:

| Marca | Uso habitual |
| --- | --- |
| `enojo` | Enfado. |
| `sudor` | Preocupación o nervios. |
| `lineas` | Tristeza o desánimo. |
| `brillos` | Orgullo o logro. |
| `corazones` | Alegría o afecto. |
| `sorpresa` | Sorpresa. |

Un personaje puede añadir marcas propias en su `img/marcas/` o reemplazar estas con el mismo nombre.

## Contenido

| Archivo | Contenido |
| --- | --- |
| `mod.toml` | Valores por defecto de todas las secciones, documentados. |
| `frases.toml` | Frases para todos los eventos. |
| `img/icono.png` | Icono de Mimus; se usa cuando un personaje no define el suyo. |
| `img/marcas/` | Marcas compartidas. |

Documentación completa: [MODS.md](https://github.com/miguelacaceresrios/mimus/blob/master/MODS.md).
