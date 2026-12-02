# frtop

Base de una TUI en Go, multiplataforma y de bajo consumo, pensada para crecer
hacia un monitor de sistema al estilo de `btop`. Esta primera entrega reutiliza
el monitor de puertos de `tui-port` v0.2.0: lista los puertos ocupados, el
proceso que los posee, su memoria residente y permite terminarlo con una tecla.
La interfaz funciona con teclado y ratón.

Estado actual: **v0.2.0 (base en evolución)**. Arquitectura hexagonal con MVU,
adaptador Linux sobre `/proc`, vista de procesos agrupados por programa, tabla
de puertos con detalle del socket y del proceso, pestañas, orden, filtro, señales
con guardas e identidad verificada, saneamiento de la salida, configuración JSON,
cuatro temas y chrome de tres filas. La suite, el entorno dockerizado y el CI
están listos para construir encima.

La fase F01 añadió el núcleo de datos del sistema (CPU, memoria, todos los
procesos e hilos agrupados por programa); la fase F02 añadió la vista de procesos
con grupos colapsados, árbol del padre e hilos bajo demanda; la fase F03 añade
los módulos dedicados de CPU y memoria con histórico y gráficas, y el porcentaje
de CPU por hilo. La fase F04 añade PSS/memoria compartida bajo demanda, tasas de
I/O por proceso y agrupación configurable (`exe`, `name` o `cgroup`).

## Alcance de esta base

`frtop` nace como proyecto propio a partir de `tui-port` v0.2.0 (MIT, mismo
autor). El objetivo del producto es un monitor de sistema tipo `btop`; el código
actual cubre procesos agrupados, CPU, memoria y los puertos heredados, que se
conservan como módulo secundario y como banco de pruebas de la arquitectura. Las
fases siguientes se definirán antes de añadir métricas, paneles o nuevos
adaptadores.

## Por qué

`htop` ordena por CPU y memoria; los puertos quedan escondidos en `ss`, `lsof`,
`netstat` o `fuser`. Este primer módulo responde a la pregunta "¿quién tiene
este puerto?" sin cambiar de herramienta: cada fila es un socket del kernel, la
columna de proceso es su dueño y el panel de detalle concentra el resto
(usuario, ppid, RSS, hilos, hora de arranque, cmdline y todos los puertos de ese
proceso). Desde ahí, `x` o `t` cierran el proceso.

## Features de la base

- **Chrome de tres filas:** title bar centrado con la versión, pestañas numeradas
  y status bar con totales, foco y atajos. Los paneles no dibujan marcos: se
  separan con un divisor de una celda y la selección ocupa la fila completa con
  el marcador `▏`.
- **Vista de procesos (F02/F04):** pestaña `1 Procesos` por defecto. Agrupa por
  programa según la estrategia configurada (`exe` con refinamiento de intérprete,
  `name` o `cgroup`), muestra CPU, RAM, swap, I/O e hilos por grupo y despliega
  el árbol del padre solo al expandir el grupo. El detalle enseña el árbol
  completo del grupo o los datos del proceso, sus hilos y su memoria PSS. Tiene
  orden (`cpu` → `rss` → `nombre` → `procesos`) y filtro.
- **Módulo CPU (F03):** pestaña `2 CPU` a pantalla completa con uso global,
  desglose user/sys/iowait/idle, load average, tareas, histórico de 60 s en una
  gráfica braille, una sparkline por núcleo y el top de programas por CPU.
- **Módulo de memoria (F03):** pestaña `3 RAM` con usada/disponible, caché,
  buffers, swap, histórico de 60 s, barra de composición y el top de programas
  por RSS y swap.
- **Cabecera de sistema:** CPU global y por núcleo, load average, RAM
  usada/disponible, caché y swap, actualizados con el mismo ticker de 1 s.
- **Tabla de puertos:** una fila por socket con `PROTO`, `ENDPOINT`, `ESTADO`,
  `PROCESO` y `RSS`. El endpoint usa `*` para el comodín y corchetes para IPv6;
  cuando no cabe, se recorta por la izquierda para no perder el puerto.
- **Pestañas:** `1 Procesos` es la vista agrupada, `2 CPU` y `3 RAM` son los
  módulos del sistema; `4 Listen`, `5 Conn` y `6 Todas` filtran el snapshot de
  sockets por actividad (`listen`, con peer, o todo), sin volver a leer `/proc`.
- **Orden con `s`:** en puertos cicla `puerto` → `rss` → `proceso` → `pid`, con
  desempates estables por puerto, protocolo e inode; en procesos cicla `cpu` →
  `rss` → `nombre` → `procesos`.
- **Filtro en vivo con `/`:** en puertos busca por puerto, proceso, pid,
  protocolo, endpoint, estado y usuario; en procesos por programa, pid, usuario,
  `exe` o cmdline. No distingue mayúsculas. `enter` conserva el texto, `esc` lo
  limpia.
- **Detalle:** sección `socket` (proto, local, remoto, estado, uid, inode),
  sección `proceso` (nombre, usuario, ppid, RSS, hilos, inicio con antigüedad y
  cmdline ajustada) y la lista completa de puertos del proceso, con el socket
  seleccionado marcado.
