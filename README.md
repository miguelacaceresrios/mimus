# Mimus

Agente personal de bajo consumo para alarmas, tareas y automatización, con personajes y voces intercambiables.

El agente decide **qué** avisar; el personaje decide **cómo** decirlo.

> **Estado:** inicio del desarrollo. Por ahora solo existe la estructura base; las funciones de abajo son el plan de la v1.

## Qué hará

- **Alarmas y temporizadores:** repetición, posponer y aviso de alarmas perdidas.
- **Tareas:** pendientes con fecha.
- **Automatización:** acciones programadas y declaradas en la configuración.
- **Alertas de procesos:** avisa si un proceso se cae, termina o consume demasiado.
- **Personajes:** cada mod cambia frases, voz e imágenes sin tocar el código.

## Cómo funciona

```
FUENTES              NÚCLEO                SALIDAS
alarmas      ─┐                        ┌─> voz
procesos     ─┼─> evento ─> personaje ─┼─> notificación
CLI / hotkey ─┘                        └─> overlay / Discord
```

## Uso

Requiere Windows y Go 1.22 o superior.

```
go run ./cmd/mimus version
```

## Crear un personaje

Copia `mods/base` con otro nombre y edita sus archivos:

```
mods/mi-personaje/
├── mod.toml      nombre, versión y motor de voz
├── frases.toml   líneas por evento
├── audio/        clips .ogg (opcional)
└── img/          imágenes (opcional)
```

Si falta una frase, se usará la del personaje `base`. Los personajes solo contienen datos y no ejecutan código.

## Principios

- **Bajo consumo:** meta de menos de 20 MB de RAM y CPU cercana a 0 % en reposo.
- **Local primero:** funciona sin internet y sin un LLM.
- **Seguro:** solo ejecuta acciones declaradas en la configuración.

## Hoja de ruta

- [x] Estructura base
- [ ] Bus de eventos y cargador de personajes
- [ ] Alarmas, temporizadores y tareas
- [ ] Voz: clips y Piper
- [ ] Monitor de procesos
- [ ] Automatizaciones
- [ ] Plugins externos y LLM opcional

## Autor

Miguel Angel Caceres Rios
