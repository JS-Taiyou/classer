---
name: classer-api
description: Operate Classer's data through its local JSON API — create, read, edit and delete campuses (sedes), classrooms (aulas), teachers (profesores) with their availability, subjects (materias), terms (ciclos) and groups with their weekly schedules, plus the schedule review, the calendar, the advanced search, Excel exports, the global settings and emptying the database. Use when an agent has to read or change Classer's data from a shell or a script (curl, Python), when the user asks to fill, migrate, clean or inspect that data programmatically, or mentions the Classer API, /api/v1, or Classer in server mode. También para «la API de Classer», «llenar la base», «cargar datos reales», «vaciar la base» o operar Classer de forma agéntica.
---

# API local de Classer

Classer es la app de horarios de profesores de este repositorio. Corrida en
modo servidor expone una API HTTP en JSON que hace todo lo que hace la
interfaz. La referencia completa está en [`docs/API.md`](../../../docs/API.md)
y el servidor trae su propio índice: `GET /api/v1`.

## Antes de tocar nada

1. **Mira a qué base apunta.** El servidor usa la misma configuración que la
   aplicación de escritorio (`%APPDATA%\classer\config.json`), que suele ser la
   base **real** del usuario. Todo lo que sigue cambia esa base y no tiene
   vuelta atrás. Para pruebas, compila con `wails3 task build:server` y lanza
   el binario con `CLASSER_DB_DSN` apuntando a otra base.
2. **Pide permiso para lo destructivo**, aunque la operación sea de un solo
   `curl`: borrar, `POST /datos/vaciar` (borra todo) y los cambios masivos.
   Para vaciar hay que enviar `{"confirmacion": "borrar"}`: esa palabra es para
   una persona, no para saltársela un agente.
3. Nunca escribas la cadena de conexión ni una contraseña en un archivo del
   repositorio o en la salida.

## Arrancar y comprobar

```sh
wails3 task run:server            # o: wails3 task build:server && ./bin/classer-server.exe
curl http://localhost:8080/api/v1/estado
curl http://localhost:8080/api/v1  # el índice de operaciones
```

Si `estado` no responde, el servidor no está arrancado. No hace falta volver a
levantarlo si ya corre.

## Reglas que rompen los scripts

- **Solo `localhost` o `127.0.0.1`.** Por la IP de la red local responde `403`.
- **Cuerpos como JSON**, con `Content-Type: application/json` (`415` si no).
- **Un campo que no existe se rechaza** con `400` y su nombre: es un error de
  tipeo, no se ignora.
- **Las horas son minutos desde medianoche** (`480` = 8:00) y los días van de 1
  (lunes) a 7 (domingo). Las fechas son `AAAA-MM-DD`.
- **Una lista vacía llega como `[]`**; lo opcional, como `null`.
- **Los `PUT` reemplazan el objeto entero**: lo que se omite queda vacío.
- Un `404` con tipo `noEncontrado` es un id que no existe; con tipo
  `peticion`, una ruta que no es de la API.

## Cómo responder a cada error

Todo error llega como `{"error": {"tipo": "…", "mensaje": "…", …}}`.

| Estado y tipo | Qué hacer |
|---|---|
| `422 validacion` | Corrige los campos de `errores` (`campo` y `mensaje`). En `POST /grupos`, un error en `profesorId` o en `bloques.N.*` puede ser la disponibilidad del profesor: la sede no es de las suyas, o la clase cae fuera de lo que puede. |
| `422 referenciaInvalida` | Un `id` de la petición no existe: pide primero las listas y usa los ids reales. |
| `409 duplicado` | Ya hay otro con el mismo nombre, RFC, correo o código. |
| `409 enUso` | No se puede borrar: `uso` trae el conteo por tabla. Borra primero lo que lo usa, o pregunta. `GET …/{id}/dependencias` lo consulta sin borrar nada. |
| `409 conflicto` | El horario pisa una clase del profesor o se pasa de su máximo. Corrige el horario con la `revision` del error: **no se puede forzar**. Al guardar una disponibilidad, es que dejaría a un grupo fuera: `errores` nombra cada uno. |
| `409 confirmacion` | Repite la misma petición con `"confirmarTraslado": true`. |
| `409 colisiones` | Solo al cambiar las fechas de un ciclo. Repite con `"aceptarColisiones": true`, y avisa de que queda registrada en `GET /grupos/colisiones`. |
| `503 sinConexion` | No hay base configurada o no responde. |

## Orden para dar de alta

Las claves foráneas mandan. Un grupo necesita sede, ciclo, materia y —si
tiene profesor y aula— que existan:

