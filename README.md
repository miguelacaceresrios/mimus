<p align="center">
  <img src="recursos/banner.png" alt="Mimus" width="100%">
</p>

Mimus es un asistente de escritorio para Windows. Muestra avisos, alarmas y tareas a través de un personaje, se integra con Claude Code y funciona en local con un consumo mínimo de recursos. Los personajes son mods de solo datos: cualquiera puede crear uno sin programar.

## Funciones

- **Avisos con personaje.** Cuadro de diálogo estilo novela visual, con sprite, expresión y texto animado.
- **Alarmas y tareas.** Alarmas puntuales, diarias o en días laborables; tareas con fecha de vencimiento. Las alarmas perdidas con el equipo apagado se notifican al arrancar.
- **Respuestas rápidas.** Cada aviso ofrece acciones: completar, posponer o repetir.
- **Integración con Claude Code.** Ventana de chat, servidor MCP y hooks para avisar cuando Claude termina o solicita permiso.
- **No molestar.** Silencio manual (1 hora o hasta el día siguiente), horas tranquilas diarias y silencio automático en aplicaciones a pantalla completa. Aplica a todas las fuentes: agente, hooks y MCP. Las alarmas y tareas quedan en espera y se muestran al terminar el silencio.
- **Historial** de los últimos 200 avisos.
- **Vigilancia de procesos:** avisa si un proceso se cierra o supera un límite de memoria.
- **Personajes moddeables** con herencia, validación y empaquetado.

## Requisitos

