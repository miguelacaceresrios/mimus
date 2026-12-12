<p align="center">
  <img src="recursos/banner.png" alt="Mimus: tu mascota de escritorio que avisa, charla y le habla a Claude por ti" width="100%">
</p>

<p align="center">
  <b>Una mascota de escritorio que te acompaña mientras trabajas.</b><br>
  Te recuerda tus cosas, comenta lo que pasa y, si quieres, le pregunta a Claude por ti.<br>
  Ligera, local y con personajes que cualquiera puede crear.
</p>

---

## Qué hace

- 💬 **Te habla con personalidad.** Avisos en un cuadro estilo novela visual, con el personaje, su expresión y el texto escribiéndose letra a letra.
- ⏰ **Alarmas y tareas.** "Recuérdame en 25 minutos", tareas con fecha, alarmas diarias. Si el PC estaba apagado, te dice qué se perdió.
- ✅ **Respondes con un clic.** En una alarma eliges *Listo* u *Otra vez en 5 min*; en una tarea vencida, *Hecha* o *En 30 min*.
- 🤖 **Habla con Claude por ti.** Una ventana de chat donde Claude responde con la voz del personaje. También te avisa cuando Claude Code termina o necesita permiso.
- 🔕 **No molesta cuando no debe.** Se calla solo en juegos y apps a pantalla completa, y tienes "No molestar" a mano. Lo importante espera y sale cuando estés libre.
- 📜 **Historial.** ¿Se cerró un aviso antes de leerlo? Está en el historial.
- 🧩 **Personajes moddeables.** Cada personaje es una carpeta con textos e imágenes. Sin programar.
- 🪶 **Ligero.** Vive en el área de notificación y casi no consume.

## Empezar

