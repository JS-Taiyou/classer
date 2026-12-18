# AGENTS.md

Guía para trabajar en Classer, para personas y para agentes. La especificación
funcional completa está en [`docs/SPEC.md`](docs/SPEC.md); este archivo explica
cómo está construido el proyecto y qué reglas respetar al cambiarlo.

## Qué es

Classer es una app de escritorio (Wails v3) que asiste en la asignación de
horarios de profesores de una institución con varias sedes. El backend es Go y
guarda todo en PostgreSQL; la interfaz es React con shadcn/ui.

## Mapa del proyecto

```text
main.go                  Arranque: configuración, conexión, servicios, ventana.
conexion.go              Conexión activa a la BD, plazos de llamada y ErrorAPI.
app_service.go           Estado de la conexión (probar, guardar).
sedes_service.go         SedesService: lo que la interfaz puede llamar.
aulas_service.go         AulasService.
ciclos_service.go        CiclosService: ciclos (alta, edición, borrado) y exporte
                         a Excel.
profesores_service.go    ProfesoresService: profesores, su carga semanal y ficha.
materias_service.go      MateriasService: materias y sus grupos por ciclo.
configuracion_service.go ConfiguracionService: ajustes globales.
exportar_*.go            Cómo se guarda un archivo exportado, según el modo de
                         compilación: diálogo nativo (escritorio) o descarga
                         del navegador (servidor).
internal/
  domain/                Modelos (tablas), tipos de valor y validación de campos.
  scheduling/            Lógica pura de horarios: tramos, solapes, conflictos,
                         ciclos, máximo de horas, avisos de traslado y la carga
                         semanal de un profesor (resumen.go).
  store/                 Conexión, migraciones versionadas y repositorios.
  reports/               Archivos exportados: hoy, el Excel de un ciclo.
  seed/                  Datos de demostración y su comprobación.
  config/                Configuración local (DSN), fuera del repositorio.
cmd/seed/                Comando que carga los datos de demostración.
frontend/
  bindings/              GENERADO por Wails. No se edita a mano.
  src/app/               Router, estado global y marco de la aplicación.
  src/features/<area>/   Una carpeta por área funcional.
  src/components/        Componentes propios (ui/ es de shadcn).
  src/lib/api.ts         Puerto único hacia el backend.
  src/lib/texto.ts       Comparar sin acentos, dar formato a fechas y horas.
  src/lib/listas.ts      Agrupar listas y formar plurales.
  src/lib/archivos.ts    Descarga de archivos cuando no hay ventana nativa.
  src/hooks/             Hooks compartidos.
docs/SPEC.md             Especificación funcional y plan por hitos.
build/                   Assets de compilación de Wails. Generados: no editar a mano;
                         cambiar build/config.yml y correr `wails3 task common:update:build-assets`.
.agents/skills/          Skills para agentes: `shadcn` y `ui-sdk`.
```

## Comandos

| Qué | Comando |
|---|---|
| Desarrollo con recarga | `wails3 task dev` |
| Compilar el ejecutable | `wails3 task build` → `bin/classer.exe` |
| Probar sin ventana nativa | `wails3 task run:server` y abrir <http://localhost:8080> |
| Cargar datos de demostración | `go run ./cmd/seed` (con `-reemplazar` si la base ya tiene datos) |
| Tests de Go | `go test . ./cmd/... ./internal/...` |
| Revisión estática | `go vet . ./cmd/... ./internal/...` y `go vet -tags server .` |
| Formato | `gofmt -l *.go cmd internal` |
| Tipos del frontend | `cd frontend && npx tsc --noEmit` |
| Compilar el frontend | `cd frontend && npm run build` |
| Regenerar bindings | `wails3 task common:generate:bindings` |

`go build ./...` y `go vet ./...` fallan sin querer: incluyen `build/ios`, un
paquete de Wails que solo compila en macOS. Usa siempre `. ./cmd/... ./internal/...`.

El paquete `main` tiene dos archivos con el mismo nombre de función y distinto
tag (`exportar_escritorio.go`, `!server`; `exportar_servidor.go`, `server`).
Revisa los dos modos: `go vet .` y `go vet -tags server .`.

`frontend/dist` debe existir antes de compilar Go (`main.go` lo incrusta). Si
falla el embed, corre antes `cd frontend && npm run build`.

`wails3 task run:server` no propagó una variable de entorno definida en la
misma línea (por ejemplo `CLASSER_DB_DSN=... wails3 task run:server`): la app
arrancó con la configuración del archivo. Para probar con otro DSN, compila con
`wails3 task build:server` y lanza el binario directo: `./bin/classer-server.exe`.

Si Classer está abierto, Windows bloquea `bin/classer.exe` y `wails3 task build`
falla al escribirlo. Sin cerrar la app del usuario:
`wails3 task build APP_NAME=classer-prueba` compila el ejecutable con otro nombre.

