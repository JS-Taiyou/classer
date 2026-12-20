# AGENTS.md

Guía para trabajar en Classer, para personas y para agentes. La especificación
funcional completa está en [`docs/SPEC.md`](docs/SPEC.md); este archivo explica
cómo está construido el proyecto y qué reglas respetar al cambiarlo.

El README está en español (`README.md`) y en inglés (`README.en.md`), con las
capturas en `docs/img/`: lo que cambie en uno va en los dos.

## Qué es

Classer es una app de escritorio (Wails v3) que asiste en la asignación de
horarios de profesores de una institución con varias sedes. El backend es Go y
guarda todo en PostgreSQL; la interfaz es React con shadcn/ui.

## Mapa del proyecto

```text
main.go                  Arranque: configuración, conexión, servicios, ventana y
                         cómo viaja el detalle de un error (MarshalError).
conexion.go              Conexión activa a la BD, plazos de llamada y ErrorAPI.
app_service.go           Estado de la conexión (probar, guardar).
sedes_service.go         SedesService: lo que la interfaz puede llamar.
aulas_service.go         AulasService.
ciclos_service.go        CiclosService: ciclos (alta, edición, borrado) y exporte
                         a Excel.
profesores_service.go    ProfesoresService: profesores, su carga semanal y ficha.
disponibilidad_service.go La disponibilidad del profesor: lo que se captura
                         (DisponibilidadEntrada), leerla y guardarla.
materias_service.go      MateriasService: materias y sus grupos por ciclo.
grupos_service.go         GruposService: grupos y horario (revisión en vivo,
                          guardar, borrar) y nombre sugerido.
calendarios_service.go    CalendariosService: la semana de un ciclo, con
                          filtros y las clases en colisión marcadas.
busqueda_service.go       BusquedaService: la búsqueda avanzada.
configuracion_service.go ConfiguracionService: ajustes globales.
tema_service.go          TemaService: el tema de la interfaz (claro, oscuro o el
                         del sistema), guardado en la configuración local, y
                         cómo lo toma la ventana nativa al crearse.
tema_barra_*.go          Cambio en caliente de la barra de título nativa, que
                         Wails 3.1 no expone: directo a DWM en Windows y a
                         AppKit en macOS (con cgo, apariencia_darwin_*.go).
exportar_*.go            Cómo se guarda un archivo exportado, según el modo de
                         compilación: diálogo nativo (escritorio) o descarga
                         del navegador (servidor).
modo_*.go                Si esta compilación es el modo servidor (true) o la
                         de escritorio (false).
api.go                   La API local en JSON: cómo se monta sobre el servidor
                         de archivos, que solo acepte la propia máquina, cómo
                         se lee el cuerpo y cómo se escriben las respuestas y
                         los errores.
api_rutas.go             La tabla de operaciones de la API: de ella salen a la
                         vez las rutas y el índice de GET /api/v1.
internal/
  domain/                Modelos (tablas), tipos de valor y validación de campos.
  scheduling/            Lógica pura de horarios: tramos, solapes, conflictos,
                         ciclos, máximo de horas, avisos de traslado y la carga
                         semanal de un profesor (resumen.go); la revisión
                         completa de un horario (revision.go), las colisiones
                         ya guardadas (colisiones.go), lo que dibuja el
                         calendario semanal (calendario.go), la búsqueda
                         avanzada (busqueda.go) y la disponibilidad de un
                         profesor, por sede (disponibilidad.go).
  store/                 Conexión, migraciones versionadas y repositorios.
    storetest/           Reparto de la base de pruebas entre paquetes de test.
  reports/               Archivos exportados: hoy, el Excel de un ciclo.
  seed/                  Datos de demostración y su comprobación.
  config/                Configuración local (DSN y tema), fuera del repositorio.
                         Se guarda en un archivo aparte y se reemplaza.
cmd/seed/                Comando que carga los datos de demostración.
cmd/vaciar/              Comando que deja la base sin datos, con el esquema y
                         los ajustes globales intactos. Pide confirmar.
frontend/
  bindings/              GENERADO por Wails. No se edita a mano.
  src/app/               Router, estado global, tema y marco de la aplicación.
  src/features/<area>/   Una carpeta por área funcional.
  src/components/        Componentes propios (ui/ es de shadcn).
    horario/             Editor de horario, sus avisos y la vista previa semanal.
    calendario/          El calendario semanal (CalendarioSemanal), su leyenda y
                         el selector de ciclo.
  src/lib/api.ts         Puerto único hacia el backend.
  src/lib/horario.ts     Estado del editor de horario y sus cambios (puro).
  src/lib/disponibilidad.ts Las franjas de disponibilidad tal como se capturan,
                         su revisión y cómo se nombran (puro).
  src/lib/calendario.ts  Cómo se acomoda y se pinta una semana (puro): reparto
                         de las clases que se pisan, rango de horas, colores,
                         textos y la dirección del calendario con sus filtros.
  src/lib/busqueda.ts    Qué filtros aplican a cada tipo de resultado y cómo se
                         arma el criterio que viaja al backend (puro).
  src/lib/colisiones.ts  Agrupar y nombrar las colisiones sin resolver.
  src/lib/eventos.ts     Aviso de que cambió un horario, para refrescar el aviso.
  src/lib/texto.ts       Comparar sin acentos, dar formato a fechas y horas.
  src/lib/listas.ts      Agrupar listas y formar plurales.
  src/lib/archivos.ts    Descarga de archivos cuando no hay ventana nativa.
  src/lib/tema.ts        Resolver el tema elegido (puro), aplicarlo a la página y
                         la copia para pintar sin esperar.
  src/hooks/             Hooks compartidos.
docs/SPEC.md             Especificación funcional y plan por hitos.
docs/API.md              Referencia de la API local, con recetas de curl y el
                         detalle de los campos.
build/                   Empaquetado de Wails. Los assets (iconos, Info.plist,
                         wails_tools.nsh, info.json, manifiesto) son generados: no
                         editar a mano; cambiar build/config.yml y correr
                         `wails3 task common:update:build-assets`. Sí se editan el
                         script del instalador (`windows/nsis/project.nsi`), los
                         Taskfile y `linux/nfpm/nfpm.yaml`. Ver «Instaladores».
.agents/skills/          Skills para agentes: `shadcn` y `ui-sdk`, y
                         `classer-api`, para operar Classer por su API.
```