- **Señales con una tecla:** `x` envía `SIGKILL` y `t` envía `SIGTERM`. El
  monitor rechaza `pid <= 0`, `pid 1` y su propio pid, exige que el socket tenga
  un proceso resuelto y vuelve a comprobar el `starttime` del kernel antes de
  cada señal, así que un PID reciclado no recibe el disparo. En la vista de
  procesos solo se permite sobre un proceso seleccionado; un grupo nunca envía
  señales.
- **Detalle de procesos:** al seleccionar un grupo se ve su árbol (raíz → hijos)
  con CPU, RSS, I/O e hilos; al seleccionar un proceso, sus datos, la lista de
  hilos con el porcentaje de CPU de cada uno y su memoria PSS/privada/compartida,
  refrescados con el snapshot del sistema.
- **PSS y memoria compartida (F04):** `/proc/<pid>/smaps_rollup` se lee solo para
  el proceso seleccionado, porque el kernel recorre sus tablas de páginas. El
  detalle distingue PSS, privada (USS), compartida y swap; sin permisos muestra
  un aviso en vez de un cero engañoso.
- **I/O por proceso (F04):** `/proc/<pid>/io` aporta los contadores acumulados de
  lectura y escritura; la UI calcula la tasa por delta y la muestra en la columna
  `I/O/s`, en el grupo y en el detalle. Los procesos de otros usuarios sin
  permiso quedan como `—`.
- **Salida saneada:** los nombres, usuarios, cmdlines, filtros, rutas y errores
  que vienen de `/proc` o de la configuración se neutralizan antes de
  renderizarse; una secuencia de control no llega a la terminal.
- **Teclado y ratón:** clic para seleccionar fila, pestañas y botón del detalle
  clicables, rueda sobre el panel bajo el cursor y arrastre del borde compartido
  para repartir el ancho.
- **Cuatro temas:** Tokyo Night (default), Catppuccin Mocha, Dracula y Gruvbox
  Dark. Cada tema define canvas, header, selección, divisor, modal, foreground,
  muted, accent, verde y rojo, así que chrome, paneles, estados y avisos cambian
  juntos.
- **Avisos flotantes:** los errores y confirmaciones aparecen como toast en la
  esquina inferior derecha, sin desplazar el layout.
- **Configuración JSON:** tema, agrupación, ancho de la tabla, detalle
  minimizado y overrides de teclas, con `--print-config` e `--init-config`.
- **Refresco de 1 s:** ticker permanente con una sola lectura en vuelo; una
  respuesta tardía se descarta y un fallo conserva el último snapshot bueno.
- **Escaneos acotados:** límites de dominio para sockets, procesos, descriptores
  por proceso, cmdline y tamaño de cada tabla de `/proc/net`.

## Sistema, procesos y módulos (F01–F04)

La capa de datos vive en `domain`, el puerto `ports.SystemService` y el adaptador
`procfs`. La vista de procesos y los módulos de CPU y memoria la consumen a
través de `app.Model` y de los componentes `processtable`, `processdetail`,
`cpupanel` y `mempanel`; `--dump-system` sigue disponible para diagnosticar el
snapshot en JSON.

- CPU global y por núcleo desde `/proc/stat`, con porcentajes por delta entre
  snapshots. Un núcleo saturado cuenta como 100 %; un proceso o grupo puede
  superar 100 % si usa varios núcleos. El módulo CPU añade el desglose
  user/sys/iowait/idle y una gráfica de 60 muestras.
- Memoria desde `/proc/meminfo`: usada, disponible, caché, buffers y swap. El
  módulo de memoria añade una gráfica de 60 muestras y la composición
  usada/caché/buffers/libre.
- Todos los procesos del host, no solo los dueños de un socket, con estado,
  RSS, swap, hilos, `exe`, cgroup, ticks de CPU y contadores de I/O.
- Agrupación por programa según `group_by`: ejecutable con refinamiento de
  intérprete (`exe`, default); nombre del kernel (`name`); o cgroup (`cgroup`).
  En los dos últimos la etiqueta y el detalle del grupo muestran el criterio. Los
  hilos del kernel se marcan y se ocultan en la tabla.
- La tabla arranca con los grupos colapsados; `enter`/`space`/`right` expanden y
  `left` contrae. El detalle muestra el árbol del padre o los datos del proceso.
- I/O acumulada de `/proc/<pid>/io` (`read_bytes`/`write_bytes`) y tasa calculada
  por delta de tiempo entre snapshots. La tasa de un grupo suma la de sus
  miembros con I/O legible; los contadores sin permiso no inventan ceros.
- PSS, memoria privada (USS), compartida y swap de `/proc/<pid>/smaps_rollup`,
  solo del proceso seleccionado y una vez por snapshot.
- Hilos bajo demanda del proceso seleccionado, con un tope de 2048. El detalle
  relee la lista y la memoria del proceso en cada snapshot y calcula el
  porcentaje de CPU por hilo con el delta de ticks; la primera muestra no tiene
  delta y se muestra `—`.