### Tests

- Los de `internal/scheduling`, `internal/domain`, `internal/reports` y
  `internal/seed` son puros y siempre corren.
- Los de `internal/store` son de integración. Necesitan una base desechable
  indicada en `CLASSER_TEST_DSN` o en `database.dsnPruebas` del archivo de
  configuración local. El nombre de la base **debe terminar en `test`**: los
  tests borran todas las tablas. Sin esa base, se omiten.
- `internal/seed` comprueba los datos de demostración con las mismas funciones
  de `scheduling` que usará la aplicación. Si cambias una regla y ese test
  falla, arregla el seed; no lo relajes.

## Cómo viaja una llamada

```text
componente React → src/lib/api.ts → frontend/bindings (generado)
  → *Service (paquete main) → store → PostgreSQL
```

1. Un método exportado de un `*Service` queda expuesto a la interfaz. Wails
   genera `frontend/bindings/github.com/JS-Taiyou/classer/<servicio>.ts`.
2. El servicio es una capa fina: pide la tienda a `conexion`, valida con
   `domain`, delega en `store` y traduce el error con `errorAPI`.
3. El frontend importa **solo** desde `@/lib/api`, nunca directo de `bindings/`.

## Errores

Los servicios devuelven `*ErrorAPI`, cuyo mensaje es JSON:
`{"tipo": "...", "mensaje": "...", "errores": [...], "uso": {...}}`.

| `tipo` | Cuándo | Qué trae |
|---|---|---|
| `validacion` | Un campo no pasa | `errores` por campo |
| `enUso` | Se borra algo referenciado | `uso` con conteos |
| `duplicado` | Valor único repetido | — |
| `noEncontrado` | La fila no existe | — |
| `sinConexion` | No hay BD o no responde | — |
| `interno` | Cualquier otro caso | el mensaje original |

En el frontend, `aErrorApi(e)` lo interpreta. Un error que llega como `interno`
significa que alguien devolvió un `error` sin pasar por `errorAPI`.

## Convenciones

### Idioma

- **Español en el dominio**: tablas, columnas, tipos, campos, nombres de
  métodos de servicio y mensajes para el usuario (`Sede`, `FechaInicio`,
  `SedesService.Listar`).
- **Inglés en lo técnico**: `store`, `config`, `router`, `hooks`, `createdAt`.

### Para añadir una rebanada (por ejemplo, Grupos)

Profesores es la referencia completa de estos pasos: `profesores_service.go`,
`internal/store/profesores.go` y `src/features/profesores/`.

1. Modelo en `internal/domain/modelos.go`, con `TableName()`, `Normalizar()`
   y `Validar()`. Añádelo a `Modelos()`.
2. Si hace falta, una **migración nueva** al final de `migraciones`.
3. Repositorio en `internal/store/<entidad>.go`, con tests en `<entidad>_test.go`.
   Borrado: primero cuenta dependencias (`Dependencias<Entidad>`) y, si hay,
   devuelve `ErrorEnUso`; la interfaz lo explica en el diálogo de confirmación.
4. Servicio en `<entidad>_service.go` y registro en `main.go`. Lo que se puede
   editar entra como `<Entidad>Entrada` y se convierte con `a<Entidad>()`.
5. Regenera bindings y re-exporta en `src/lib/api.ts`.
6. Página en `src/features/<entidad>/` y ruta en `src/app/router.tsx`.

En el frontend, cada entidad sigue el mismo patrón de tres piezas:

- `<Entidad>Page.tsx`: lista con `Buscador`, alta y borrado. Filtra en memoria con
  `coincide()` sobre los mismos campos que busca el backend.
- `<Entidad>FormDialog.tsx`: alta y edición. Valida en el cliente lo que ya se
  sabe (obligatorios) y pinta lo que devuelva el backend con `erroresPorCampo`.
- `<Entidad>DetailPage.tsx`: la ficha, cargada con `useCarga`. Si lo que se
  borró es la propia ficha, vuelve a la lista con `navigate`.

Si varias fichas muestran grupos, reutiliza `src/components/ListaGrupos.tsx`
(`mostrarSede`, `mostrarProfesor`).

### Base de datos: portabilidad

El código debe funcionar igual en PostgreSQL y en SQLite, aunque hoy solo se
conecta a PostgreSQL. Para eso:

- Nada de SQL de un solo dialecto. Usa el API de GORM (`AutoMigrate`,
  `Migrator()`) y construcciones ANSI.
- Fechas: `domain.Date` (texto `AAAA-MM-DD`). Horas: minutos desde medianoche.
- Búsquedas: `condicionDeBusqueda()` y `terminoDeBusqueda()` de `internal/store`.
- Orden por nombre: en Go con `domain.Ordenar()`, no con `ORDER BY` (el
  collation cambia por servidor). Por fecha sí vale `ORDER BY`: las fechas son
  texto ISO y ordenan igual en cualquier dialecto.