## Comandos

| Qué | Comando |
|---|---|
| Desarrollo con recarga | `wails3 task dev` |
| Compilar el ejecutable | `wails3 task build` → `bin/classer.exe` |
| Instalador de Windows | `wails3 task package` → `bin/classer-amd64-installer.exe` |
| Probar sin ventana nativa | `wails3 task run:server` y abrir <http://localhost:8080>. Ahí está también la API local, en <http://localhost:8080/api/v1> |
| Cargar datos de demostración | `go run ./cmd/seed` (con `-reemplazar` si la base ya tiene datos) |
| Vaciar la base de datos | `go run ./cmd/vaciar` (pide confirmar; con `-si` no pregunta). Nunca contra la base real sin pedírselo al usuario |
| Tests de Go | `go test . ./cmd/... ./internal/...` |
| Revisión estática | `go vet . ./cmd/... ./internal/...` y `go vet -tags server .` |
| Más análisis | `go run honnef.co/go/tools/cmd/staticcheck@latest . ./cmd/... ./internal/...` |
| Idiomas modernos | `go run golang.org/x/tools/go/analysis/passes/modernize/cmd/modernize@latest . ./cmd/... ./internal/...` y `go fix -diff . ./cmd/... ./internal/...` |
| Formato | `gofmt -l *.go cmd internal` |
| Tipos del frontend | `cd frontend && npx tsc --noEmit` |
| Compilar el frontend | `cd frontend && npm run build` |
| Regenerar bindings | `wails3 task common:generate:bindings` |

Para correr los tests con la base de pruebas desde Git Bash, sin escribir el
DSN en ningún archivo del repositorio:

```sh
export CLASSER_TEST_DSN=$(python -c "import json,os;print(json.load(open(os.path.expandvars(r'%APPDATA%\classer\config.json')))['database']['dsnPruebas'])")
go test . ./cmd/... ./internal/...
```

`go build ./...` y `go vet ./...` fallan sin querer: incluyen `build/ios`, un
paquete de Wails que solo compila en macOS. Usa siempre `. ./cmd/... ./internal/...`.

Los cuatro análisis (vet, staticcheck, modernize y `go fix -diff`) deben
salir limpios antes de entregar. `go fix` sin `-diff` aplica los modernizadores.
No corras ninguno sobre `./...`: incluye `build/`, que es de Wails.

El paquete `main` tiene dos pares de archivos con el mismo nombre y distinto
tag: `exportar_escritorio.go` (`!server`) y `exportar_servidor.go`
(`server`) definen `guardarExportacion`; `modo_escritorio.go` y
`modo_servidor.go` definen `modoServidor`. Revisa los dos modos: `go vet .` y
`go vet -tags server .`.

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
- Varios paquetes comparten **la misma** base de pruebas y los tests borran sus
  tablas. Todo test que la use reserva primero con `storetest.Reservar(t, dsn)`
  (o `tiendaDePrueba(t)`, que ya lo hace): es un candado de PostgreSQL que hace
  esperar a un paquete hasta que el anterior terminó. Sin él, `go test` con
  varios paquetes a la vez se pisan entre sí.
- Los métodos de servicio reciben un `context.Context` el primero: en los tests
  pásales `t.Context()`.
- Los tests de los servicios (paquete `main`) parten de
  `nuevaTiendaDeServicio(t)`: carga el seed en la base de pruebas y **deja los
  ajustes globales por defecto**. Los ajustes no son parte del seed y quedan
  como los dejó la última ejecución: sin ese reinicio, un máximo de horas
  cambiado en otra prueba rompe las que cuentan con el valor por defecto.
  `grupos_service_test.go` recorre los criterios de aceptación de H2 contra
  `GruposService`; `calendarios_service_test.go`, los de H3, y crea las
  colisiones como lo haría el usuario: adelantando un ciclo con
  `AceptarColisiones`. Los de H5 están en `disponibilidad_service_test.go`: los
  grupos con un profesor que tiene disponibilidad, y capturarla y borrarla.
  Ayudantes de esos tests, en `grupos_service_test.go`: `tipoDeError`,
  `cuantosGrupos` y `grupoEnLinea`.
- Varios profesores del seed tienen disponibilidad capturada a propósito
  (§7.2 del spec). Una prueba de horario que necesite un profesor sin
  restricciones usa a Bruno o a Felipe; una que necesite otra sede u otro
  horario para Ana o Carolina, primero cambia su disponibilidad o elige a
  quien sí pueda.
- Los de la API (`api_test.go`) parten de `apiDePrueba(t)`: monta la API como
  la sirve el modo servidor y pide con `pedir`, desde `127.0.0.1` y con
  `Host: localhost`. Corren sin el tag `server` porque `conAPI` no depende de
  él; solo lo usa `main.go` para decidir si la monta.

## Cómo viaja una llamada

```text
componente React → src/lib/api.ts → frontend/bindings (generado)
  → *Service (paquete main) → store → PostgreSQL

script o agente → HTTP /api/v1 (solo en modo servidor) → *Service → …
```