1. `POST /sedes` → guarda `id`.
2. `POST /aulas` (`sedeId`), `POST /ciclos`, `POST /profesores`,
   `POST /materias` → guarda cada `id`.
3. Para un ciclo, `GET /ciclos/fecha-fin?inicio=…&duracion=…` propone el
   último día.
4. `GET /grupos/sugerir-nombre?sedeId=…&materiaId=…&cicloId=…` da el nombre
   que Classer propone (único por ciclo y sede).
5. `POST /grupos/revisar` con el grupo completo, sin guardarlo.
6. `POST /grupos` con el mismo cuerpo.

Para borrar, al revés: grupos, ciclos, materias, profesores, aulas y sedes.
Al borrar un profesor se lleva su disponibilidad.

## La disponibilidad de un profesor

Opcional. Sin ella, el profesor puede dar clase en cualquier sede y a cualquier
hora; `GET /profesores` lo dice en `sedesDisponibles` (vacía si no la tiene).
Si el usuario da los horarios de un profesor, captúralos **antes** de abrirle
grupos:

```sh
curl -X PUT http://localhost:8080/api/v1/profesores/<id>/disponibilidad -H "Content-Type: application/json" -d '{
  "franjas": [
    {"sedeId": "<id>", "dias": [1, 2, 3, 4, 5], "inicioMin": 420, "finMin": 600},
    {"sedeId": "<otro id>", "dias": [1, 3], "inicioMin": 600, "finMin": 720}
  ]}'
```

- Cada franja es una sede, unos días y un tramo, y puede repetirse la misma
  hora en varias sedes. El `PUT` reemplaza toda la disponibilidad.
- Con disponibilidad capturada, un grupo suyo tiene que caber en la de **la
  sede del grupo**: que pueda el martes y pueda en Del Valle no significa que
  pueda el martes en Del Valle.
- Si la nueva dejara a un grupo de un ciclo sin terminar fuera, responde
  `409 conflicto` sin guardar nada. No lo fuerces: corrige esos grupos o
  amplia la disponibilidad.

## Abrir un grupo con horario

```json
{
  "sedeId": "<id>", "cicloId": "<id>", "materiaId": "<id>", "profesorId": "<id>",
  "nombre": "Cálculo – G1",
  "bloques": [
    {"diaSemana": 1, "inicioMin": 540, "duracionMin": 90, "modalidad": "aula", "aulaId": "<id>"},
    {"diaSemana": 4, "inicioMin": 900, "duracionMin": 60, "descansoMin": 15, "descansoEnMin": 30, "modalidad": "distancia"}
  ]
}
```

- `profesorId` es opcional. `aulaId` solo va con `modalidad: "aula"` y debe
  ser de la sede del grupo.
- Un bloque con descanso: clase hasta `descansoEnMin`, el descanso de
  `descansoMin`, y clase hasta `inicioMin + duracionMin + descansoMin`. El
  descanso no cuenta como hora de clase.
- La revisión (`POST /grupos/revisar`) dice qué impide guardar (`errores`,
  `conflictos`, `excesoDeHoras`), qué solo avisa (`avisosAula`) y qué pide
  confirmar (`traslados`). `indiceBloque` apunta a la posición en la lista
  enviada y `con` trae la clase con la que choca.
- Al editar (`PUT /grupos/{id}`) el horario se reemplaza entero, y el grupo no
  cambia de sede. En `revisar`, añade `exceptoGrupoId` para que no se compare
  consigo mismo.
- Cuando cargues muchos grupos, revísalos y guárdalos de uno en uno: un
  choque con uno ya guardado solo aparece en el siguiente.

## Consultar

```sh
curl "http://localhost:8080/api/v1/grupos?cicloId=<id>&dia=1&vigentes=true"
curl "http://localhost:8080/api/v1/calendario?cicloId=<id>&profesorId=<id>"
curl "http://localhost:8080/api/v1/busqueda/grupos?sedeId=<id>&inicioDesde=08:00&modalidad=aula"
curl -o ciclo.xlsx "http://localhost:8080/api/v1/ciclos/<id>/excel"
curl -o horario.xlsx "http://localhost:8080/api/v1/profesores/<id>/excel?ciclos=<id>,<id>"
```

Los identificadores se sacan de las listas (`GET /sedes`, `GET /profesores`,
…) o de `GET /profesores/{id}/ciclos`, que trae los ciclos en los que un
profesor tiene grupos.

## Después de cambiar datos

Si la aplicación de escritorio estaba abierta, no se entera: hay que volver a
entrar a la vista para ver los cambios. Dile al usuario qué se cambió, con
los nombres y las cantidades, y qué quedó pendiente (colisiones sin resolver,
grupos sin profesor).