- El histórico es un ring buffer de la UI: 60 muestras de 1 s por serie. No
  viaja en el dominio ni se persiste.

```bash
frtop --dump-system | jq '.groups[] | {label, process_count, total_rss}'
```

## Permisos: la parte que importa

Las tablas `/proc/net/{tcp,tcp6,udp,udp6}` son legibles por cualquier usuario,
así que la lista de sockets se ve completa. Lo que **no** es libre es la
atribución: leer `/proc/<pid>/fd` para resolver el inode del socket solo está
permitido para procesos propios (o con la capacidad `CAP_SYS_PTRACE`/root, que
es la misma comprobación del kernel).

| Ejecución | Qué se ve |
| :--- | :--- |
| `./frtop` (usuario normal) | Todos los sockets; solo los procesos del usuario quedan atribuidos |
| `sudo ./frtop` | Todos los sockets y todos los procesos atribuidos |
| Binario con `CAP_SYS_PTRACE` | Igual que root para la atribución, sin ser root |

Los sockets sin dueño resuelto aparecen con `?` en `PROCESO`, `-` en `RSS` y,
en el detalle, con el aviso `uid N · ejecuta como root para ver todos los
procesos`.

`/proc/<pid>/io` y `/proc/<pid>/smaps_rollup` usan la misma comprobación de
ptrace: sin privilegios solo se leen los procesos propios. La tabla y el detalle
muestran `—` o un aviso de permisos para el resto, sin tratarlo como cero.

Dentro de un contenedor el binario solo ve el espacio de nombres de red y de
procesos del contenedor. El perfil `host` de Compose comparte ambos con el host
(`network_mode: host` y `pid: host`) y sirve para probar la imagen, pero la vía
recomendada para uso real es ejecutar el binario en el host.

## Plataforma

| Sistema | Estado |
| :--- | :--- |
| Linux | Soportado: adaptador sobre `/proc` |
| macOS, Windows y cualquier sistema no Linux | Compila y arranca, pero la tabla muestra `sistema no soportado` (`domain.ErrUnsupported`) |

El adaptador de otros sistemas no falla al construirse: implementa el puerto y
devuelve el error de dominio en cada lectura, así que el cableado de la TUI no
necesita build tags propios. `.goreleaser.yaml` define los binarios para linux,
darwin y windows en amd64 y arm64.

## Stack

| Componente | Versión | Import |
| :--- | :--- | :--- |
| Go | 1.27.4 | — |
| Bubble Tea | v2.1.2 | `charm.land/bubbletea/v2` |
| Lip Gloss | v2.1.1 | `charm.land/lipgloss/v2` |
| Bubbles | v2.2.1 | `charm.land/bubbles/v2` |
| GoReleaser (release) | v2.20.2 | — |
| Air (hot reload) | v1.67.4 | — |
| Alpine (imagen de runtime) | 3.24.4 | — |

Las dependencias usan los paths canónicos v2 (`charm.land/...`), no los antiguos
`github.com/charmbracelet/...`. `.goreleaser.yaml` usa el esquema `version: 2` y
el workflow de release fija GoReleaser v2.20.2.

## Estructura del proyecto

```
frtop/
├── .github/workflows/        # ci.yml (test + vet) y release.yml (tags v*)
├── cmd/frtop/                # composition root: flags, cableado y arranque
├── internal/
│   ├── adapters/procfs/      # adaptador Linux sobre /proc + stub !linux
│   ├── config/               # flags, env, archivo JSON y escritura atómica
│   ├── domain/               # socket, proceso, CPU, memoria, grupos y límites
│   ├── ports/                # MonitorService y SystemService
│   └── tui/
│       ├── app/              # modelo raíz, pestañas, layout, foco y ratón
│       ├── components/       # tablas, detalles, cpupanel, mempanel y chart
│       ├── keymap/           # catálogo, parser de teclas y overrides
│       ├── styles/           # catálogo de temas y tokens Lip Gloss
│       └── textsafe/         # neutraliza controles y formato antes de renderizar
├── scripts/                  # install.sh (Linux/macOS) e install.ps1 (Windows)
├── .air.toml
├── .goreleaser.yaml
├── CHANGELOG.md
├── CONTRIBUTING.md
├── Dockerfile
├── LICENSE
├── Makefile
├── README.md
├── SECURITY.md
├── compose.yaml
├── config.example.json
├── go.mod
└── go.sum
```

`bin/` y `tmp/` son artefactos locales (binario y Air) y están en `.gitignore`.

## Requisitos

Para **usar** el binario basta Linux con `/proc` montado. No hace falta nada más:
es estático (`CGO_ENABLED=0`) y no abre conexiones de red ni escribe fuera del
archivo de configuración.

Para **desarrollar** hacen falta Docker y Docker Compose v2 o superior: todo se
compila y se prueba dentro de contenedores, sin Go en el host.

## Instalación

### Instalador (recomendado)