1. Un método exportado de un `*Service` queda expuesto a la interfaz. Wails
   genera `frontend/bindings/github.com/JS-Taiyou/classer/<servicio>.ts`.
2. El servicio es una capa fina: pide la tienda a `conexion`, valida con
   `domain`, delega en `store` y traduce el error con `errorAPI`.
3. Todo método de servicio que toca la base recibe `ctx context.Context` el
   primero. Wails lo inyecta y no aparece en los bindings. Con
   `contextoDeLlamada(ctx)` se le pone el plazo de la llamada y **solo con ese
   contexto** se consulta la base: si la interfaz cancela la llamada, se
   cancela la consulta.
4. El frontend importa **solo** desde `@/lib/api`, nunca directo de `bindings/`.
5. La API local llama a esos mismos servicios (ver «API local»). Lo que puede
   hacer la interfaz y no la API es una laguna: si hace falta en las dos,
   añádela a la tabla de operaciones.

## Errores

Los servicios devuelven `*ErrorAPI`. `Error()` es el mensaje que se lee; el
detalle viaja aparte: `main.go` registra `MarshalError: marshalingDeError`, que
es lo que Wails deja en la propiedad `cause` de la excepción en JavaScript.
Así, la excepción trae `message` legible y `cause` con
`{"tipo": "...", "mensaje": "...", "errores": [...], "uso": {...}, "revision": {...}}`.
No metas JSON en `Error()`: es lo que se registra y lo que envuelve `%w`.

| `tipo` | Cuándo | Qué trae |
|---|---|---|
| `validacion` | Un campo no pasa. También un grupo que no cabe en la disponibilidad del profesor: la sede no es de las suyas (`profesorId`) o una clase cae fuera (`bloques.N.diaSemana` o `bloques.N.inicioMin`) | `errores` por campo |
| `referenciaInvalida` | Se referencia una fila que no existe, o que no es del lugar esperado (un aula de otra sede) | — |
| `enUso` | Se borra algo referenciado | `uso` con conteos |
| `duplicado` | Valor único repetido | — |
| `noEncontrado` | La fila no existe | — |
| `sinConexion` | No hay BD o no responde | — |
| `conflicto` | Un horario no se puede guardar: pisa una clase del profesor (o dos del propio grupo) o deja al profesor por encima de su máximo. También una disponibilidad que dejaría a un grupo de un ciclo sin terminar fuera de ella | `revision` completa; en el segundo caso, un error por grupo en `errores`, todos con campo `franjas` |
| `confirmacion` | Hay clases en sedes distintas muy seguidas y falta confirmar | `revision`, con los traslados |
| `colisiones` | Las fechas nuevas de un ciclo dejan clases del mismo profesor pisándose y falta la aceptación del usuario | `colisiones` (ver abajo) |
| `peticion` | Solo lo produce la API: la petición está mal formada | — |
| `interno` | Cualquier otro caso | el mensaje original |

`revision` es el mismo `scheduling.Revision` que devuelve `GruposService.Revisar`
en vivo; la interfaz lo pinta igual en los dos casos.

`colisiones` son `scheduling.Colision`: cada choque trae al profesor, el día y
el tramo, y las clases que compiten (grupo, materia, sede, ciclo).

En el frontend, `aErrorApi(e)` lee `cause`. Lo que no trae `cause` (un fallo de
la red o de la propia llamada) sale como `interno`. Un error de servicio que
llega como `interno` significa que alguien devolvió un `error` sin pasar por
`errorAPI`.

## API local

Una API HTTP en JSON con todo lo que hace la interfaz, para operar Classer
desde scripts y agentes. La referencia, con recetas de `curl`, está en
[`docs/API.md`](docs/API.md), y `.agents/skills/classer-api/SKILL.md` es lo que
debe leer un agente antes de usarla.

- **Solo existe en el modo servidor.** `manejadorDeActivos` (`main.go`) envuelve
  el servidor de archivos con `api.conAPI` únicamente si `modoServidor`. La
  aplicación de escritorio no la tiene.
- **Una tabla manda.** `operaciones()` (`api_rutas.go`) lista las operaciones
  en el orden del índice; de ella salen a la vez las rutas del `ServeMux` y
  `GET /api/v1`. Para añadir una, añade una fila con un armador (`consulta`,
  `alta`, `cambio`, `baja` o `conCuerpo`) y documéntala en `docs/API.md`.
- **Llama a los mismos servicios que la interfaz**, sin lógica propia: lo que
  la API valida es la petición (parámetros y cuerpo), y lo demás lo decide el
  servicio. Un método de servicio nuevo para la API (`CiclosService.Obtener`,
  `AppService.VaciarDatos`) también sale en los bindings.
- **Solo la propia máquina.** `soloLocal` exige dirección de bucle invertido
  **y** un nombre de anfitrión local (`localhost`, `127.0.0.1`, `::1`,
  `*.localhost`). Lo segundo es lo que detiene a una página de otro sitio: sin
  contraseñas, la API vive de que nadie más pueda pedirla. No lo relajes.
- **El cuerpo es JSON y nada más.** `leerCuerpo` rechaza lo que no es
  `application/json` (415) y, con `DisallowUnknownFields`, los campos que no
  existen (400, nombrando el campo): para un script, un nombre mal escrito
  debe fallar y no pasarse por alto.
- **Las respuestas son uniformes.** `escribirJSON` pasa todo por `sinNulos`:
  una lista sin elementos sale como `[]` y las horas, en UTC. Un error sale
  como `{"error": …}` con el estado de `estadoHTTPDe`; los 404 y 405 que pone
  el enrutador en texto plano los vuelve a responder en JSON `conEstado`.
- **Excel** se responde con el archivo: `enviarXLSX` decodifica el base64 que
  entrega `guardarExportacion` en el modo servidor.