Necesitas **Windows 10/11** y [Go 1.22+](https://go.dev/dl/) (`winget install GoLang.Go`). Pega esto en PowerShell:

```powershell
irm https://raw.githubusercontent.com/miguelacaceresrios/mimus/master/instalar.ps1 | iex
```

O descarga el repo y haz doble clic en **`instalar.cmd`**. El instalador compila Mimus, lo copia a `%LOCALAPPDATA%\Mimus` (sin permisos de administrador), crea el acceso en el menú Inicio, lo deja arrancando con Windows y lo abre.

Listo: el personaje te saluda y su icono aparece junto al reloj (si no lo ves, está bajo la flecha **^**). Para quitarlo: `mimus desinstalar` (tus datos se quedan; `-todo` los borra también).

<details>
<summary>Instalación manual (para desarrollar)</summary>

```powershell
git clone https://github.com/miguelacaceresrios/mimus.git
cd mimus
copy mimus.toml.ejemplo mimus.toml
go build -o bin/mimus.exe ./cmd/mimus
go build -ldflags -H=windowsgui -o bin/mimusw.exe ./cmd/mimus
bin\mimus fondo -separar
```

</details>

## Cómo se usa

Casi todo está en el **icono junto al reloj**:

| Opción | Qué hace |
| --- | --- |
| **Clic** | El personaje dice algo. |
| **Escribirle a Claude…** | Abre el chat. La respuesta aparece mientras Claude la escribe. |
| **Pendientes** | Tus tareas y la próxima alarma. |
| **Historial…** | Los últimos avisos. |
| **Personaje** | Cambia de personaje al momento. |
| **No molestar** | 1 hora, hasta mañana o volver a avisar. |
| **Ajustes…** | Personaje, tamaño, posición, cada cuánto charla y arranque con Windows. |

Para alarmas y tareas, desde una terminal:

```powershell
bin\mimus alarma 07:30 Tomar agua
bin\mimus alarma -en 25m Sacar la pizza
bin\mimus alarma -repetir laborables 09:00 Standup
bin\mimus tarea -vence "2026-12-20 18:00" Pagar la luz
bin\mimus pendientes
bin\mimus hecha <id>
```

O pídeselo a Claude ("recuérdame en una hora revisar el deploy") si conectaste Claude Code (ver abajo).

## Personajes

| Personaje | Cómo es |
| --- | --- |
| **Michi** | Gato perezoso y un poco dramático. El personaje por defecto. |
| **Michi Bobo** | Michi en versión silly: mirada perdida, bizco, *blep*. |
| **Base** | Neutro y sin adornos; todos los demás heredan de él. |

Cambia de personaje desde **Personaje** en el menú del icono o en **Ajustes…**.

### Crear el tuyo

```powershell
bin\mimus mod nuevo -nombre "Luna" luna    # crea mods/luna/ lista para editar
bin\mimus sprites -mod luna mis-imagenes\  # quita fondos y coloca los sprites
bin\mimus mod revisar luna                 # te dice qué falta o qué está mal
```

Un personaje es una carpeta con su personalidad, sus frases, sus colores y una imagen por emoción. Puede heredar de otro y cambiar solo lo que quiera. Guía completa: **[MODS.md](MODS.md)**.

Para compartirlo: `mimus mod empaquetar luna` crea un `.zip`, y `mimus mod instalar luna.zip` (o una URL https) lo instala. Los mods solo contienen datos, nunca código.

## Conectar con Claude Code

**Chat.** No necesita configuración: si tienes [Claude Code](https://claude.com/claude-code) instalado, **Escribirle a Claude…** ya funciona. Claude responde con la voz del personaje pero con permisos normales: no cambia nada sin tu aprobación. Para comprobarlo desde una terminal: `bin\mimus chat -probar "hola"`.

**MCP.** Para que Claude pueda avisarte, poner alarmas y crear tareas a través del personaje:

```powershell
claude mcp add --scope user mimus -- %LOCALAPPDATA%/Mimus/bin/mimus.exe mcp
```

**Hooks.** Para que te avise cuando Claude termina o pide permiso, en `~/.claude/settings.json`:

```json
"hooks": {
  "Stop": [{ "hooks": [{ "type": "command", "command": "%LOCALAPPDATA%/Mimus/bin/mimus.exe decir claude.listo" }] }],
  "Notification": [{ "matcher": "permission_prompt", "hooks": [{ "type": "command", "command": "%LOCALAPPDATA%/Mimus/bin/mimus.exe decir claude.permiso" }] }]
}
```

## Configuración

Los **Ajustes…** guardan en `mimus.toml`, que también puedes editar a mano (mira `mimus.toml.ejemplo`). Ahí además se configuran los procesos a vigilar: te avisa si se caen o si usan demasiada RAM.

```toml
mod = "michi"
tamano = "pequeno"       # o "novela" (grande, estilo novela visual)
posicion = "abajo-derecha"
charla_cada = "30m"

[[vigilar]]
proceso = "obs64.exe"
ram_max_mb = 3000
```

Tus datos viven en `datos/`: alarmas y tareas (`estado.json`), historial y registro (`mimus.log`). Nada sale de tu PC salvo lo que escribas en el chat con Claude.

## Privacidad y arte

- Todo funciona en local; el chat usa tu propia instalación de Claude Code.
- El arte incluido (Michi, Michi Bobo, marcas, icono) se hizo para Mimus y se puede compartir.
- Si usas imágenes de terceros en tus personajes, mantenlas fuera del repositorio (por ejemplo, con una línea en `.gitignore`).

---

<details>
<summary><b>Referencia técnica</b></summary>

### Comandos

| Comando | Qué hace |
| --- | --- |
| `fondo [-separar] [-mod id]` / `fondo estado` / `fondo detener` | Agente en segundo plano. |
| `inicio activar` / `inicio desactivar` | Arranque con Windows. |
| `alarma`, `tarea`, `pendientes`, `hecha`, `borrar` | Alarmas y tareas. |
| `chat [-probar "msg"]` | Chat con Claude. |
| `historial [-consola]` | Últimos avisos. |
| `ajustes [-vista salida.png]` | Ventana de ajustes. |
| `decir [-mod id] [-consola] <evento> clave=valor` | Dispara un evento (lo usan los hooks). |
| `vista -mod id -emocion e -texto "..." salida.png` | Captura del diálogo para probar estilos. |
| `mods`, `info -mod id` | Personajes instalados y detalles. |
| `mod nuevo`, `mod revisar`, `mod empaquetar`, `mod instalar` | Crear y compartir personajes. |
| `sprite` / `sprites` | Quitar fondos a imágenes (una o una carpeta). |
| `mcp` | Servidor MCP para Claude Code. |

### Cómo funciona

```text
FUENTES                NÚCLEO                     SALIDAS
alarmas y tareas ─┐                            ┌─> diálogo (novela visual)
procesos         ─┼─> evento ─> personaje ─────┼─> historial
Claude Code      ─┤      (no molestar)         └─> chat con Claude
charla           ─┘
```

El agente decide **qué** avisar; el personaje decide **cómo** decirlo. Revisa alarmas y tareas cada 15 s y procesos cada 30 s. Los diálogos salen de uno en uno y no roban el foco.

### Estructura

```text
cmd/mimus/         comandos y agente
internal/agente    bucle del agente
internal/aviso     ventanas (diálogo, chat, ajustes, icono) en WPF vía PowerShell
internal/estado    alarmas y tareas
internal/mcp       servidor MCP
internal/mod       personajes, herencia y revisión
internal/sistema   Windows: arranque, procesos, pantalla completa
internal/sprite    recorte de fondos
mods/              personajes
recursos/          icono y banner
```

### Desarrollo

```powershell
go test ./...
go vet ./...
```

El icono del ejecutable se genera desde `recursos/mimus.ico`:

```powershell
go run github.com/akavel/rsrc@v0.10.2 -ico recursos/mimus.ico -o cmd/mimus/rsrc_windows_amd64.syso
```

</details>

## Hoja de ruta

- [x] Agente en segundo plano: alarmas, tareas, procesos, arranque con Windows
- [x] Diálogo estilo novela visual con emociones, marcas y onomatopeyas
- [x] Personajes con herencia, creación y revisión de mods
- [x] Claude Code: chat con streaming, MCP y hooks
- [x] Ajustes, no molestar e historial
- [x] Animaciones en reposo (parpadeo, respiración)
- [x] Instalador
- [ ] Voz por personaje
- [ ] Galería de personajes

## Autor

Miguel Angel Caceres Rios