Linux y macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/MiguelFPP/frtop/main/scripts/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/MiguelFPP/frtop/main/scripts/install.ps1 | iex
```

El instalador detecta sistema y arquitectura, resuelve la última release (o la
versión indicada), descarga el archivo, verifica su SHA-256 contra
`checksums.txt` y deja el binario en:

| Sistema | Destino por defecto |
| :--- | :--- |
| Linux/macOS, como root | `/usr/local/bin` |
| Linux/macOS, usuario normal | `~/.local/bin` (avisa si falta en el `PATH`) |
| Windows | `%LOCALAPPDATA%\Programs\frtop` (lo añade al `PATH` de usuario); si no hay `LOCALAPPDATA`, usa `%USERPROFILE%\.frtop\bin` o el directorio temporal |

Opciones de `install.sh`:

```bash
# Versión concreta y directorio propio
curl -fsSL https://raw.githubusercontent.com/MiguelFPP/frtop/main/scripts/install.sh \
  | sh -s -- --version v0.2.0 --dir "$HOME/bin"

# Sin verificar el checksum (no recomendado)
curl -fsSL https://raw.githubusercontent.com/MiguelFPP/frtop/main/scripts/install.sh \
  | sh -s -- --no-verify
```

| Opción | Efecto |
| :--- | :--- |
| `-v`, `--version <vX.Y.Z>` | Versión a instalar; por defecto, la última release |
| `-d`, `--dir <ruta>` | Directorio de instalación; por defecto, `/usr/local/bin` como root o `~/.local/bin` |
| `--no-verify` | Omite la verificación del SHA-256 |
| `-h`, `--help` | Muestra la ayuda |

Opciones de `install.ps1`: `-Version v0.2.0`, `-Dir C:\Tools\frtop`,
`-NoVerify` y `-Help`.

- `install.sh` es POSIX `sh` y necesita `curl` o `wget`, más `tar`. Rechaza
  Windows (MINGW/MSYS/CYGWIN) y remite a `scripts/install.ps1`.
- La verificación usa `sha256sum`, `shasum` u `openssl`. Si `checksums.txt` no
  está disponible, no contiene el archivo o no hay herramienta de hash, el
  instalador avisa y continúa sin verificar.
- Ningún instalador requiere `sudo` por sí mismo: escribe en `/usr/local/bin`
  solo si ya se ejecuta como root. Si `~/.local/bin` no está en el `PATH`,
  imprime la línea `export` que hay que añadir.
- El reemplazo es por etapas (temporal + rename en Linux/macOS, copia + move en
  Windows), así que una instalación interrumpida no deja un binario a medias. En
  Linux y macOS el rename cambia el inode, de modo que actualizar con la TUI
  abierta no afecta al proceso en marcha.
- Al terminar, el instalador ejecuta `frtop --version`.

### Actualizar

El mismo comando sirve para actualizar: instala la última release en el destino
que corresponda y reemplaza el binario anterior. Para fijar una versión —por
ejemplo para volver atrás— usa `--version vX.Y.Z` (o `-Version` en Windows).

```bash
curl -fsSL https://raw.githubusercontent.com/MiguelFPP/frtop/main/scripts/install.sh | sh
```

### Descarga manual

Los artefactos que describe `.goreleaser.yaml` son `tar.gz` (zip en Windows)
para linux/darwin/windows × amd64/arm64, más un `checksums.txt` con SHA-256, y
se descargan desde la página de
[releases](https://github.com/MiguelFPP/frtop/releases). El nombre del asset
**incluye la versión**:

```bash
version=0.2.0
base="https://github.com/MiguelFPP/frtop/releases/download/v${version}"

curl -fLO "${base}/frtop_${version}_linux_amd64.tar.gz"
curl -fLO "${base}/checksums.txt"

# Verifica el SHA-256 antes de extraer
sha256sum --ignore-missing -c checksums.txt

tar -xzf "frtop_${version}_linux_amd64.tar.gz"
./frtop --version
```

El bloque de arriba compara el SHA-256 del archivo con el publicado en
`checksums.txt`; `--ignore-missing` descarta los archivos que no descargaste.
Cada archivo publicado incluye además `LICENSE`, `README.md`, `CHANGELOG.md`,
`CONTRIBUTING.md` y `SECURITY.md`, según `.goreleaser.yaml`.

### Desde el módulo

```bash
go install github.com/MiguelFPP/frtop/cmd/frtop@latest
```

Necesita Go 1.27.4 o superior. El binario resultante informa `frtop 0.2.0`
sin commit, porque `go install` no inyecta ldflags.

### Con la cadena de Docker

```bash
make build   # construye las imágenes dev y runtime
make run     # ejecuta la TUI desde la imagen de producción (perfil prod)
make host    # ejecuta la TUI con la red y los procesos del host (perfil host)
```

`make run` usa el servicio `app` (perfil `prod`): la TUI funciona, pero solo ve
el espacio de nombres del contenedor. `make host` usa el servicio `host`, con
`network_mode: host` y `pid: host`. Los dos necesitan una TTY real: son
`docker compose run`, no `up -d`. El perfil `host` corre como el usuario `app`
(uid 10001), así que sigue sin poder atribuir ni señalizar los procesos de otros
usuarios del host; para eso, ejecuta el binario en el host con root o
`CAP_SYS_PTRACE`.

### Compilación local

```bash
git clone https://github.com/MiguelFPP/frtop.git
cd frtop
go build -trimpath -o frtop ./cmd/frtop
```

Con `go build` sin ldflags, `--version` informa `frtop 0.2.0`. Para inyectar
la versión y el commit como hace GoReleaser:

```bash
go build -trimpath \
  -ldflags "-s -w -X main.version=0.2.0 -X main.commit=$(git rev-parse --short HEAD)" \
  -o frtop ./cmd/frtop
