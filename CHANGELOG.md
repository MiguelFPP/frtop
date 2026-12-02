# Changelog

Todos los cambios relevantes de este proyecto se documentan en este archivo.

El formato sigue [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) y el
proyecto usa [Versionado Semántico](https://semver.org/spec/v2.0.0.html).

## [0.2.0] - 2026-12-02

### Added

- PSS por proceso (F04): el detalle lee `/proc/<pid>/smaps_rollup` del proceso
  seleccionado y muestra PSS, memoria privada (USS), compartida y swap.
- I/O por proceso (F04): contadores de `/proc/<pid>/io`, tasa de lectura y
  escritura por delta entre snapshots, columna `I/O/s` en la tabla y desglose en
  el detalle del grupo y del proceso.
- Agrupación configurable (F04): `--group-by`, `FRTOP_GROUP_BY` y la clave
  `group_by` del archivo eligen `exe` (default), `name` o `cgroup`; las
  estrategias distintas de `exe` se reflejan en el detalle del grupo.
- Módulo CPU (F03): pestaña `2 CPU` a pantalla completa con uso global, desglose
  user/sys/iowait/idle, load average, tareas, histórico braille de 60 s,
  sparkline por núcleo y top de programas por CPU.
- Módulo de memoria (F03): pestaña `3 RAM` con usada/disponible, caché, buffers,
  swap, histórico de 60 s, barra de composición y top de programas por RSS/swap.
- Porcentaje de CPU por hilo en el detalle del proceso, calculado con el delta de
  ticks entre snapshots y refrescado solo para el proceso seleccionado.
- Atajos `1`–`6` para `Procesos`, `CPU`, `RAM`, `Listen`, `Conn` y `Todas`.
- Vista de procesos agrupados por programa (F02): pestaña `1 Procesos` por
  defecto, grupos colapsados, expansión del árbol del padre, detalle del grupo o
  del proceso, hilos bajo demanda, cabecera de CPU/RAM, orden, filtro y señales
  solo sobre un proceso seleccionado.
- Núcleo de datos del sistema (F01): CPU global y por núcleo, memoria, todos los
  procesos, hilos bajo demanda y agrupación por programa (ejecutable, intérprete,
  ruta o nombre).
- `--dump-system` para volcar el snapshot del sistema en JSON sin arrancar la TUI.

## [Unreleased]

## [0.1.0] - 2026-12-02

Base inicial de `frtop`, derivada de `tui-port` v0.2.0.

### Added

- Estructura hexagonal (puertos y adaptadores) con Elm Architecture para la TUI:
  `internal/domain`, `internal/ports`, `internal/adapters/procfs`,
  `internal/config` e `internal/tui`, con `cmd/frtop` como único composition
  root.
- Tabla de puertos con una fila por socket del kernel (`PROTO`, `ENDPOINT`,
  `ESTADO`, `PROCESO`, `RSS`), pestañas `Listen`/`Conectadas`/`Todas`, orden
  estable, filtro en vivo y detalle del socket y del proceso con todos sus
  puertos.
- Señales `SIGKILL`/`SIGTERM` con guardas de PID y verificación de identidad por
  `starttime`, más saneamiento de controles C0/C1, formato Unicode, bidi y
  separadores de línea antes de renderizar.
- Adaptador Linux sobre `/proc`: lectura acotada de `net/{tcp,tcp6,udp,udp6}`,
  decodificación little-endian de IPv4/IPv6, resolución del dueño por los enlaces
  `socket:[inode]` de `/proc/<pid>/fd`, metadatos de proceso y caché
  UID→usuario. Stub para el resto de sistemas que devuelve
  `domain.ErrUnsupported`.
- Configuración JSON estricta (`theme`, `split_width`, `split_collapsed`, `keys`)
  con precedencia flags > env > archivo > defaults, escritura atómica con
  permisos `0600` y límite de 1 MiB.
- Chrome de tres filas, paneles planos con divisor de una celda, ratón
  (selección, pestañas, rueda, arrastre del splitter), overlays de ayuda y
  configuración, toasts flotantes y cuatro temas: Tokyo Night, Catppuccin Mocha,
  Dracula y Gruvbox Dark.
- Entorno dockerizado con `dev` (Air y hot reload), `host` (red y PID del host) y
  `app` (perfil `prod`), más `Makefile` con targets de build, ejecución, test,
  vet, benchmarks, fuzzing, formato y dependencias.
- CI en GitHub Actions (`make test`, `make vet` y `make vuln`) y release con
  GoReleaser para linux/darwin/windows × amd64/arm64 al empujar un tag `v*`.
- Instaladores `scripts/install.sh` (Linux/macOS) e `install.ps1` (Windows) con
  detección de plataforma, resolución de la última release y verificación
  SHA-256 contra `checksums.txt`.
- 182 tests y 7 fuzz tests sobre parsers de `/proc`, configuración, saneamiento y
  el flujo MVU, con fixtures en `t.TempDir()` y monitor falso para la UI.

[Unreleased]: https://github.com/MiguelFPP/frtop/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/MiguelFPP/frtop/releases/tag/v0.2.0
[0.1.0]: https://github.com/MiguelFPP/frtop/releases/tag/v0.1.0