- `POST /datos/vaciar` borra toda la base y exige la palabra `borrar` en el
  cuerpo. No lo llames contra la base real sin pedírselo al usuario.
- Para probarla sin tocar los datos del usuario: `wails3 task build:server` y
  lanzar `bin/classer-server.exe` con `CLASSER_DB_DSN` en la base de pruebas y
  `APPDATA` en una carpeta temporal.

## Convenciones

### Idioma

- **Español en el dominio**: tablas, columnas, tipos, campos, nombres de
  métodos de servicio y mensajes para el usuario (`Sede`, `FechaInicio`,
  `SedesService.Listar`).
- **Inglés en lo técnico**: `store`, `config`, `router`, `hooks`, `createdAt`.

### Go: versión y estilo

- `go.mod` exige **Go 1.27**. UUID con el paquete estándar `uuid`
  (`uuid.NewV7()`), sin dependencia externa.
- Errores tipados con `errors.AsType[T](err)`, no con `errors.As` y una
  variable aparte.
- Puntero a un valor: `new(valor)`. Clave de un campo incrustado en un literal:
  `domain.Ciclo{ID: "…"}`, no `domain.Ciclo{Modelo: domain.Modelo{ID: "…"}}`.
- Rangos: `for range n`, `slices.Values`, `slices.Contains`, `min` y `max`.
- Orden de listas en Go (ver «Base de datos: portabilidad»): una clave,
  `domain.Ordenar`; varias, un solo `slices.SortStableFunc` con `cmp.Or`.
- Una lista que viaja a la interfaz nace vacía y no nula (`[]T{}`): los
  bindings la tipan como `T[] | null`, pero el frontend no debería tener que
  pensar en `null` por una lista simplemente vacía. Los parches «si es nil,
  hazla vacía» van en la función que la produce, no en cada llamador. Por la
  API no hace falta ninguno: `sinNulos` las convierte todas al responder.

### Para añadir una rebanada (por ejemplo, Grupos)

Profesores es la referencia completa de estos pasos: `profesores_service.go`,
`internal/store/profesores.go` y `src/features/profesores/`.

1. Modelo en `internal/domain/modelos.go`, con `TableName()`, `Normalizar()`
   y `Validar()`. Añádelo a `Modelos()`.
2. Si hace falta, una **migración nueva** al final de `migraciones`.
3. Repositorio en `internal/store/<entidad>.go`, con tests en `<entidad>_test.go`.
   Borrado: `eliminarSiLibre` cuenta las dependencias (`Dependencias<Entidad>`,
   con `filasQueApuntanA`) y, si hay, devuelve `ErrorEnUso`; la interfaz lo
   explica en el diálogo de confirmación. Si otra fila empieza a usarla entre
   el conteo y el borrado, la clave foránea lo impide y el error vuelve a
   explicar qué la usa.
4. Servicio en `<entidad>_service.go` y registro en `main.go`. Lo que se puede
   editar entra como `<Entidad>Entrada` y se convierte con `a<Entidad>()`. El
   método recibe `ctx context.Context` el primero y llama a la base con
   `contextoDeLlamada(ctx)`.
5. Regenera bindings y re-exporta en `src/lib/api.ts`.
6. Página en `src/features/<entidad>/` y ruta en `src/app/router.tsx`, con
   `pagina()`.
7. Si debe salir por la API local, añade la fila a `operaciones()`
   (`api_rutas.go`) y documenta la operación en `docs/API.md`.

En el frontend, cada entidad sigue el mismo patrón de tres piezas:

- `<Entidad>Page.tsx`: lista con `Buscador`, alta y borrado. Filtra en memoria con
  `coincide()` sobre los mismos campos que busca el backend.
- `<Entidad>FormDialog.tsx`: alta y edición. Valida en el cliente lo que ya se
  sabe (obligatorios) y pinta lo que devuelva el backend con `erroresPorCampo`.
- `<Entidad>DetailPage.tsx`: la ficha, cargada con `useCarga`. Si lo que se
  borró es la propia ficha, vuelve a la lista con `navigate`.

Si varias fichas muestran grupos, reutiliza `src/components/ListaGrupos.tsx`
(`mostrarSede`, `mostrarProfesor`), o `src/features/grupos/TablaGrupos.tsx`
cuando hace falta la tabla completa con acciones.

Un formulario largo no cabe en un diálogo: Abrir grupo es una página
(`GrupoFormPage.tsx`) con dos rutas, `/sedes/:sedeId/grupos/nuevo` y
`/grupos/:id/editar`, que se distinguen por el parámetro de ruta. La página es
la dueña del estado y de guardar; lo que solo se pinta vive en tres piezas
controladas del mismo directorio, cada una en su archivo:

- `DatosDelGrupo.tsx`: la tarjeta de materia, profesor, ciclo, nombre y notas.
  Recibe los valores y los errores por campo, y avisa de cada cambio con
  `alCambiar(campo, valor)`.
- `RevisionDelHorario.tsx`: la tarjeta lateral con lo que impide guardar, lo
  que solo avisa y, si no hay nada, la confirmación de que se puede guardar.
- `DialogoDeTraslados.tsx`: la confirmación de las clases en sedes distintas
  muy seguidas, que el backend pide al guardar.

El editor y la vista previa son reutilizables y viven en
`src/components/horario/`.

### Horarios: cómo se revisan y se guardan

- El estado del editor vive en `src/lib/horario.ts` y es puro: `EstadoHorario`
  (días activos, si el horario y el aula van por día, y los tramos de cada día).
  Los cambios pasan por sus funciones (`cambiarDias`, `cambiarTramo`,
  `agregarClase`…), nunca mutando el estado. `clasesDe()` enumera las clases en
  el **mismo orden** en que se envían al backend: los conflictos y avisos
  apuntan a ese índice.
