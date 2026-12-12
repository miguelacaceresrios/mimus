# Guía de personajes

Un personaje de Mimus es una carpeta dentro de `mods/` compuesta por archivos TOML e imágenes. Los personajes no contienen código ejecutable.

## Flujo de trabajo

```powershell
mimus mod nuevo -nombre "Luna" luna      # genera mods/luna con plantillas comentadas
mimus sprites -mod luna imagenes\        # recorta fondos y copia los sprites al mod
mimus mod revisar luna                   # valida el personaje
```

Tras editar `mod.toml` y `frases.toml`, el personaje se activa desde el menú de la bandeja (Personaje) o desde Ajustes.

Por defecto un personaje nuevo hereda de `base`. Con `-hereda <id>` puede partir de otro personaje. Todo lo que no se redefina se hereda: frases, estilo, efectos, textos e imágenes.

## Estructura

```text
mods/luna/
├── mod.toml            metadatos, personalidad, estilo, efectos y textos
├── frases.toml         frases por evento
├── LEEME.md
└── img/
    ├── icono.png       icono de la bandeja
    ├── emociones/      un PNG por emoción (neutral.png, feliz.png, ...)
    └── marcas/         marcas propias (opcional)
```

## mod.toml

| Sección | Contenido |
| --- | --- |
| `[personaje]` | `descripcion`: personalidad y forma de hablar; Claude la usa en avisos y en el chat. `apodo`: cómo se dirige al usuario. `muletillas`. |
| `[mascota]` | `charla_cada`: intervalo de las frases espontáneas. |
| `[emociones]` | Nombre de cada emoción y cuándo usarla. Claude elige a partir de esta lista. |
| `[estilo]` | Colores, fuente, tamaño y posición del diálogo. Las opciones están documentadas en `mods/base/mod.toml`. |
| `[efectos.<emocion>]` | Animaciones y marcas por emoción. |
| `[textos]` | Textos del menú, el chat y los botones. `mimus mod nuevo` incluye la lista completa. |

Los textos admiten las variables `{nombre}` y `{apodo}`.

### Efectos por emoción

```toml
[efectos.enojada]
sacudida = 14          # desplazamiento de la caja al aparecer (px)
temblor = 0.5          # temblor continuo del texto (px)
salto = 12             # rebote del sprite (px)
latido = 2             # pulso del sprite (%)
velocidad = 1.4        # factor de velocidad de escritura (>1 es más lento)
brillo = "#FF6B6B"     # resplandor del texto
color = "#FFD0D0"      # color del texto
aura = "#B0002A"       # resplandor del sprite
marca = "enojo"        # img/marcas/enojo.png sobre el sprite
marca_x = 0.8          # centro horizontal de la marca (fracción del ancho del sprite)
marca_y = 0.12         # centro vertical de la marca (fracción del alto)
marca_tam = 0.24       # ancho de la marca (fracción del ancho del sprite)
onomatopeya = "¡Fsss!" # texto breve junto al personaje (máx. 14 caracteres)
```

Herencia de efectos: un valor vacío o `0` hereda el del padre. Para desactivar un valor heredado se usa `"ninguno"` en colores, marca u onomatopeya, y `-1` en valores numéricos.

Marcas incluidas en `base`: `enojo`, `sudor`, `lineas`, `brillos`, `corazones`, `sorpresa`.

## frases.toml

```toml
[charla]
lineas = [
  "Frase sin emoción explícita, {apodo}.",
  { texto = "Frase con emoción propia.", emocion = "feliz" },
]

[alarma.disparo]
emocion = "neutral"    # emoción por defecto del evento
lineas = ["Son las {hora}. {mensaje}"]
```

- Cada evento elige una frase al azar.
- `charla.manana`, `charla.tarde` y `charla.noche` se usan según la hora; si no existen, se usa `charla`.
- `||` divide una frase en varias páginas.
- Variables generales: `{nombre}`, `{apodo}`, `{hora}`, `{muletilla}`. Variables por evento: `{mensaje}`, `{tarea}`, `{proceso}`, `{ram}`.

| Evento | Cuándo ocurre |
| --- | --- |
| `saludo.inicio` | Al iniciar el agente. |
| `charla` | Frases espontáneas y clic en el icono. |
| `alarma.disparo` | Una alarma llega a su hora. |
| `alarma.perdida` | Una alarma venció con el equipo apagado. |
| `tarea.vence` | Una tarea llega a su fecha límite. |
| `proceso.caido` | Un proceso vigilado se cerró. |
| `proceso.ram_alta` | Un proceso vigilado superó su límite de memoria. |
| `claude.listo` | Claude Code terminó (hook). |
| `claude.permiso` | Claude Code solicita permiso (hook). |
| `claude.error` | Error en la integración con Claude. |

## Sprites

- Formato PNG con fondo transparente. Todos los sprites deben tener el mismo tamaño y encuadre para evitar saltos al cambiar de emoción.
- `mimus sprites -mod <id> <carpeta>` procesa una carpeta con archivos nombrados por emoción (`feliz.png`, `triste.jpg`, `icono.png`, ...): elimina el fondo uniforme, recorta y copia el resultado al mod. `-desvanecer 60` difumina el borde inferior de imágenes cortadas.
- Para eliminar zonas de fondo encerradas: `mimus sprite -huecos entrada.png diagnostico.png` identifica las regiones y `-borrar 2,5` las elimina.
- Parpadeo (opcional): un archivo `<emocion>_parpadeo.png` junto a la imagen de la emoción, con el mismo tamaño y los ojos cerrados. El personaje parpadea cada 3 a 6 segundos mientras el diálogo está visible.
- Todos los sprites tienen una animación de respiración sutil, salvo en emociones con `latido`.
- Solo deben distribuirse imágenes propias o con permiso de su autor.

## Prueba y distribución

```powershell
mimus mod revisar luna                              # errores y advertencias
mimus vista -mod luna -emocion feliz prueba.png     # renderiza el diálogo a PNG
mimus decir -mod luna charla                        # muestra una frase
mimus chat -mod luna                                # chat con Claude usando el personaje
mimus mod empaquetar luna                           # genera luna.zip
mimus mod instalar luna.zip                         # instala desde archivo o URL https
```