- Unicidad sin distinguir mayúsculas: se revisa en la aplicación; el índice
  único de la base es la última línea de defensa. Otra forma de lograrlo es
  normalizar antes de guardar: el RFC va en mayúsculas, el correo y el color de
  la materia en minúsculas.
- Una lista corta que no se busca (los teléfonos) se guarda en una columna de
  texto con `gorm:"serializer:json"`. Así viaja en la misma consulta y no hace
  falta otra tabla.
- Los ajustes globales son **una fila** en `configuracion`. Léela con
  `st.Configuracion(ctx)` y no asumas sus valores por defecto en el código.
- Migraciones: se **añaden** al final, nunca se editan las ya aplicadas.

### Base de datos: remota

En producción la base está en Neon, en la nube.

- Evita consultas dentro de bucles (N+1). La latencia de red se nota.
- Toda llamada de la interfaz tiene un plazo (`tiempoDeLlamada` en
  `conexion.go`).
- La conexión usa el protocolo simple de pgx, para funcionar por el pooler de
  Neon. No lo quites sin comprobarlo contra el pooler.
- Mantén el SQL compatible con la versión de Postgres de Neon, no solo con la
  local.

### Interfaz

- **shadcn/ui con base `ui-sdk`.** Antes de tocar componentes lee
  `.agents/skills/shadcn/SKILL.md`; para construir uno a medida,
  `.agents/skills/ui-sdk/SKILL.md`. Las firmas reales están en los `.d.ts` de
  `node_modules/@ui-sdk/react/dist` (las del toast, en `@ui-sdk/core/dist`).
- Los componentes de `src/components/ui/` son de shadcn: se añaden y actualizan
  con su CLI, no se reescriben a mano.
- Diferencias con el shadcn clásico (Radix), que ya costaron un susto:
  - En vez de `asChild` se usa `render={<Componente />}`.
  - `onValueChange` de `Tabs`, `Select` y `RadioGroup` puede devolver `null`.
  - `onCheckedChange` de `Checkbox` devuelve `boolean | "indeterminate"`.
  - `DropdownMenuLabel` y `SelectLabel` **deben** ir dentro de su
    `*Group`; si no, la aplicación se rompe al abrir el menú.
  - Un control deshabilitado dentro de un tooltip va envuelto en un `span`
    (ver `src/components/ProximoHito.tsx`).
- Rutas con hash (`createHashRouter`): la interfaz se sirve desde el esquema
  propio de la ventana.
- Los campos de fecha son `<Input type="date">`, cuyo valor ya es `AAAA-MM-DD`,
  el formato del backend. No hay que convertir.
- Lo que calcula el backend (estado de un ciclo, ciclo por defecto, horas de un
  profesor, fecha de fin propuesta) no se vuelve a calcular en TypeScript:
  después de guardar se vuelve a pedir la lista con `recargar()`.
- El gestor de paquetes es npm, que es el valor por defecto del Taskfile.

### Exportar archivos

- El contenido se genera en `internal/reports`, que es puro: recibe los datos
  consultados y devuelve bytes. Tiene test que **reabre el archivo** y lee lo
  que escribiría Excel.
- El servicio llama `guardarExportacion(nombre, bytes)`. En el escritorio abre
  el diálogo del sistema y escribe el archivo; en modo servidor devuelve el
  contenido en base64 y el navegador lo descarga (`src/lib/archivos.ts`).
- Un `Uint8Array` para `new Blob` debe ser `Uint8Array<ArrayBuffer>` o TypeScript
  lo rechaza: crea el búfer con `new ArrayBuffer(n)`.

## Estado del proyecto

Hecho: andamiaje completo, esquema migrado, lógica de horarios con tests, la
primera rebanada (Sedes y Aulas) con pantalla de conexión, la configuración
global, la lista de ciclos con exporte a Excel, el seed de demostración y el
hito H1 (Profesores, Materias y Ciclos con alta, edición, búsqueda y borrado;
ficha del profesor con sus horas por semana y sus grupos; ficha de la materia
con sus grupos por sede).

Pendiente, en orden: abrir grupo con el editor de horario y la detección de
conflictos (donde se conectan el máximo de horas y el aviso de traslado, cuya
lógica ya existe), calendarios, búsqueda avanzada. El detalle y los criterios
de aceptación de cada hito están en `docs/SPEC.md`.

## Entorno de desarrollo verificado

Windows 11, Go 1.27.4, Node 26, npm 11, Wails v3.1.0, PostgreSQL 18 local.
El usuario final usa macOS; ver "Despliegue" en `docs/SPEC.md`.