- Mientras se edita, `GrupoFormPage` llama `GruposService.Revisar(id, entrada)`
  con una espera de 250 ms. No escribe nada. Al editar, `id` es el grupo que se
  edita para que no se compare consigo mismo; al abrir uno nuevo, va vacío.
- Al guardar, el backend repite la revisión **dentro de la transacción** y
  manda: `decidirGuardado` decide entre guardar, devolver `conflicto` o pedir
  `confirmacion`. La interfaz nunca da por hecho que su revisión en vivo sigue
  siendo cierta.
- Un aviso de una fila compartida por varios días se muestra una vez por día
  afectado, con el nombre del día delante (`MensajesDeClase` con `prefijo`).

### Disponibilidad del profesor

Qué sedes, días y horarios puede cubrir un profesor (§7.2 del spec). Es
**opcional**: sin filas no restringe nada, y ese vacío es el caso normal, no un
error.

- **Una fila por profesor, sede, día y tramo** en `disponibilidad`. Lo que se
  captura es más corto: `FranjaEntrada` (sede, días, inicio, fin), que
  `aFilas` expande a una fila por día y `franjasDe` vuelve a agrupar al leer.
  Guardar reemplaza toda la disponibilidad del profesor en una transacción
  (`store.GuardarDisponibilidad`).
- **La lógica es pura** y está en `internal/scheduling/disponibilidad.go`.
  `NuevaDisponibilidad` agrupa por sede y por día y **funde los tramos que se
  tocan o se pisan**: una clase puede abarcar dos franjas pegadas. `Cubre`
  dice si un tramo cabe entero (llámalo con `Fin(bloque)`, descanso incluido).
- **Al revisar un horario**, `FueraDeDisponibilidad` devuelve errores ya
  dirigidos al campo que los pinta: `profesorId` cuando la sede del grupo no
  está entre las del profesor, y `bloques.N.diaSemana` o `bloques.N.inicioMin`
  cuando es la clase la que no cabe. Así el editor los muestra sin más.
  `revisarHorario` solo la exige si el ciclo no ha terminado, pero siempre
  devuelve `RevisionEnVivo.Disponibilidad` (lo que el profesor puede en la sede
  del grupo) para sombrear la vista previa.
- **Al capturar la disponibilidad**, el servicio revisa primero y escribe
  después: con `GruposFueraDeDisponibilidad` sobre los grupos del profesor de
  los ciclos que no han terminado, responde `conflicto` sin tocar nada. No
  escribas para luego deshacer.
- Lo de una sede no depende de lo de otra: una clase solo cuenta con la
  disponibilidad de la sede de su grupo. No unas las sedes ni exijas
  exclusividad.
- En el frontend, `src/lib/disponibilidad.ts` es puro (filas, revisión local y
  textos). La tarjeta de la ficha es `TarjetaDisponibilidad` y el diálogo de
  captura, `DialogoDeDisponibilidad`, ambos en `features/profesores/`. En el
  editor de grupos, el error en vivo de `profesorId` se mezcla con los errores
  del guardado antes de pasárselos a `DatosDelGrupo`, que además marca en su
  lista a quien tiene disponibilidad y no en esta sede (`sedesDisponibles` de
  `ProfesoresService.Listar`).
- `ProfesorEnLista.SedesDisponibles` trae identificadores de sede, no nombres.
- Al cambiar el seed, su disponibilidad tiene que seguir cubriendo las clases
  de los ciclos vigentes: `seed.Verificar` lo comprueba con las mismas
  funciones y se niega a cargar.

### Calendario semanal

- **Un solo componente**: `src/components/calendario/CalendarioSemanal.tsx` lo
  dibuja todo. Recibe una `Semana` (lo que devuelve `CalendariosService.Ver`)
  y el criterio de color; no consulta nada. Lo usan la página
  `/calendario` (`features/calendario/CalendarioPage.tsx`) y la tarjeta con
  selector de ciclo de la ficha del profesor (`TarjetaCalendario`); los
  estados de carga, error y vacío están en `CuerpoDelCalendario`.
- **El backend resuelve, la interfaz solo acomoda.** Colores, horas de la
  leyenda, qué clases están en colisión y cuáles se añaden por ella vienen
  resueltos en la `Semana` (`internal/scheduling/calendario.go`). En TypeScript
  solo hay geometría (`repartir`, `rangoDeHoras` en `src/lib/calendario.ts`), que
  comparte con la vista previa del editor.
- **Rojo es de las colisiones.** Una clase en colisión va en rojo sólido; la
  que se añade por la colisión (`soloPorColision`, porque es de otro ciclo o
  no pasa el filtro) va en rojo punteado y dice su ciclo. No uses rojo para
  otra cosa en el calendario, y no pintes de rojo una clase por tu cuenta: la
  marca la pone el backend.
- **En cada tarjeta, solo lo que distingue.** `queSeDistingue`
  (`src/lib/calendario.ts`) mira la semana: el profesor se repite en las
  tarjetas si hay más de uno (o clases sin profesor), y la sede si hay clases
  en más de una. En la ficha de un profesor no se repite su nombre, y si da
  clase en varias sedes cada tarjeta dice cuál. La sede va al final, después
  del aula: en una clase de una hora no cabe todo. Coloreando por profesor, su
  nombre es el título y va siempre.
- **Sin `title` nativo.** El detalle de una clase va en un `Tooltip`
  (`AvisoDeClase` dentro de `CalendarioSemanal.tsx`, con `detallesDeClase`).
  El `aria-label` del enlace trae lo mismo en una línea. La vista previa del
  editor usa el mismo aviso.
