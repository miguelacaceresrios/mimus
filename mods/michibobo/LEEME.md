# Michi Bobo

Personaje para [Mimus](https://github.com/miguelacaceresrios/mimus). Identificador: `michibobo`. Hereda de `michi`.

Variante de Michi con expresión ausente y humor seco. Habla poco y con calma, da importancia a detalles absurdos y poca a los problemas graves, aunque siempre comunica lo relevante. Muletillas: "mrr", "...", "eh", "ñam".

## Diferencias con Michi

Este personaje sirve como ejemplo de personaje derivado: hereda estilo, marcas y textos, y redefine solo lo siguiente.

- Sprites propios para las siete emociones, con las mismas proporciones que los de Michi.
- Personalidad, muletillas y frases.
- Frases espontáneas cada 25 minutos en lugar de 30.
- Efectos más contenidos: desactiva valores heredados con `-1` y `"ninguno"`.

## Emociones

| Emoción | Expresión | Cambios respecto a Michi | Parpadeo |
| --- | --- | --- | --- |
| `neutral` | Mirada perdida. | Escritura más lenta (×1,5). | Sí |
| `feliz` | Ojos cerrados y lengua fuera. | Onomatopeya "blep". | No |
| `orgullosa` | Párpados caídos y sonrisa ladeada. | Sin aura; onomatopeya "ñam". | Sí |
| `sorprendida` | Ojos pequeños y boca abierta. | Sin sacudida; onomatopeya "oh.". | Sí |
| `preocupada` | Ojos bizcos. | Sin temblor; onomatopeya "¿eh?". | Sí |
| `enojada` | Párpados caídos y boca recta. | Sin sacudida ni brillo rojo; escritura ×1,8; onomatopeya "hm.". | Sí |
| `triste` | Ojos grandes y brillantes. | Marca `lineas` más baja y más grande. | Sí |

## Contenido

| Archivo | Contenido |
| --- | --- |
| `mod.toml` | Personalidad, efectos redefinidos y textos. |
| `frases.toml` | Frases para todos los eventos. |
| `img/icono.png` | Icono de la bandeja. |
| `img/emociones/` | Sprites por emoción y fotogramas de parpadeo. |

## Créditos

Arte original creado para Mimus. Puede usarse, modificarse y distribuirse junto con el proyecto.