- Windows 10 u 11.
- [Go 1.22+](https://go.dev/dl/) solo si se compila desde el código (`winget install GoLang.Go`).
- Opcional: [Claude Code](https://claude.com/claude-code) para el chat y las integraciones.

## Instalación

**Paquete compilado.** Descargar `mimus-<versión>-windows-amd64.zip` desde [Releases](https://github.com/miguelacaceresrios/mimus/releases), descomprimir y ejecutar `instalar.cmd`. No requiere Go.

**Desde el código.** En PowerShell:

```powershell
irm https://raw.githubusercontent.com/miguelacaceresrios/mimus/master/instalar.ps1 | iex
```

También puede descargarse el repositorio y ejecutar `instalar.cmd`.

El instalador compila el proyecto si hace falta, lo copia a `%LOCALAPPDATA%\Mimus`, crea un acceso en el menú Inicio, lo registra para arrancar con Windows y lo inicia. No requiere permisos de administrador.

Opciones: `-sin-inicio` (no arrancar con Windows), `-sin-acceso` (sin acceso en el menú Inicio), `-no-abrir`.

Desinstalación:

```powershell
& "$env:LOCALAPPDATA\Mimus\bin\mimus.exe" desinstalar        # conserva datos y configuración
& "$env:LOCALAPPDATA\Mimus\bin\mimus.exe" desinstalar -todo  # elimina todo
```

Para abrir Mimus: acceso **Mimus** del menú Inicio, o doble clic en `mimusw.exe`. Si ya está abierto, abre el chat.

**Desde una copia del repositorio sin instalar:** doble clic en `abrir.cmd`. La primera vez compila los ejecutables.

<details>
<summary>Compilación manual</summary>

```powershell
git clone https://github.com/miguelacaceresrios/mimus.git
cd mimus
copy mimus.toml.ejemplo mimus.toml
go build -o bin/mimus.exe ./cmd/mimus
go build -ldflags -H=windowsgui -o bin/mimusw.exe ./cmd/mimus
bin\mimus fondo -separar
```

`mimusw.exe` es la misma aplicación compilada sin consola; el agente la usa para ejecutarse en segundo plano.

</details>

## Uso

El agente se controla desde su icono en el área de notificación:

| Opción | Función |
| --- | --- |
| Clic | El personaje dice una frase. |
| Escribirle a Claude | Abre el chat con Claude. |
| Pendientes | Tareas abiertas y próxima alarma. |
| Historial | Avisos recientes. |
| Personaje | Cambia el personaje activo. |
| No molestar | Silencio durante 1 hora o hasta mañana. |
| Ajustes | Personaje, tamaño, posición, frecuencia de charla y arranque. |
| Salir | Cierra el agente. |

`Ctrl+Alt+M` abre el chat desde cualquier ventana.

Alarmas y tareas desde la línea de comandos (`mimus` es `%LOCALAPPDATA%\Mimus\bin\mimus.exe`):

```powershell
mimus alarma 07:30 Tomar agua
mimus alarma -en 25m Revisar el horno
mimus alarma -repetir laborables 09:00 Standup
mimus tarea -vence "2026-12-20 18:00" Pagar la luz
mimus pendientes
mimus hecha <id>
mimus borrar <id>
```

## Integración con Claude Code

**Chat.** Funciona sin configuración si `claude` está instalado. Claude responde con la personalidad del personaje y con los permisos habituales: cualquier cambio requiere aprobación. Diagnóstico: `mimus chat -probar "hola"`.

**MCP.** Permite a Claude mostrar avisos, crear alarmas y tareas y consultar pendientes:

```powershell
claude mcp add -s user mimus -- "$env:LOCALAPPDATA\Mimus\bin\mimus.exe" mcp
```

**Hooks.** En `~/.claude/settings.json`:

```json
"hooks": {
  "Stop": [{ "hooks": [{ "type": "command", "command": "%LOCALAPPDATA%/Mimus/bin/mimus.exe decir claude.listo" }] }],
  "Notification": [{ "matcher": "permission_prompt", "hooks": [{ "type": "command", "command": "%LOCALAPPDATA%/Mimus/bin/mimus.exe decir claude.permiso" }] }]
}
```

## Configuración

La ventana de Ajustes escribe en `mimus.toml` (junto a la carpeta `mods`), que también puede editarse a mano. Referencia: `mimus.toml.ejemplo`.

```toml
mod = "michi"               # personaje activo
tamano = "pequeno"          # pequeno | novela
posicion = "abajo-derecha"  # abajo-derecha | abajo-centro | ...
charla = true               # frases espontáneas
charla_cada = "30m"
horas_tranquilas = "23:00-08:00"  # silencio diario

[[vigilar]]
proceso = "obs64.exe"
ram_max_mb = 3000
```

Los datos se guardan en `datos/`: estado de alarmas y tareas, historial, silencio y registro (`mimus.log`).

## Personajes

| ID | Descripción |
| --- | --- |
| `michi` | Personaje por defecto. |
| `michibobo` | Variante de `michi` con otras expresiones y frases. |
| `base` | Personaje neutro del que heredan los demás. |

Crear un personaje:

```powershell
mimus mod nuevo -nombre "Luna" luna     # genera mods/luna con plantillas
mimus sprites -mod luna carpeta\        # recorta fondos y coloca los sprites
mimus mod revisar luna                  # valida el personaje
mimus mod empaquetar luna               # genera luna.zip
mimus mod instalar luna.zip             # instala desde archivo o URL https
```

Un personaje define nombre, personalidad, frases por evento, estilo visual, efectos por emoción y un sprite por emoción. Puede heredar de otro y redefinir solo lo necesario. Los mods no contienen código ejecutable. Documentación completa en [MODS.md](MODS.md).

## Privacidad

Todo se ejecuta en local. Mimus no envía datos a ningún servicio; el chat usa la instalación de Claude Code del usuario y solo transmite lo que se escribe en él.

El arte incluido (personajes, marcas e icono) es original del proyecto. Las imágenes de terceros usadas en personajes propios deben mantenerse fuera del repositorio.

## Referencia técnica

<details>
<summary>Comandos</summary>

| Comando | Función |
| --- | --- |
| `abrir` | Arranca el agente o, si ya está abierto, abre el chat. |
| `instalar`, `desinstalar` | Instalación en `%LOCALAPPDATA%\Mimus`. |
| `fondo [-separar] [-mod id]`, `fondo estado`, `fondo detener` | Agente en segundo plano. |
| `inicio activar \| desactivar \| estado` | Arranque con Windows. |
| `alarma`, `tarea`, `pendientes`, `hecha`, `borrar` | Alarmas y tareas. |
| `chat [-probar "msg"]` | Chat con Claude. |
| `historial [-consola]` | Avisos recientes. |
| `ajustes [-vista salida.png]` | Ventana de ajustes. |
| `decir [-mod id] [-consola] <evento> [clave=valor ...]` | Dispara un evento; lo usan los hooks. |
| `vista -mod id -emocion e -texto "..." salida.png` | Renderiza un diálogo a PNG. |
| `mods`, `info [-mod id]` | Personajes instalados. |
| `mod nuevo \| revisar \| empaquetar \| instalar` | Gestión de personajes. |
| `sprite`, `sprites` | Recorte de fondos. |
| `mcp` | Servidor MCP por stdio. |

</details>

<details>
<summary>Arquitectura</summary>

```text
fuentes                    núcleo                       salidas
alarmas y tareas  ─┐                                 ┌─> diálogo
procesos          ─┼─> evento ─> no molestar ─> mod ─┼─> historial
Claude Code       ─┤                                 └─> chat
charla            ─┘
```

El agente decide qué notificar; el personaje decide cómo. Revisa alarmas y tareas cada 15 s y procesos cada 30 s. Los diálogos se muestran de uno en uno y no toman el foco. Las ventanas son WPF generadas mediante PowerShell, sin dependencias adicionales.

```text
cmd/mimus/         comandos, agente e instalador
internal/agente    bucle del agente
internal/aviso     ventanas: diálogo, chat, ajustes, bandeja
internal/estado    alarmas y tareas
internal/mcp       servidor MCP
internal/mod       carga, herencia y validación de personajes
internal/sistema   integración con Windows
internal/sprite    recorte de fondos
mods/              personajes
recursos/          icono y banner
```

</details>

<details>
<summary>Desarrollo</summary>

```powershell
go test ./...
go vet ./...
.\empaquetar.ps1    # genera dist/mimus-<versión>-windows-amd64.zip
```

Icono del ejecutable, generado desde `recursos/mimus.ico`:

```powershell
go run github.com/akavel/rsrc@v0.10.2 -ico recursos/mimus.ico -o cmd/mimus/rsrc_windows_amd64.syso
```

</details>

## Hoja de ruta

- [x] Agente: alarmas, tareas, vigilancia de procesos, arranque con Windows
- [x] Diálogo con emociones, marcas y onomatopeyas
- [x] Personajes con herencia, creación y validación
- [x] Integración con Claude Code: chat, MCP y hooks
- [x] Ajustes, no molestar e historial
- [x] Animaciones en reposo
- [x] Instalador
- [ ] Voz por personaje
- [ ] Galería de personajes

## Autor

Miguel Angel Caceres Rios