- **Los filtros viajan en la dirección**:
  `#/calendario?ciclo=…&sede=…&materia=…&profesor=…&grupos=id1,id2`. Para
  llegar al calendario desde otra página usa `rutaAlCalendario(filtro)` y no
  armes la cadena a mano. Cambiar un filtro reemplaza la dirección
  (`replace`), para que «atrás» vuelva a la página de origen.
- Sin `ciclo` en la dirección, el backend elige el que se toma por defecto;
  el selector muestra el que vino en la respuesta.
- Una página que deba llenar la ventana y desplazarse por dentro (como el
  calendario) cuelga de `flex min-h-0 flex-1 flex-col` y deja el desplazamiento
  al contenedor con `min-h-0 flex-1 overflow-auto`: el `<main>` del marco mide
  lo que queda de ventana.

### Colisiones sin resolver

Una **colisión sin resolver** es un choque ya guardado: dos o más clases del
mismo profesor que se pisan y cuyos ciclos se solapan.

- **No se guarda en ninguna tabla**: se calcula de los datos con
  `scheduling.ColisionesExistentes(grupos, involucra)`. Así el aviso no puede
  quedarse viejo: aparece cuando hay choques y se va cuando se corrigen. No
  añadas una tabla de «flags»: si hace falta recordar algo más, se derivan
  igual.
- Solo hay una puerta por la que nace una: cambiar las fechas de un ciclo.
  `revisarColisionesDeCiclo` (en `ciclos_service.go`) compara los choques de
  los grupos de ese ciclo **antes y después** de las fechas nuevas, y devuelve
  el tipo `colisiones` solo con los nuevos. Con
  `CicloEntrada.AceptarColisiones` se guarda igual. La revisión y el guardado
  van en la misma transacción (`EnTransaccion`).
- `GruposService.ColisionesSinResolver()` alimenta el aviso
  (`src/components/AvisoColisiones.tsx`), que vive en `AppShell` y solo se
  consulta en las rutas de las vistas generales. Vuelve a consultarse al
  cambiar de ruta y cuando alguien llama `avisarCambioDeHorario()`
  (`src/lib/eventos.ts`): llama a esa función después de guardar un ciclo o de
  borrar un grupo sin salir de la página.
- Un cambio de fechas que deja **las mismas** colisiones que ya había no
  vuelve a pedir el check: una colisión se reconoce por los ids de sus bloques
  (`Colision.clave()`).
- En el calendario se pintan en rojo (ver «Calendario semanal»): basta con
  pasarle las colisiones a `scheduling.SemanaDe`. La ficha del profesor
  conserva la lista en rojo porque cada clase lleva a editar su grupo.

### Búsqueda avanzada

- `BusquedaService.Buscar(tipo, criterios)` es una capa fina: la consulta
  filtra lo propio del grupo (sede, materia, profesor, ciclo) y
  `scheduling.GruposQueCumplen` lo que es de sus clases. Luego
  `scheduling.ResultadosDe` resume por la entidad pedida. Todo el criterio
  está en `scheduling.CriteriosDeBusqueda`: añade ahí un filtro nuevo, con su
  test, antes de tocar la interfaz.
- Los filtros de clase (día, aula, modalidad, hora) se aplican a la **misma**
  clase. No los filtres por separado y mezcles los resultados.
- Las horas por semana de un resultado son las de la semana con más clases
  (`semanaMasCargada`): no sumes grupos de ciclos que no se solapan.
- En TypeScript, `FILTROS_POR_TIPO` (en `src/lib/busqueda.ts`) decide qué
  filtros se muestran y se envían para cada tipo de resultado. Al cambiar de
  tipo no se borra lo escrito: lo que no aplica no se envía y no aparece en
  las etiquetas de filtros aplicados.
- Las enumeraciones de Go llegan a TypeScript como `enum` con un miembro
  `$zero`: no se comparan con cadenas (`"grupos"`) ni se usan como llaves de
  un `Record`. Para la interfaz se usa un tipo de literales propio
  (`QueSeBusca`) y se convierte al final (`TIPO_DE_RESULTADO`); para «sin
  valor» se manda `ModalidadBloque.$zero`.
- Una tabla ancha se desplaza por dentro: su envoltorio lleva
  `min-w-0 overflow-x-auto` y la página, `min-w-0`. Sin eso, ensancha la
  ventana (el área de contenido ya lleva `min-w-0` en `AppShell`).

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
- Orden por varias claves: `comparar := domain.ComparadorDeTexto()` y **un solo**
  `slices.SortStableFunc` con `cmp.Or(...)`, de la clave más gruesa a la más
  fina. No encadenes varias ordenaciones estables de la fina a la gruesa: es el
  truco que este proyecto tenía y cuesta leer. El comparador se crea por cada
  ordenación a propósito: el cotejo de `x/text` guarda estado y no es seguro
  entre goroutines.
- `traducir()` pasa los errores de la base a los del paquete. PostgreSQL
  responde `23001` (no `23503`) cuando una clave foránea con `RESTRICT` impide
  borrar, y la traducción de GORM no la reconoce: `traducir` la mira también.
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
    (`src/components/NoDisponible.tsx`).
  - Las opciones de un menú que son de casilla o de opción única
    (`DropdownMenuCheckboxItem`, `DropdownMenuRadioItem`) dejan el menú abierto
    al elegirlas, para ver el cambio: ponles `closeOnSelect` si debe cerrarse.
- Rutas con hash (`createHashRouter`): la interfaz se sirve desde el esquema
  propio de la ventana. Cada página es una ruta perezosa, declarada con
  `pagina(async () => (await import("…/ruta")).Pagina)`: su código se carga la
  primera vez que se visita y el paquete inicial no se trae toda la app.
- `useCarga` cancela la carga que queda obsoleta, y con ella la consulta en el
  backend (Wails deja cancelar sus promesas). No añadas otro centinela.
