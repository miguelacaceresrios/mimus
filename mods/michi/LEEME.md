# Michi

Personaje por defecto de [Mimus](https://github.com/miguelacaceresrios/mimus). Identificador: `michi`. Hereda de `base`.

Gato de escritorio perezoso y algo dramático. Avisa y recuerda tareas con tono casual, como si hiciera un favor. Muletillas: "miau", "nya", "mrrp".

## Emociones

| Emoción | Uso | Efecto | Parpadeo |
| --- | --- | --- | --- |
| `neutral` | Aviso normal. | Ninguno. | Sí |
| `feliz` | Algo salió bien. | Salto, marca `corazones`, "♪". | No |
| `orgullosa` | Un logro grande. | Salto, aura dorada, marca `brillos`. | No |
| `sorprendida` | Algo inesperado. | Salto y sacudida, marca `sorpresa`, "¡¿Miau?!". | No |
| `preocupada` | Algo pinta mal pero aún no falla. | Temblor, marca `sudor`. | Sí |
| `enojada` | Algo falló. | Sacudida, texto rojo, marca `enojo`, "¡Fsss!". | Sí |
| `triste` | Se perdió algo. | Marca `lineas`. | Sí |

## Estilo

Diálogo compacto (430 × 92 px) en la esquina inferior derecha, acento lila `#B39DDB` sobre fondo `#221B2B`, fuente Segoe UI Semibold.

## Contenido

| Archivo | Contenido |
| --- | --- |
| `mod.toml` | Personalidad, emociones, estilo, efectos y textos. |
| `frases.toml` | Frases para todos los eventos. |
| `img/icono.png` | Icono de la bandeja. |
| `img/emociones/` | Sprites por emoción y fotogramas de parpadeo. |

## Variantes

`michibobo` hereda de este personaje y redefine expresiones, frases y efectos. Sirve como ejemplo de personaje derivado.

## Créditos

Arte original creado para Mimus. Puede usarse, modificarse y distribuirse junto con el proyecto.