```

El desarrollo del proyecto, en cambio, no usa Go del host: ver
[Comandos](#comandos).

## Uso

```bash
./frtop                       # usuario normal: atribuye solo sus procesos
sudo ./frtop                  # root: todos los sockets con su dueño
./frtop --theme dracula
FRTOP_THEME=gruvbox-dark ./frtop
./frtop --group-by cgroup
FRTOP_GROUP_BY=name ./frtop
./frtop --list-keys
./frtop --config ~/.config/frtop/config.json
```

Flujo típico: `1` para la vista de procesos, `2` para CPU, `3` para RAM,
`4`/`5`/`6` para los puertos, `enter` para desplegar un grupo, `j`/`k` o el
ratón para moverse, `/` para filtrar, `s` para cambiar el orden y `x` o `t`
sobre el proceso que se quiera cerrar.

### Flags

| Flag | Default | Descripción |
| :--- | :--- | :--- |
| `--version` | — | Imprime `frtop 0.2.0` (en releases añade el commit) y sale con código 0 |
| `--list-themes` | — | Lista los temas y marca el default; no lee el archivo de configuración |
| `--list-keys` | — | Lista acción, scope, teclas efectivas y si son configurables o fijas (TSV) |
| `--dump-system` | — | Imprime un snapshot JSON de CPU, memoria, procesos y grupos; no lee la configuración ni arranca la TUI, pero acepta `--group-by` |
| `--config FILE` | `$XDG_CONFIG_HOME/frtop/config.json` | Archivo JSON; si se indica explícitamente debe existir |
| `--theme NAME` | `tokyonight-night` | Tema de color; un nombre fuera del catálogo es un error que lista los válidos |
| `--group-by NAME` | `exe` | Agrupación de procesos: `exe`, `name` o `cgroup`; un valor fuera de la lista es un error |
| `--init-config` | — | Escribe el archivo base en la ruta resuelta, imprime la ruta y sale |
| `--force` | — | Permite sobrescribir con `--init-config` |
| `--print-config` | — | Imprime la configuración resuelta en JSON y sale |

Variables de entorno: `FRTOP_CONFIG` (ruta del archivo), `FRTOP_THEME` (tema) y
`FRTOP_GROUP_BY` (agrupación). La precedencia es **flags > env > archivo >
defaults**.

`--help` muestra el uso. Los errores de validación se imprimen en `stderr` y el
proceso termina con código 1. `--version` y los `--list-*` no validan el archivo
de configuración ni el tema; `--init-config` no exige que el archivo exista y
gana sobre `--print-config`; `--print-config` aplica las mismas reglas de carga
que la TUI.

## Configuración

| Dato | Flag | Env | Archivo | Default |
| :--- | :--- | :--- | :--- | :--- |
| Ruta del archivo | `--config FILE` | `FRTOP_CONFIG` | — | `os.UserConfigDir()/frtop/config.json` |
| Tema | `--theme NAME` | `FRTOP_THEME` | `theme` | `tokyonight-night` |
| Agrupación | `--group-by NAME` | `FRTOP_GROUP_BY` | `group_by` | `exe` |
| Ancho de la tabla | — | — | `split_width` | `0` (automático, 62 % del ancho) |
| Detalle minimizado | — | — | `split_collapsed` | `false` |
| Atajos | — | — | `keys` | defaults del registro |

- Un archivo por defecto **ausente se ignora**; una ruta explícita
  (`--config`/`FRTOP_CONFIG`) que no exista es un error.
- El JSON es estricto: campos desconocidos, JSON inválido, datos extra tras el
  objeto, `null` en una lista de teclas o más de 1 MiB producen error en
  `stderr` (código 1).
- `split_width` negativo es un error; `0` significa automático.
- `group_by` solo acepta `exe`, `name` o `cgroup`; un valor desconocido aborta el
  arranque. Un proceso sin cgroup cae al ejecutable cuando la estrategia es
  `cgroup`.
- Las escrituras son atómicas y con permisos `0600`; un `split_width` cambiado
  conserva el tema, la agrupación y los overrides del archivo, y crea el archivo
  y sus directorios si no existían.
- No hay recarga en caliente: reinicia la TUI para aplicar los cambios.

```json
{
  "theme": "catppuccin-mocha",
  "group_by": "name",
  "split_width": 44,
  "split_collapsed": false,
  "keys": {
    "help": ["h"],
    "ports_sort": ["o"],
    "ports_kill": ["K"]
  }
}
```

El ejemplo es exactamente [`config.example.json`](config.example.json), una
plantilla versionada que no se carga automáticamente.

Sobre el bloque `keys`:

- Una acción omitida conserva su default; si la incluyes, tu array **sustituye
  la lista completa** de esa acción.
- Cada acción admite una cadena o una lista: `"ports_kill": "K"` equivale a
  `"ports_kill": ["K"]`. Una lista vacía aborta el arranque: toda acción
  necesita al menos una tecla.
- `ctrl+c`, `esc` y `enter` están reservados: los defaults pueden usarlos, un
  override no.
- `filter_apply` (`enter`) y `filter_cancel` (`esc`) no son configurables, y
  `--list-keys` las marca como fijas.
- Una tecla inválida, un conflicto dentro del mismo scope o una acción
  desconocida abortan el arranque con un mensaje que nombra la acción.

### Layout

| Acción | Cómo |
| :--- | :--- |
| Mover el borde | Arrastrar el divisor de una celda con el ratón; al soltar se guarda el ancho |
| Mover el borde sin ratón | `shift+left` / `shift+right`, dos celdas por pulsación |
| Minimizar el detalle | `f2` o el botón `[>]` de la fila de pestañas; se guarda el estado |
| Mostrar el detalle | `f2` o el botón `[<]` |

Cada panel tiene su propia cabecera y footer; la tabla y el detalle se separan
con una celda en blanco, el divisor y otra celda en blanco. El ancho de la tabla
se acota para que el detalle conserve 24 celdas de contenido y la tabla 40. Con
el detalle minimizado la tabla ocupa todo el ancho y el foco vuelve a ella. El
layout solo se persiste si hay una ruta de configuración resoluble.

Las pestañas `CPU` y `RAM` usan todo el ancho y no tienen divisor, foco de
detalle ni botón de minimizar; `tab`, `f2` y `shift+left`/`shift+right` se
ignoran allí. Al volver a una tabla se recupera el layout guardado.

### Archivo base

```bash
frtop --init-config              # escribe el archivo base y sale
frtop --init-config --force      # sobrescribe el existente
frtop --print-config             # imprime la configuración resuelta
```

`--init-config` escribe un documento válido mínimo (`theme: tokyonight-night`,
`group_by: exe`, `split_width: 0`, `split_collapsed: false`, `keys: {}`), crea
los directorios intermedios, no sobrescribe sin `--force` e imprime la ruta final
en `stdout`. `--print-config` imprime `config_path`, `theme`, `group_by`,
`split_width`, `split_collapsed` y `keys` sin arrancar la TUI.

### Configuración desde la TUI

- `,` abre un overlay read-only con el archivo cargado (o `sin archivo
  (defaults)`), el tema activo, la agrupación efectiva, el número y la lista de
  overrides, el ancho de la tabla y el estado del detalle.
- `,` o `esc` lo cierran y el ratón se ignora mientras está abierto.
- Es read-only: edita el archivo y reinicia.

### Temas

| Nombre | Descripción | Default |
| :--- | :--- | :---: |
| `tokyonight-night` | Tokyo Night | Sí |
| `catppuccin-mocha` | Catppuccin Mocha | — |
| `dracula` | Dracula | — |
| `gruvbox-dark` | Gruvbox Dark | — |

Un tema fuera del catálogo es un error que lista los nombres válidos.

## Atajos

Las tablas muestran los **defaults**: se pueden sobrescribir en `config.json` y
`--list-keys` imprime el ID de cada acción. La ayuda `?` refleja siempre las
teclas efectivas.

### Raíz

| Atajo | Acción |
| :--- | :--- |
| `1` / `2` / `3` / `4` / `5` / `6` | Pestaña `Procesos`, `CPU`, `RAM`, `Listen`, `Conn` o `Todas` |
| clic en la pestaña | El mismo cambio que las teclas; una pestaña activa no roba el foco |
| `tab` / `shift+tab` | Alternar el foco entre la tabla y el detalle (solo tablas) |
| `f2` | Minimizar o mostrar el detalle (solo tablas) |
| `shift+left` / `shift+right` | Reducir o ampliar la tabla dos celdas (solo tablas) |
| `?` | Abrir o cerrar la ayuda |
| `,` | Ver la configuración (overlay read-only) |
| `q` / `ctrl+c` | Salir |
| `esc` | Cerrar la ayuda o la configuración |

### Procesos

| Atajo | Acción |
| :--- | :--- |
| `up` / `k`, `down` / `j` | Mover el cursor |
| `pgup` / `pgdown` | Una página arriba y abajo |
| `home` / `end` | Inicio y fin de la tabla |
| `enter` / `space` | Expandir o contraer el grupo seleccionado |
| `right` | Expandir el grupo |
| `left` | Contraer el grupo |
| `s` | Cambiar el orden (`cpu` → `rss` → `nombre` → `procesos`) |
| `/` | Abrir el filtro |
| `esc` | Limpiar el filtro |
| `x` | Enviar `SIGKILL` al proceso seleccionado |
| `t` | Enviar `SIGTERM` al proceso seleccionado |
| `r` | Refrescar ahora |

Un grupo nunca envía señales: hay que expandirlo y seleccionar uno de sus
procesos.

### Tabla de puertos

| Atajo | Acción |
| :--- | :--- |
| `up` / `k`, `down` / `j` | Mover el cursor |
| `pgup` / `pgdown` | Una página arriba y abajo (alto del cuerpo de la tabla) |
| `home` / `end` | Inicio y fin de la tabla |
| `s` | Cambiar el orden (`puerto` → `rss` → `proceso` → `pid`) |
| `/` | Abrir el filtro |
| `esc` | Limpiar el filtro |
| `x` | Enviar `SIGKILL` al proceso del socket seleccionado |
| `t` | Enviar `SIGTERM` al proceso del socket seleccionado |
| `r` | Refrescar ahora |

### Detalle (foco en el panel derecho)

| Atajo | Acción |
| :--- | :--- |
| `up` / `k`, `down` / `j` | Desplazar una línea |
| `pgup` / `pgdown` | Página arriba y abajo |
| `home` / `end` | Inicio y fin del contenido |

### Filtro (mientras se edita)

| Atajo | Acción | Fija |
| :--- | :--- | :---: |
| `enter` | Aplicar el filtro y cerrar el input | Sí |
| `esc` | Cerrar y limpiar el filtro | Sí |
| cualquier otra tecla | Editar el texto (hasta 64 caracteres); `ctrl+c` sigue saliendo | — |

### Teclas fijas

| Atajo | Efecto |
| :--- | :--- |
| `ctrl+c` | Sale siempre, incluso con el filtro o un overlay abierto |
| `esc` | Cierra la ayuda/el detalle de configuración; en la tabla limpia el filtro |
| `enter` | Solo aplica el filtro |

### Ratón

| Gesto | Efecto |
| :--- | :--- |
| Clic en una fila | Selecciona la fila bajo el puntero; nunca envía señales |
| Clic en una pestaña | Cambia de pestaña |
| Clic en `[>]` / `[<]` | Minimiza o muestra el detalle de las tablas |
| Arrastrar el borde compartido | Redimensiona y guarda el ancho al soltar |
| Rueda | Desplaza el panel bajo el cursor y le da el foco (solo tablas) |

## Arquitectura

Arquitectura **hexagonal (puertos y adaptadores)** para el I/O y **Elm
Architecture (MVU)** para la TUI; `main` es el único composition root. El
adaptador `procfs` lee `/proc` y resuelve el dueño de cada socket; la UI solo
conoce `ports.MonitorService` y `ports.SystemService`. Las vistas de procesos,
CPU y memoria consumen el mismo snapshot de sistema a través de `app`;
`--dump-system` sigue disponible para diagnosticarlo. `Update`/`View` no hacen
I/O: cada lectura, señal y refresco de hilos viaja en un `tea.Cmd` con
`context.Context` que devuelve un mensaje tipado.

```mermaid
flowchart TB
  M["cmd/frtop/main.go<br/>(composition root)"] --> C[internal/config]
  M --> A["internal/tui/app<br/>(Model raíz)"]
  M -->|"inyecta el adaptador"| L["internal/adapters/procfs<br/>Service (linux)"]
  A --> T["porttable.Model"]
  A --> I["inspector.Model"]
  A --> PT["processtable.Model"]
  A --> PD["processdetail.Model"]
  A --> CP["cpupanel.Model"]
  A --> MP["mempanel.Model"]
  CP --> CH[chart]
  MP --> CH
  A --> K[keymap]
  A --> S[styles]
  T -->|"Snapshot(ctx) / Kill(ctx, ProcessRef, signal)"| P["ports.MonitorService"]
  PT -->|"SystemSnapshot(ctx)"| Y["ports.SystemService"]
  CP -->|"SystemSnapshot(ctx)"| Y
  MP -->|"SystemSnapshot(ctx)"| Y
  PD -->|"Threads(ctx, ref)"| Y
  PD -->|"Memory(ctx, ref)"| Y
  M -->|"--dump-system"| Y
  L -.->|implementa| P
  O["procfs.Service (!linux)"] -.->|implementa| P
  L -.->|implementa| Y
  O -.->|implementa| Y