- Los campos de fecha son `<Input type="date">`, cuyo valor ya es `AAAA-MM-DD`,
  el formato del backend. No hay que convertir.
- Los de hora son `<Input type="time">`, que exige `HH:MM` con cero a la
  izquierda: usa `horaDeInput()` de `src/lib/texto.ts`. Con `formatearHora()`
  (`"8:00"`) el campo se ve vacío antes de las 10:00.
- Lo que calcula el backend (estado de un ciclo, ciclo por defecto, horas de un
  profesor, fecha de fin propuesta) no se vuelve a calcular en TypeScript:
  después de guardar se vuelve a pedir la lista con `recargar()`.
- El gestor de paquetes es npm, que es el valor por defecto del Taskfile.
- Tailwind 4 trae consultas de contenedor: `@container` en el padre y
  `@lg:` en los hijos. Se usan en la vista previa semanal para poner el día
  corto cuando no cabe el nombre completo.
- En una tabla, dos filas pueden llamarse igual (el nombre del grupo es único
  por ciclo y sede). Para probar o automatizar, elige por id de ruta o por un
  nombre de botón único, no «el último botón de la lista».
- `DialogContent` no tiene alto máximo: un diálogo cuyo contenido puede crecer
  (una lista de errores) debe llevar `max-h-[calc(100svh-2rem)] overflow-y-auto`
  en su `className`, y la lista larga, su propio `max-h` con desplazamiento.
  Si no, en una ventana baja los botones quedan fuera del alcance.

### Tema de la interfaz

- El tema (claro, oscuro o el del sistema) lo guarda Go en la configuración
  local (`tema` en `config.json`; enum `config.Tema`), y no el navegador ni la
  base de datos. Es un gusto de quien usa la instalación, y la ventana nativa
  lo necesita **antes** de que arranque la interfaz: su barra de título solo
  admite el tema al crearse (`Windows.Theme` y `Mac.Appearance` en `main.go`).
- Todo lo propio usa clases semánticas (`bg-background`,
  `text-muted-foreground`, `text-destructive`…) o trae su variante `dark:`.
  Un color fijo (`bg-white`, `text-amber-700`) va siempre con su `dark:`.
- Los colores que elige el usuario (materia, profesor, sede) solo van como
  fondo de un punto, o de una tarjeta mezclada con `color-mix(… var(--background))`.
  Nunca como color de texto: sobre fondo oscuro muchos no se leen.
- `color-scheme` (en `index.css`) va con la clase `dark`. Así los controles
  nativos (fecha, hora, color, desplazamiento) siguen el tema elegido y no el
  del sistema.
- Sin parpadeo al arrancar: `index.html` aplica antes del primer dibujo la
  copia que `src/lib/tema.ts` deja en `localStorage` (`classer.tema`), y
  `main.tsx` dibuja cuando Go responde con el tema que manda. La regla que
  resuelve el tema está en esos dos sitios: si cambias una, cambia la otra.
- `TemaProvider` (`src/app/TemaApp.tsx`) es el dueño del estado; el control es
  `src/components/SelectorDeTema.tsx`. El estado del sistema se lee con
  `useSistemaOscuro`, que se entera si cambia.
- El cambio en caliente de la barra de título nativa existe en Windows
  (`tema_barra_windows.go`, directo a DWM) y en macOS (`tema_barra_darwin.go`,
  que fija la apariencia del `NSWindow` con cgo), porque Wails 3.1 no lo expone.
  Solo queda para el próximo arranque en Linux y en una compilación de macOS
  sin cgo (`purego`). Lo de Windows está probado; **lo de macOS se escribió sin
  poder compilarlo**: si se toca `apariencia_darwin_cgo.go`, compílalo en una
  Mac. `gofmt` sí lo revisa, y ya evitó un error: en su preámbulo los
  comentarios de bloque no se anidan, usa `//`.
- En modo servidor el tema es el del `config.json` del servidor: lo comparten
  todos los que se conecten. Para probar sin tocar el del usuario, arranca con
  `APPDATA` apuntando a una carpeta temporal y `CLASSER_DB_DSN` en el entorno.

### Exportar archivos

- El contenido se genera en `internal/reports`, que es puro: recibe los datos
  consultados y devuelve bytes. Tiene test que **reabre el archivo** y lee lo
  que escribiría Excel.
- El servicio llama `guardarExportacion(titulo, nombre, bytes)`. En el
  escritorio abre el diálogo del sistema y escribe el archivo; en modo
  servidor devuelve el contenido en base64 y el navegador lo descarga
  (`src/lib/archivos.ts`).
- Hay dos libros. `CicloExcel`: una hoja de profesores, la primera, y una por
  sede. `ProfesorExcel`: una hoja de resumen y una por ciclo, con las clases del
  profesor por día y por hora. En los dos el resumen va primero porque se crea
  antes: Excel muestra las hojas en el orden en que se crean. El cierre de cada
  hoja de lista (total, encabezado, anchos y paneles) lo comparten mediante
  `remateDeHoja`.
- El del profesor se pide desde su ficha (`features/profesores/
  DialogoDeExportacion.tsx`): `ProfesoresService.CiclosDelProfesor` da los
  ciclos en los que tiene grupos, con su estado, y `ExportarExcel(id,
  ciclosIDs)` exige por lo menos uno. Los activos vienen marcados.
- Un `Uint8Array` para `new Blob` debe ser `Uint8Array<ArrayBuffer>` o TypeScript
  lo rechaza: crea el búfer con `new ArrayBuffer(n)`.

### Instaladores

