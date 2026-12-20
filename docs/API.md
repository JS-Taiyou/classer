# API local de Classer

Classer puede correr **en modo servidor** y entonces ofrece una API HTTP en
JSON con todo lo que hace la interfaz: consultar, dar de alta, editar y borrar
cada entidad, abrir grupos con su horario y revisarlos, mirar el calendario y
la búsqueda avanzada, exportar a Excel y vaciar la base. Es para operar
Classer desde scripts y desde agentes.

**Solo acepta peticiones de la propia máquina.** No hay contraseñas ni
tokens: todo lo que pueda ejecutarse en ella puede usarla, y nada más.

El servidor trae su propia referencia: `GET /api/v1` devuelve el índice de
operaciones.

- [Arrancarla](#arrancarla)
- [Reglas](#reglas)
- [Operaciones](#operaciones)
- [Errores](#errores)
- [Recetas](#recetas)
- [Campos](#campos)

## Arrancarla

```sh
wails3 task run:server
```

Classer queda en <http://localhost:8080> y la API en
<http://localhost:8080/api/v1>. Para usarla fuera del desarrollo:

```sh
wails3 task build:server
./bin/classer-server.exe
```

Para comprobar que responde:

```sh
curl http://localhost:8080/api/v1/estado
```

```json
{"configurada":true,"conectada":true,"detalle":"PostgreSQL 18.6 on x86_64-windows, compiled by msvc-19.44.35229, 64-bit"}
```

- Usa la misma configuración que la aplicación de escritorio: la base del
  `config.json`, o la de `CLASSER_DB_DSN` si está definida. **Lo que cambies
  por la API cambia esa base y no se deshace.** Para probar, compila con
  `wails3 task build:server` y lanza el binario con `CLASSER_DB_DSN` apuntando
  a otra base (`wails3 task run:server` no propaga esa variable).
- La API solo existe en el modo servidor. La aplicación de escritorio no la
  tiene.
- Escucha en `localhost:8080`, que son los valores por defecto de Wails. Solo
  se cambian con la opción `Server` de Wails, en `main.go`.

## Reglas

**Solo la propia máquina.** Responde únicamente cuando la petición llega
desde una dirección de bucle invertido (`127.0.0.1`, `::1`) **y** con el
nombre de esta máquina: `localhost`, `127.0.0.1`, `::1` o algo que termine en
`.localhost`. Con cualquier otra combinación responde `403`, aunque el
servidor se exponga a la red. Lo segundo evita que una página de otro sitio,
abierta en el navegador, pida cosas a `127.0.0.1` en nombre de quien la tiene
abierta. Usa `http://localhost:8080` o `http://127.0.0.1:8080` y no la IP de la
red local.

**Todo es JSON.** Los cuerpos van con `Content-Type: application/json` (si
no, `415`). Un campo que no existe en la operación se rechaza con `400` y su
nombre, en vez de pasarse por alto. Las únicas respuestas que no son JSON son
los libros de Excel.

**Formatos.**

| Qué | Cómo |
|---|---|
| Identificadores | Texto (UUID). Los pone Classer: no se envían al crear. |
| Fechas | `AAAA-MM-DD`. |
| Horas | Minutos desde medianoche: `480` son las 8:00. En los filtros por hora también vale `8:00`. |
| Días | `diaSemana` de 1 (lunes) a 7 (domingo). |
| Marcas de tiempo | `createdAt` y `updatedAt`, RFC 3339 en UTC. |
| Listas | Una lista sin elementos llega como `[]`, nunca como `null`. |
| Opcionales | Lo que puede faltar llega como `null`: el profesor de un grupo sin asignar, la capacidad de un aula. |

**Sin paginación.** Cada lista devuelve todo lo que hay. Un `PUT` reemplaza
el objeto entero con lo que recibe: lo que omitas queda vacío. Al editar un
grupo, el horario se reemplaza por el que venga en `bloques`.

## Operaciones

Todas cuelgan de `/api/v1`. «201», «200» y «204» son el estado con que
responden al crear, al leer o actualizar y al borrar.

### Estado

| Método y ruta | Qué hace |
|---|---|
| `GET /estado` | Si hay conexión guardada, si responde y con qué versión del servidor. Sin la cadena de conexión. |

### Sedes

| Método y ruta | Qué hace |
|---|---|
| `GET /sedes` | Lista. `q` busca por nombre o dirección. |
| `POST /sedes` | Crea. 201. |
| `GET /sedes/{id}` | Devuelve una. |
| `PUT /sedes/{id}` | Actualiza. |
| `DELETE /sedes/{id}` | Borra. No se puede si tiene aulas, grupos o ciclos. |
| `GET /sedes/{id}/dependencias` | Qué la usa y le impediría borrarse, con el número de filas de cada tabla. |

### Aulas

| Método y ruta | Qué hace |
|---|---|
| `GET /aulas` | Lista. `sedeId` las deja en una sola sede; `q` busca por nombre. |
| `POST /aulas` | Crea en la sede de `sedeId`. 201. |
| `GET /aulas/{id}` | Devuelve una. |
| `PUT /aulas/{id}` | Actualiza. |
| `DELETE /aulas/{id}` | Borra. No se puede si algún grupo la usa. |

### Profesores

| Método y ruta | Qué hace |
|---|---|
| `GET /profesores` | Lista, con las horas de clase por semana, las sedes de cada uno y en qué sedes tiene disponibilidad capturada. `q` busca por nombre, RFC o correo. |
| `POST /profesores` | Crea. 201. |
| `GET /profesores/{id}` | La ficha: sus datos, su carga semanal, sus grupos y sus clases en colisión. |
| `PUT /profesores/{id}` | Actualiza. |
| `DELETE /profesores/{id}` | Borra. No se puede si tiene grupos. |
| `GET /profesores/{id}/dependencias` | Qué lo usa, con el número de filas. |
| `GET /profesores/{id}/ciclos` | Los ciclos en los que tiene grupos y cuántos en cada uno. |
| `GET /profesores/{id}/disponibilidad` | En qué sedes, días y horarios puede dar clase, en franjas. Vacía si no lo tiene capturado: entonces puede en cualquier sede y a cualquier hora. |
| `PUT /profesores/{id}/disponibilidad` | Reemplaza toda su disponibilidad. Si con la nueva algún grupo suyo de un ciclo sin terminar quedara con una clase fuera, responde `409` con tipo `conflicto` y no guarda nada. Véase [la disponibilidad](#la-disponibilidad-de-un-profesor). |
| `GET /profesores/{id}/excel` | Su horario en un libro de Excel. Requiere `ciclos`, los identificadores separados por comas (los de la operación anterior). |

### Materias

| Método y ruta | Qué hace |
|---|---|
| `GET /materias` | Lista, con el número de grupos de cada una. `q` busca por nombre o código. |
| `POST /materias` | Crea. 201. |
| `GET /materias/{id}` | Devuelve una. |
| `PUT /materias/{id}` | Actualiza. |
| `DELETE /materias/{id}` | Borra. No se puede si tiene grupos. |
| `GET /materias/{id}/dependencias` | Qué la usa, con el número de filas. |
| `GET /materias/{id}/grupos` | Sus grupos en un ciclo. Requiere `cicloId`; en todos los ciclos, usa `GET /grupos?materiaId=…`. |

### Ciclos

| Método y ruta | Qué hace |
|---|---|
| `GET /ciclos` | Lista, del que empieza más recientemente al más antiguo, con el estado de cada uno (`activo`, `programado` o `finalizado`) y cuál se toma por defecto al abrir un grupo. |
| `POST /ciclos` | Crea. 201. |
| `GET /ciclos/fecha-fin` | Propone el último día a partir de `inicio` y `duracion`. |
| `GET /ciclos/{id}` | Devuelve un ciclo. |
| `PUT /ciclos/{id}` | Actualiza. Si las fechas nuevas dejan clases del mismo profesor pisándose, responde `409` con tipo `colisiones`; repite la petición con `aceptarColisiones` para aceptarlo. |
| `DELETE /ciclos/{id}` | Borra. No se puede si tiene grupos. |
| `GET /ciclos/{id}/excel` | El ciclo en un libro de Excel: una hoja con todos los profesores, la primera, y una por sede con sus grupos. |

### Grupos

| Método y ruta | Qué hace |
|---|---|
| `GET /grupos` | Lista. Filtros: `q`, `sedeId`, `materiaId`, `profesorId`, `cicloId`, `dia` (1 es lunes) y `vigentes=true` (solo los de ciclos sin terminar). |
| `POST /grupos` | Crea un grupo con su horario. 201. Véase [abrir un grupo](#abrir-un-grupo-con-su-horario). Si el profesor tiene disponibilidad capturada y la sede o alguna clase no cabe en ella, responde `422` con el error en `profesorId` o en el bloque. |
| `GET /grupos/colisiones` | Las clases del mismo profesor que se pisan entre ciclos y siguen sin resolverse. |
| `POST /grupos/revisar` | Revisa un horario sin guardarlo: qué impide guardarlo y qué solo avisa. `disponibilidad` trae lo que el profesor puede en la sede del grupo. |
| `GET /grupos/sugerir-nombre` | El nombre que Classer propone: la materia y el número que le toca. Requiere `sedeId`, `materiaId` y `cicloId`. |
| `GET /grupos/{id}` | Un grupo con su horario, su sede, su ciclo, su materia, su profesor y sus aulas. |
| `PUT /grupos/{id}` | Reemplaza los datos y el horario. Responde `409` igual que al crear. El grupo no cambia de sede: la que se envíe se ignora. |
| `DELETE /grupos/{id}` | Borra el grupo con su horario. |

### Vistas

| Método y ruta | Qué hace |
|---|---|
| `GET /calendario` | La semana de un ciclo, ya resuelta para dibujarla: sus clases con color y las que se pisan marcadas. Sin `cicloId` se toma el ciclo por defecto. Filtra con `sedeId`, `materiaId`, `profesorId` y `gruposIds` (separados por comas). |
| `GET /busqueda/{tipo}` | La búsqueda avanzada. `tipo` es `profesores`, `sedes`, `materias`, `grupos` o `aulas`. |

Filtros de `GET /busqueda/{tipo}`: `cicloId`, `vigentes`, `sedeId`,
`materiaId`, `profesorId`, `aulaId`, `dia`, `modalidad`, `inicioDesde`,
`inicioHasta`, `horasDesde` y `horasHasta` (las horas, como `16:00` o en
minutos). Los de clase —día, aula, modalidad y hora— se aplican a la misma
clase.

### Ajustes y datos

| Método y ruta | Qué hace |
|---|---|
| `GET /configuracion` | Los ajustes globales. |
| `PUT /configuracion` | Guarda los ajustes globales. |
| `POST /datos/vaciar` | Borra todos los datos y conserva el esquema y los ajustes. Exige `{"confirmacion": "borrar"}`. |

## Errores

Un error responde con su estado y con el detalle dentro de `error`, para
distinguirlo de un resultado:

```json
{"error": {"tipo": "validacion", "mensaje": "Revisa los campos marcados.", "errores": [{"campo": "nombre", "mensaje": "Este campo es obligatorio."}]}}
```

| Estado | `tipo` | Cuándo | Qué trae aparte |
|---|---|---|---|
| 400 | `peticion` | El cuerpo no es el JSON que espera la operación, un parámetro de consulta está mal escrito, la ruta no existe o el método no es el de esa operación | |
| 403 | `peticion` | La petición no viene de la propia máquina | |
| 404 | `noEncontrado` | El elemento no existe o acaba de borrarse | |
| 405 | `peticion` | El método no sirve para esa ruta; la cabecera `Allow` dice cuáles sí | |
| 409 | `duplicado` | Un valor único repetido: el nombre de una sede, el RFC de un profesor… | |
| 409 | `enUso` | Se borra algo referenciado | `uso`, con el número de filas de cada tabla que lo usan |
| 409 | `conflicto` | El horario pisa una clase que el profesor ya tiene, dos clases del propio grupo se pisan, o deja al profesor por encima de su máximo de horas. También cuando una disponibilidad nueva dejaría a un grupo de un ciclo sin terminar fuera de ella | `revision`; con la disponibilidad, en su lugar un error por grupo en `errores` |
| 409 | `confirmacion` | Hay clases en sedes distintas demasiado seguidas y falta confirmar | `revision`, con los `traslados` |
| 409 | `colisiones` | Las fechas nuevas de un ciclo dejan clases del mismo profesor pisándose | `colisiones` |
| 415 | `peticion` | El cuerpo no va como JSON | |
| 422 | `validacion` | Un campo no pasa la regla | `errores`, uno por campo |
| 422 | `referenciaInvalida` | Se referencia algo que no existe: un aula en una sede que no hay | |
| 503 | `sinConexion` | No hay base configurada o no responde | |
| 500 | `interno` | Cualquier otro caso | |

Un `404` no dice siempre lo mismo: si la ruta es de la API y el `id` no
corresponde a nada, es `noEncontrado` (el mensaje dice que el elemento ya no
existe); si la ruta no es de la API, es `peticion` (el mensaje remite al
índice).

Los tres errores que piden una decisión se resuelven repitiendo la petición:

- `conflicto`: corrige el horario, o la disponibilidad si es lo que se estaba
  guardando. No hay forma de forzarlo.
- `confirmacion`: repite con `"confirmarTraslado": true`.
- `colisiones`: repite con `"aceptarColisiones": true`. Quedará como
  colisión sin resolver y aparecerá en `GET /grupos/colisiones`.

## Recetas

Con `curl`. En PowerShell usa `curl.exe` y cambia las comillas.

### Arrancar del catálogo

```sh
curl -X POST http://localhost:8080/api/v1/sedes \
  -H "Content-Type: application/json" -d '{"nombre": "Centro", "direccion": "Av. Principal 100"}'
```

```json
{"id":"01a28cd4-95f0-7eb5-8942-003fc31f837c","createdAt":"2026-12-19T05:44:31.9849192Z","updatedAt":"2026-12-19T05:44:31.9849192Z","nombre":"Centro","direccion":"Av. Principal 100"}
```

Guarda el `id` para lo que dependa de él:

```sh
SEDE=01a28cd4-95f0-7eb5-8942-003fc31f837c

curl -X POST http://localhost:8080/api/v1/aulas -H "Content-Type: application/json" \
  -d "{\"sedeId\": \"$SEDE\", \"nombre\": \"Aula 1\", \"capacidad\": 30}"

curl -X POST http://localhost:8080/api/v1/profesores -H "Content-Type: application/json" \
  -d '{"nombres": "Marina", "apellidos": "Torres", "rfc": "TOMR850212AB1", "email": "marina@ejemplo.com", "telefonos": ["55 0000 0000"]}'

curl -X POST http://localhost:8080/api/v1/materias -H "Content-Type: application/json" \
  -d '{"nombre": "Cálculo", "codigo": "CAL-01", "color": "#2563eb"}'
```

Para un ciclo, deja que Classer proponga el último día y créalo con esa
fecha:

```sh
curl "http://localhost:8080/api/v1/ciclos/fecha-fin?inicio=2027-02-01&duracion=bimestral"
# {"fechaFin":"2027-03-31"}

curl -X POST http://localhost:8080/api/v1/ciclos -H "Content-Type: application/json" \
  -d '{"nombre": "Ciclo 2027-1", "duracion": "bimestral", "fechaInicio": "2027-02-01", "fechaFin": "2027-03-31"}'
```

### Abrir un grupo con su horario

1. Pide el nombre sugerido:

   ```sh
   curl "http://localhost:8080/api/v1/grupos/sugerir-nombre?sedeId=$SEDE&materiaId=$MATERIA&cicloId=$CICLO"
   # {"nombre":"Cálculo – G1"}
   ```

2. Revisa el horario sin guardarlo. Cada bloque es una clase semanal:

   ```sh
   curl -X POST http://localhost:8080/api/v1/grupos/revisar -H "Content-Type: application/json" -d '{
     "sedeId":     "'"$SEDE"'",
     "cicloId":    "'"$CICLO"'",
     "materiaId":  "'"$MATERIA"'",
     "profesorId": "'"$PROFESOR"'",
     "nombre":     "Cálculo – G1",
     "bloques": [
       {"diaSemana": 1, "inicioMin": 540, "duracionMin": 90, "modalidad": "aula", "aulaId": "'"$AULA"'"},
       {"diaSemana": 4, "inicioMin": 900, "duracionMin": 60, "descansoMin": 15, "descansoEnMin": 30, "modalidad": "distancia"}
     ]}'
   ```

   ```json
   {"revision": {"errores": [], "conflictos": [], "avisosAula": [], "excesoDeHoras": null, "traslados": [], "horas": {"claseMin": 150, "descansoMin": 15}}, "semana": [], "disponibilidad": [], "maximoHoras": 30, "margenEntreSedesMin": 30}
   ```

   Lo que impide guardar: `errores`, `conflictos` y `excesoDeHoras`. Lo que
   solo avisa: `avisosAula`. Lo que pide confirmar: `traslados`. `semana`
   trae las clases que el profesor ya tiene. Al editar, añade
   `"exceptoGrupoId"` con el grupo que se cambia, para que no se compare
   consigo mismo.

3. Guárdalo con el mismo cuerpo:

   ```sh
   curl -X POST http://localhost:8080/api/v1/grupos -H "Content-Type: application/json" -d '{ …el mismo cuerpo… }'
   ```

   Si respondió `409` con `confirmacion`, repite con
   `"confirmarTraslado": true` al final del cuerpo. Si el horario cambia,
   vuelve a pasar por `revisar`: la revisión del servidor, dentro de la
   transacción, es la que manda.

Un bloque con descanso va así: clase desde `inicioMin` durante
`descansoEnMin`, luego el descanso de `descansoMin`, luego clase hasta
`inicioMin + duracionMin + descansoMin`.

### La disponibilidad de un profesor

Cada profesor puede declarar en qué sedes, días y horarios puede dar clase.
Es opcional: sin ella, puede en cualquier sede y a cualquier hora.

```sh
curl http://localhost:8080/api/v1/profesores/$PROFESOR/disponibilidad
```

```json
{"franjas":[{"sedeId":"01a28cd4-95f0-7eb5-8942-003fc31f837c","dias":[1,3],"inicioMin":600,"finMin":780},{"sedeId":"01a28cd5-2a1b-7c3d-9e4f-5a6b7c8d9e0f","dias":[1,3],"inicioMin":720,"finMin":780}]}
```

Cada franja es una sede, unos días y un tramo de horas. Puede repetirse la
misma hora en varias sedes: es válido, y el grupo decide en cuál. Varias
franjas del mismo día en la misma sede se suman. Un grupo tiene que caber en
la disponibilidad de **la sede de su grupo** —que pueda el martes, y que pueda
en Del Valle, no quiere decir que pueda el martes en Del Valle—.

```sh
curl -X PUT http://localhost:8080/api/v1/profesores/$PROFESOR/disponibilidad -H "Content-Type: application/json" -d '{
  "franjas": [
    {"sedeId": "'"$SEDE"'", "dias": [1, 2, 3, 4, 5], "inicioMin": 420, "finMin": 600},
    {"sedeId": "'"$OTRA_SEDE"'", "dias": [1, 3], "inicioMin": 600, "finMin": 720}
  ]}'
```

El `PUT` reemplaza toda la disponibilidad del profesor y devuelve la
guardada, del tramo más temprano al más tarde. Con `"franjas": []` el profesor
queda sin restricciones.

Si con la nueva algún grupo suyo de un ciclo que no ha terminado quedara con
una clase fuera, responde `409` con tipo `conflicto` y no guarda nada:

```json
{"error":{"tipo":"conflicto","mensaje":"No se guardó: 1 grupo quedaría fuera de la disponibilidad del profesor. Corrige su horario o amplia la disponibilidad.","errores":[{"campo":"franjas","mensaje":"«Inglés Intermedio – Semestral» en Del Valle: lunes de 18:00 a 20:00 y miércoles de 18:00 a 20:00."}]}}
```

Cada elemento de `errores` nombra un grupo, con su sede y las clases que
quedan fuera. Los grupos de ciclos terminados no cuentan.

Con disponibilidad capturada, `POST /grupos` y `POST /grupos/revisar` la
respetan: la sede del grupo tiene que ser de las suyas (si no, `422` con el
error en `profesorId`) y cada clase tiene que caber entera, descanso incluido
(si no, el error va en `bloques.N.diaSemana` o en `bloques.N.inicioMin`, y dice
cuándo sí puede ese día). En un ciclo terminado no se exige.

### Editar y borrar

```sh
curl -X PUT http://localhost:8080/api/v1/sedes/$SEDE -H "Content-Type: application/json" \
  -d '{"nombre": "Centro", "direccion": "Av. Principal 101"}'

curl -X DELETE http://localhost:8080/api/v1/grupos/$GRUPO     # 204, sin cuerpo
```

Lo que está en uso no se borra:

```json
{"error":{"tipo":"enUso","mensaje":"…","uso":{"grupos":3}}}
```

Antes de borrar, se puede preguntar qué lo usa:
`GET /profesores/{id}/dependencias`. El orden para deshacer todo es el
contrario al de crearlo: grupos, ciclos, materias, profesores, aulas y sedes.

### Consultar

```sh
curl "http://localhost:8080/api/v1/grupos?cicloId=$CICLO&dia=1"
curl "http://localhost:8080/api/v1/calendario?cicloId=$CICLO&profesorId=$PROFESOR"
curl "http://localhost:8080/api/v1/busqueda/grupos?sedeId=$SEDE&inicioDesde=08:00&inicioHasta=11:00&modalidad=aula"
curl http://localhost:8080/api/v1/grupos/colisiones
curl http://localhost:8080/api/v1/profesores/$PROFESOR/ciclos
```

### Excel

Devuelven el archivo `.xlsx`, para guardar con `curl -o`:

```sh
curl -o ciclo.xlsx http://localhost:8080/api/v1/ciclos/$CICLO/excel
curl -o profesora.xlsx "http://localhost:8080/api/v1/profesores/$PROFESOR/excel?ciclos=$CICLO"
```

El del profesor exige por lo menos un ciclo: los disponibles están en
`GET /profesores/{id}/ciclos`.

### Ajustes

```sh
curl http://localhost:8080/api/v1/configuracion
curl -X PUT http://localhost:8080/api/v1/configuracion -H "Content-Type: application/json" \
  -d '{"duracionCicloPorDefecto": "trimestral", "maximoHorasProfesor": 24, "margenEntreSedesMin": 45}'
```

### Vaciar la base

Borra todos los datos de una vez, en el mismo orden que el comando
`go run ./cmd/vaciar`, y conserva los ajustes globales. Por eso exige la
palabra:

```sh
curl -X POST http://localhost:8080/api/v1/datos/vaciar -H "Content-Type: application/json" \
  -d '{"confirmacion": "borrar"}'
```

```json
{"borrado": {"sedes": 3, "aulas": 6, "profesores": 7, "materias": 5, "ciclos": 5, "grupos": 20, "bloques_horario": 55}}
```

Con otra palabra responde `422` y no borra nada. **No tiene vuelta atrás.**

## Campos

Lo que se envía. Lo que se devuelve es lo mismo más `id`, `createdAt` y
`updatedAt`.

### Sede

| Campo | Tipo | Reglas |
|---|---|---|
| `nombre` | texto | Obligatorio, único. Hasta 200 caracteres. |
| `direccion` | texto | Hasta 300. |

### Aula

| Campo | Tipo | Reglas |
|---|---|---|
| `sedeId` | id | Obligatorio. |
| `nombre` | texto | Obligatorio, único dentro de la sede. Hasta 120. |
| `capacidad` | entero | Mayor que cero, o `null`. |
| `notas` | texto | |

### Profesor

| Campo | Tipo | Reglas |
|---|---|---|
| `nombres` | texto | Obligatorio. Hasta 120. |
| `apellidos` | texto | Obligatorio. Hasta 200. |
| `rfc` | texto | Obligatorio, único. 12 o 13 caracteres: 3 o 4 letras, 6 dígitos y 3 letras o dígitos. Se guarda en mayúsculas. |
| `email` | texto | Obligatorio, válido y único. Hasta 254. Se guarda en minúsculas. |
| `telefonos` | lista de texto | Cada uno, hasta 40 caracteres. |

### Disponibilidad

La de un profesor. Reemplaza toda la anterior.

| Campo | Tipo | Reglas |
|---|---|---|
| `franjas` | lista de franjas | Al menos una para restringir; vacía, el profesor puede en cualquier sede y a cualquier hora. |

### Franja

| Campo | Tipo | Reglas |
|---|---|---|
| `sedeId` | id | Obligatorio. |
| `dias` | lista de enteros | Al menos un día, de 1 (lunes) a 7 (domingo), sin repetir. |
| `inicioMin` | entero | Minutos desde medianoche. |
| `finMin` | entero | Mayor que `inicioMin`, y como máximo 1440. |

Las franjas pueden pisarse. Lo que se repite se guarda una vez.

### Materia

| Campo | Tipo | Reglas |
|---|---|---|
| `nombre` | texto | Obligatorio, único. Hasta 200. |
| `codigo` | texto | Opcional, único. Hasta 40. |
| `descripcion` | texto | |
| `color` | texto | `#rrggbb`, o vacío para que Classer le asigne uno. |

### Ciclo

| Campo | Tipo | Reglas |
|---|---|---|
| `nombre` | texto | Obligatorio. Hasta 120. |
| `duracion` | texto | `mensual`, `bimestral`, `trimestral`, `cuatrimestral`, `semestral` o `anual`. |
| `fechaInicio` | fecha | Obligatoria. |
| `fechaFin` | fecha | Obligatoria, no anterior al inicio. |
| `aceptarColisiones` | booleano | Solo al actualizar. Guarda aunque las fechas dejen clases pisándose. |

### Grupo

| Campo | Tipo | Reglas |
|---|---|---|
| `sedeId` | id | Obligatorio. Al editar se ignora: el grupo no cambia de sede. |
| `cicloId` | id | Obligatorio. |
| `materiaId` | id | Obligatorio. |
| `profesorId` | id | Opcional: un grupo puede quedar sin profesor. Si tiene disponibilidad capturada, la sede y cada clase tienen que caber en ella. |
| `nombre` | texto | Obligatorio, único dentro del ciclo y la sede. Hasta 160. |
| `notas` | texto | |
| `bloques` | lista de bloques | Al menos uno. |
| `confirmarTraslado` | booleano | Acepta las clases en sedes distintas demasiado seguidas, tras ver el aviso. |

### Bloque

Una clase semanal. El descanso no cuenta como hora de clase y ningún bloque
cruza la medianoche.

| Campo | Tipo | Reglas |
|---|---|---|
| `diaSemana` | entero | De 1 (lunes) a 7 (domingo). |
| `inicioMin` | entero | Minutos desde medianoche. |
| `duracionMin` | entero | De 15 a 720. |
| `descansoMin` | entero | Duración del descanso; 0 si no hay. |
| `descansoEnMin` | entero | Minutos de clase antes del descanso. Con descanso, al menos 15 antes y 15 después. |
| `modalidad` | texto | `aula` o `distancia`. |
| `aulaId` | id | Solo con `aula`, y de la sede del grupo. Con `distancia` no se envía. |

### Ajustes

| Campo | Tipo | Reglas |
|---|---|---|
| `duracionCicloPorDefecto` | texto | Las duraciones del ciclo. |
| `maximoHorasProfesor` | entero | De 1 a 80 horas de clase por semana, sumando todas sus sedes. |
| `margenEntreSedesMin` | entero | De 0 a 240 minutos entre clases en sedes distintas. Con 0 no avisa. |

### Lo que devuelven las consultas

Las listas y las vistas traen más que la entidad:

| Operación | Además de la entidad |
|---|---|
| `GET /profesores` | `horasMin` (minutos de clase por semana), `deUltimoCiclo` (si no hay ciclo activo con grupos suyos y son las del último terminado), `sedes` y `sedesDisponibles` (las sedes donde tiene disponibilidad capturada, por identificador; vacía si no la tiene), todo dentro de un objeto `profesor`. |
| `GET /materias` | `grupos`, el número de grupos. |
| `GET /ciclos` | `estado` y `porDefecto`. |
| `GET /grupos` | Un `resumen` —`nombre`, `materia`, `profesor`, `sede`, `ciclo`, `horario` (una línea, como «Lun y Mié 10:00–12:00 · Sáb 9:00–12:20»), `minutos` por semana, `estado`— y `aulas`, sus nombres. |
| `GET /profesores/{id}` | `carga` (igual que la lista, desglosada en `porMateria`), `grupos` y `colisiones`. |
| `GET /calendario` | `estado` del ciclo y `semana`: `clases` (cada una con su `bloque`, grupo, materia, profesor, sede, aula y color, y `enColision`), y los totales `porMateria`, `porProfesor` y `sedes`. |
| `GET /busqueda/{tipo}` | Las cinco listas, `profesores`, `sedes`, `materias`, `grupos` y `aulas`; solo la del tipo pedido trae resultados. |
| `GET /grupos/{id}` | `sede`, `ciclo`, `materia`, `profesor` (o `null`), `bloques` y `aulas`. |

`horario` de un grupo es un resumen en una línea, para leer; el horario
completo está en `GET /grupos/{id}`.

### La revisión

La devuelven `POST /grupos/revisar` y, dentro del error, los tipos
`conflicto` y `confirmacion`:

| Campo | Qué es |
|---|---|
| `errores` | Reglas que no pasa un bloque, con el campo y el mensaje. También una clase fuera de la disponibilidad del profesor, o el profesor que no puede en la sede del grupo (`profesorId`). |
| `conflictos` | Choques con clases que el profesor ya tiene, o entre dos bloques de este grupo. Impiden guardar. |
| `avisosAula` | Choques con clases que ya usan el aula. Solo advierten. |
| `excesoDeHoras` | `totalMin` y `maximoMin`, si el profesor quedaría por encima de su máximo. Impide guardar. |
| `traslados` | Clases en otra sede demasiado seguidas: `holguraMin` y la clase con la que choca. Piden confirmar. |
| `horas` | `claseMin` y `descansoMin` del horario propuesto. |

`POST /grupos/revisar` trae además `disponibilidad`: las franjas del profesor
en la sede del grupo (`diaSemana`, `inicio`, `fin`), día por día. Vacía si no
tiene capturada o si no puede en esa sede.

Cada choque apunta al bloque con `indiceBloque` —su posición en la lista
enviada— y trae la clase existente en `con`: su `bloque`, `grupoId`,
`grupoNombre`, `materiaNombre`, `sedeId` y `sedeNombre`.

Una `colision` (las de `GET /grupos/colisiones` y del tipo `colisiones`)
trae al `profesorId` con su nombre, el `diaSemana`, el tramo de `inicio` a
`fin` y las `clases` que compiten.
