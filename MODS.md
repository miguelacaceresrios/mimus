# Crear personajes para Mimus

Un personaje es una carpeta en `mods/`. No hace falta programar: todo se define en archivos de texto (TOML) e imágenes.

## En 4 pasos

```
mimus mod nuevo -nombre "Luna" luna      # crea mods/luna/ lista para editar
# edita mods/luna/mod.toml y mods/luna/frases.toml
mimus sprites -mod luna mis-imagenes/   # recorta fondos y coloca los sprites
mimus mod revisar luna                  # te dice qué falta o qué está mal
```

Después elígelo desde el icono junto al reloj: **Personaje → Luna**.

Para partir de otro personaje en vez de `base`, usa `-hereda michi`. Todo lo que no cambies se hereda: frases, estilo, efectos, textos e imágenes.

## Estructura

```
mods/luna/
├── mod.toml            personalidad, estilo, efectos, textos
├── frases.toml         lo que dice en cada evento
├── LEEME.md
└── img/
    ├── icono.png       icono junto al reloj (se usa la parte de arriba)
    ├── emociones/      un PNG por emoción: neutral.png, feliz.png...
    └── marcas/         marcas propias (opcional)
```

## mod.toml

| Sección | Para qué sirve |
|---|---|
| `[personaje]` | `descripcion` (cómo es y cómo habla; Claude la usa en avisos y en el chat), `apodo` (cómo te llama), `muletillas`. |
| `[mascota]` | `charla_cada`: cada cuánto habla solo. |
| `[emociones]` | Nombre de la emoción y cuándo usarla. Claude elige con esta lista. |
| `[estilo]` | Colores, fuente, tamaño y posición del diálogo. Todas las opciones están comentadas en `mods/base/mod.toml`. |
| `[efectos.<emocion>]` | Animaciones y marcas por emoción (ver abajo). |
| `[textos]` | Textos del menú, el chat y los botones. `mimus mod nuevo` los lista todos. |

Los textos admiten `{nombre}` y `{apodo}`.

### Efectos por emoción

```toml
[efectos.enojada]
sacudida = 14          # px que se sacude la caja al aparecer
temblor = 0.5          # px de temblor continuo del texto
salto = 12             # px de rebote del sprite
latido = 2             # % de pulso del sprite
velocidad = 1.4        # >1 escribe más lento
brillo = "#FF6B6B"     # resplandor del texto
color = "#FFD0D0"      # color del texto
aura = "#B0002A"       # resplandor del sprite
marca = "enojo"        # img/marcas/enojo.png sobre el sprite
marca_x = 0.8          # centro de la marca (fracción del ancho del sprite)
marca_y = 0.12         # (fracción del alto)
marca_tam = 0.24       # ancho de la marca (fracción del ancho del sprite)
onomatopeya = "¡Fsss!" # aparece de golpe junto al personaje
```

Para **apagar** algo heredado del padre: `"ninguno"` en colores, marca u onomatopeya, y `-1` en números (por ejemplo `sacudida = -1`). Un valor vacío o `0` significa "heredar".

Marcas incluidas en `base`: `enojo`, `sudor`, `lineas`, `brillos`, `corazones`, `sorpresa`.

## frases.toml

```toml
[charla]
lineas = [
  "Frase normal, {apodo}.",
  { texto = "Frase con emoción propia.", emocion = "feliz" },
]

[alarma.disparo]
emocion = "neutral"    # emoción por defecto de este evento
lineas = ["Son las {hora}. {mensaje}"]
```

- Cada evento elige una frase al azar.
- `charla.manana`, `charla.tarde` y `charla.noche` se usan según la hora; si no existen, se usa `charla`.
- Separa el texto con `||` para tener varias páginas.
- Variables: `{nombre}`, `{apodo}`, `{hora}` y `{muletilla}` en cualquier evento. Algunos eventos traen las suyas: `{mensaje}`, `{tarea}`, `{proceso}`, `{ram}`.

Eventos: `saludo.inicio`, `charla`, `alarma.disparo`, `alarma.perdida`, `tarea.vence`, `proceso.caido`, `proceso.ram_alta`, `claude.listo`, `claude.permiso`, `claude.error`.

## Sprites

- PNG con fondo transparente, todos del mismo tamaño y encuadre (si no, el personaje "salta" al cambiar de emoción).
- `mimus sprites -mod luna <carpeta>` procesa una carpeta con archivos nombrados por emoción (`feliz.png`, `triste.jpg`, `icono.png`...): quita el fondo liso, recorta y los copia al mod. Con `-desvanecer 60` difumina el borde de abajo si la imagen está cortada.
- Si quedan zonas del fondo encerradas (entre el pelo, por ejemplo): `mimus sprite -huecos entrada.png diagnostico.png` y luego `-borrar 2,5`.
- **Parpadeo (opcional):** pon `<emocion>_parpadeo.png` junto a la imagen de la emoción (mismo tamaño, ojos cerrados) y el personaje parpadeará cada 3-6 s mientras habla. Si no hay, simplemente no parpadea. Además, todo sprite "respira" con un vaivén sutil, salvo que la emoción tenga `latido`.
- Comparte solo imágenes que puedas compartir: arte propio o con permiso del autor.

## Probar y compartir

```
mimus mod revisar luna                              # errores y sugerencias
mimus vista -mod luna -emocion feliz prueba.png     # captura del diálogo
mimus decir -mod luna charla                        # que hable ahora
mimus chat -mod luna                                # chat con Claude con su voz
mimus mod empaquetar luna                           # luna.zip listo para compartir
mimus mod instalar luna.zip                         # (o una URL https)
```