`bin/classer.exe` es un ejecutable suelto: no se registra en el sistema. Para
que Classer aparezca entre los programas instalados, con atajos y
desinstalador, se genera un instalador por sistema. Cada uno se compila en su
propio sistema (o en CI), una sola vez; el resultado sirve para cualquier
equipo de ese sistema y arquitectura.

- **Windows** (`wails3 task package`, probado): NSIS arma el instalador con
  `build/windows/nsis/project.nsi`. Necesita `makensis` en el PATH.
  - `bin/classer-amd64-installer.exe` es la instalación por equipo: pide
    permiso de administrador y, según el script, va a
    `Program Files\Jorge Pablo Solis Balderas\Classer`.
  - `wails3 task package INSTALL_SCOPE=user` da
    `bin/classer-amd64-installer-usuario.exe`: no pide permiso y va a
    `%LOCALAPPDATA%\Programs\Classer`.
  - Los dos crean los atajos del escritorio y del menú Inicio y la entrada de
    desinstalación (`…\Uninstall\Jorge Pablo Solis BalderasClasser`, en HKLM o
    en HKCU según el alcance). El asistente va en español neutro
    (`SpanishInternational`).
  - `project.nsi` debe guardarse como UTF-8 **con marca**: sin ella makensis
    aborta con «Bad text encoding» en cuanto hay acentos.
  - Al compilar se descarga `MicrosoftEdgeWebview2Setup.exe` en esa carpeta
    (está en `.gitignore`): es el instalador del runtime de WebView2, que
    corre en los equipos que no lo tienen.
  - Desinstalar borra `%APPDATA%\classer.exe` (la caché de WebView2) y
    conserva `%APPDATA%\classer\config.json`.
  - Para mirar el registro, usa PowerShell (`Test-Path`): `reg query` desde
    Git Bash respondió «no encontrado» para claves que sí existen.
- **macOS** (sin verificar desde aquí): en una Mac, `wails3 task
  darwin:package:universal` da `bin/classer.app` para Apple Silicon e Intel, y
  `wails3 task darwin:package:dmg` da `bin/classer.dmg`. Sin cuenta de Apple
  Developer la app va sin firmar y Gatekeeper pide aprobarla.
- **Linux** (sin verificar desde aquí): `wails3 task linux:package` crea un
  AppImage y paquetes deb, rpm y de Arch con `build/linux/nfpm/nfpm.yaml`.

Sin certificado de firma, Windows muestra el aviso de SmartScreen al abrir un
instalador descargado de Internet.

## Estado del proyecto

Hecho: andamiaje completo, esquema migrado, lógica de horarios con tests, la
primera rebanada (Sedes y Aulas) con pantalla de conexión, la configuración
global, la lista de ciclos con exporte a Excel, el seed de demostración, el
hito H1 (Profesores, Materias y Ciclos con alta, edición, búsqueda y borrado;
ficha del profesor con sus horas por semana y sus grupos; ficha de la materia
con sus grupos por sede) y el hito H2 (abrir y editar grupos con el editor de
horario, la revisión en vivo de conflictos, máximo de horas y traslados, la
vista previa semanal, la lista global de grupos y la pestaña Grupos de la sede),
más las colisiones sin resolver: el cambio de fechas de un ciclo se bloquea
si deja clases pisándose, se acepta con un check y queda un aviso en todas
las vistas generales.

Hecho también el hito H3: el calendario semanal único y reutilizable, con
color por materia, profesor o sede, selector de ciclo, filtros en la dirección,
entradas desde el profesor (incrustado en su ficha), las sedes, las materias y
los grupos, y las clases de una colisión pintadas en rojo junto con la del
otro ciclo con que se pisan.

Y el hito H4: la búsqueda avanzada por profesores, sedes, materias, grupos y
aulas, con filtros que se combinan y «Ver en calendario» para los grupos.

Los cuatro hitos del plan están hechos. Queda lo del roadmap posterior (§13 del
spec). El detalle y los criterios de aceptación de cada hito están en
`docs/SPEC.md`.

Después, en la rama `disponibilidad-profesor`, el hito H5: la disponibilidad
opcional de cada profesor, capturada por sede en su ficha, que el editor de
grupos respeta en vivo; ver «Disponibilidad del profesor».

Después de H4 hubo una vuelta de revisión (rama `revision-general`), sin
cambiar lo que hace la aplicación: errores y contexto según el contrato de
Wails v3.1, Go 1.27, orden por varias claves en una sola pasada, borrados a
prueba de carrera, configuración guardada de forma atómica, rutas perezosas y
cancelación de cargas obsoletas.

Después llegaron el exporte del horario de cada profesor, los instaladores y el
tema claro u oscuro elegible (rama `tema-oscuro`). Del tema, lo que no es
obvio: lo guarda Go en la configuración local, no el navegador, para que la
ventana nativa nazca ya con él; ver «Tema de la interfaz».

Después, en la rama `vaciar-base`: el comando para dejar la base vacía
(`cmd/vaciar`), el cambio al instante de la barra de título de macOS y la API
local, para operar Classer desde scripts y agentes; ver «API local».

## Entorno de desarrollo verificado

Windows 11, Go 1.27.4, Node 26, npm 11, Wails v3.1.0, PostgreSQL 18 local,
NSIS 3.13.
El usuario final usa macOS; ver "Despliegue" en `docs/SPEC.md`.

Los saltos de línea son LF en todas las plataformas: lo fija `.gitattributes`,
sin depender del `core.autocrlf` de cada máquina; solo los por lotes de
Windows (`.bat`, `.cmd`) van con CRLF. Una copia de trabajo anterior a ese
archivo puede tener CRLF, que `gofmt -l` marca aunque el código esté bien.
Se reescribe con `git read-tree HEAD` y `git checkout-index --force --all`,
que pisan los archivos rastreados: antes, confirma que no hay cambios sin
commitear.