```

Los detalles de implementación viven junto al código: el formato de `/proc`, los
límites y las guardas de señal están en `internal/adapters/procfs/`,
`internal/domain/limits.go` y `internal/ports/` (`MonitorService` y
`SystemService`).

## Comandos

Todo comando de Go se ejecuta dentro de Docker Compose; nunca `go`, `gofmt`,
`go test` ni `go mod` en el host. La fuente de verdad es el `Makefile`.

| Comando | Descripción |
| :--- | :--- |
| `make help` | Lista los targets disponibles (target por defecto) |
| `make dev` | TUI con hot reload (Air), requiere TTY |
| `make host` | TUI con la red y los procesos del host (perfil `host`), requiere TTY |
| `make run` | TUI desde la imagen de producción (perfil `prod`), requiere TTY |
| `make build` | Construye las imágenes Docker |
| `make test` | `go test -count=1 ./...`: solo CI y fase final |
| `make vet` | `go vet ./...`: solo CI y fase final |
| `make test-pkg PKG='./internal/<pkg>/...'` | Tests de un paquete |
| `make test-run PKG='./internal/<pkg>/...' RUN='TestNombre'` | Tests que casan con `RUN` |
| `make test-race` | Suite completa con el detector de carreras (`CGO_ENABLED=1`): solo fase final |
| `make vet-pkg PKG='./internal/<pkg>/...'` | `go vet` de un paquete |
| `make bench-pkg PKG='./internal/<pkg>/...'` | Benchmarks de un paquete (hoy no hay ninguno definido) |
| `make fuzz-pkg PKG='./internal/<pkg>/...' FUZZ='FuzzName'` | Fuzzing acotado; `FUZZTIME` por defecto `10s` |
| `make vuln` | `govulncheck` sobre el módulo, dentro del contenedor |
| `make fmt` | `go fmt ./...` en el contenedor |
| `make tidy` | `go mod tidy` en el contenedor |
| `make clean` | Borra los artefactos de Air (`tmp`, `bin`) |

`PKG` y `RUN` son obligatorios donde aplica: si faltan, el target falla con un
mensaje claro. El CI (`.github/workflows/ci.yml`) ejecuta `make test` y
`make vet` en cada push y PR a `main` y `develop`; el job se llama `test` y es
el check que bloquea el merge.

## Release

El release lo dispara un tag `v*`:

```bash
# el usuario crea el tag; .github/workflows/release.yml publica
git tag v0.2.0
git push origin v0.2.0
```

`.github/workflows/release.yml` instala Go 1.27.4 desde `go.mod` y ejecuta
GoReleaser v2.20.2 con `release --clean` sobre `.goreleaser.yaml`, usando
`GITHUB_TOKEN` con permiso `contents: write`. El resultado son los archivos
`tar.gz`/`zip`, el `checksums.txt` y la release de GitHub.

El changelog de la release se arma con los mensajes convencionales: `feat` va a
Features, `fix` a Fixes y el resto a Others, mientras que `docs:`, `test:`,
`chore`, `ci:`, `style:` y los commits de merge se filtran.

No publiques tags desde el agente: el flujo de PR y el gate de CI siguen siendo
la vía de merge, y el tag lo crea el usuario.

## Limitaciones

- **UDP sin estado real:** el kernel escribe `07` en los sockets de datagramas
  ligados; se renderizan como `listen`. `01` se renderiza como `established`.
- **UID desconocido:** cuando el `uid` del socket no se puede resolver a un
  nombre de usuario se muestra el número, y ese es también el valor que usa el
  filtro.
- **Doble pila:** `tcp` y `tcp6` son tablas distintas del kernel; un mismo
  servicio puede aparecer dos veces si escucha en ambas.
- **`TIME_WAIT` sin proceso:** el socket ya no tiene descriptor abierto, así que
  queda sin dueño (`?` en `PROCESO`).
- **Escaneo acotado:** se leen como máximo 8192 sockets, 8192 procesos y 4096
  descriptores por proceso; el snapshot marca `Truncated` cuando se alcanza un
  límite, aunque hoy ninguna vista lo muestra.
- **Sistema acotado:** 2048 hilos por proceso, 4096 grupos, 4 KiB de `cgroup` y
  de `exe`, 8 KiB de `io` y 64 KiB de `smaps_rollup`; el snapshot de sistema
  también propaga `Truncated`.
- **Vista de procesos:** la agrupación por programa es heurística
  (ejecutable/script/ruta/nombre) y los hilos del kernel se ocultan. `name` une
  procesos homónimos de usuarios distintos; `cgroup` depende de que el kernel
  exponga `/proc/<pid>/cgroup` y cae al ejecutable cuando está vacío.
- **PSS:** se calcula solo para el proceso seleccionado, una vez por snapshot;
  sumar PSS de un grupo requeriría leer `smaps_rollup` de todos sus miembros.
  Sin `CAP_SYS_PTRACE` los procesos de otros usuarios no son legibles.
- **I/O:** los contadores son acumulados y la tasa depende del intervalo entre
  snapshots; sin permiso sobre `/proc/<pid>/io` la fila muestra `—` y un grupo
  solo suma los miembros legibles.
- **Histórico en memoria:** las gráficas guardan 60 muestras de 1 s; al
  reiniciar se pierden y no hay zoom ni ventana configurable.
- **Hilos:** el porcentaje por hilo solo se refresca para el proceso
  seleccionado y depende del delta entre dos lecturas; la primera muestra no
  tiene porcentaje. Leer los hilos de un proceso grande cuesta una lectura de
  `stat` por hilo (tope de 2048).
- **Solo Linux:** el resto de sistemas compilan y muestran `sistema no
  soportado`.

## Contribuir y seguridad

- [`CONTRIBUTING.md`](CONTRIBUTING.md) — ramas, PRs, commits y comandos.
- [`SECURITY.md`](SECURITY.md) — cómo reportar en privado, riesgo de ejecutar
  como root, alcance de las señales y avisos publicados.
- [`CHANGELOG.md`](CHANGELOG.md) — historial de cambios.

## Licencia

MIT. Ver [`LICENSE`](LICENSE). Copyright (c) 2026 Miguel Perdomo.
