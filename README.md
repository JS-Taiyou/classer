# Classer

**Asignación de horarios de profesores para una institución con varias sedes.**
Aplicación de escritorio que evita que un profesor quede en dos lugares a la
misma hora: mientras capturas el horario de un grupo, revisa en vivo sus choques
con las clases que ya tiene, con las aulas ocupadas y con su máximo de horas.

[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Wails](https://img.shields.io/badge/Wails-v3-DF0000?logo=wails&logoColor=white)](https://v3.wails.io)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)](https://react.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org)
[![Licencia](https://img.shields.io/badge/licencia-MIT-blue)](LICENSE)

**Español** · [English](README.en.md)

![Calendario semanal de Classer, con las clases de un ciclo coloreadas por materia](docs/img/calendario.png)

## El problema

Abrir los grupos de un periodo significa casar materias, profesores, aulas y
ciclos en varias sedes. Con decenas de grupos, una sola clase mal puesta deja a
un profesor con dos grupos a la misma hora, y el error suele verse cuando el
horario ya se repartió.

Classer reúne ese catálogo en un solo lugar y avisa del choque **mientras
ocurre**, con la regla exacta que lo provoca. Además guarda el historial: los
grupos pertenecen a ciclos, y los ciclos pasados se conservan.

## Qué hace

- **Catálogo.** Sedes con sus aulas, profesores, materias y ciclos, con alta,
  edición, búsqueda y borrado. Un borrado que dejaría datos colgados se bloquea
  y explica qué lo impide.
- **Grupos y horario.** Un grupo tiene materia, profesor, ciclo y un horario
  semanal: periodicidad, duración, descanso y aula (o clase a distancia), día
  por día. El nombre se sugiere a partir de la materia.
- **Revisión en vivo.** Al capturar, Classer marca en rojo lo que impide
  guardar —un choque con otra clase del profesor, una clase fuera de su
  disponibilidad, pasarse del máximo de horas— y en ámbar lo que solo avisa: un
  aula ocupada o dos clases en sedes distintas muy seguidas. El aviso aparece
  junto a la clase que lo provoca.
- **Disponibilidad del profesor.** Opcional: en qué sedes, días y horarios
  puede dar clase, capturada por sede en su ficha. Puede repetir una misma hora
  en varias sedes, pero solo valen los cruces que su disponibilidad admite a la
  vez en día y en sede. Sin ella, puede en cualquier sede y a cualquier hora.
- **Colisiones sin resolver.** Cambiar las fechas de un ciclo se bloquea si
  deja clases pisándose. Si sabes que lo arreglarás después, lo aceptas y
  Classer te lo recuerda hasta que lo hagas.
- **Calendario semanal.** Lunes a domingo, coloreado por materia, profesor o
  sede, con filtros por ciclo, sede, materia y profesor. Las clases que se
  pisan se pintan en rojo, cada una al lado de la que compite.
- **Ficha del profesor.** Sus horas por semana, sus sedes, su disponibilidad,
  sus grupos por ciclo y su calendario.
- **Búsqueda avanzada.** Combina sede, materia, profesor, ciclo, día, aula,
  modalidad, hora de inicio y horas por semana, y lleva los resultados al
  calendario.
- **Exportar a Excel.** Un ciclo completo —una hoja de profesores y una por
  sede— o el horario de un profesor, eligiendo los ciclos.
- **Claro u oscuro.** El tema se elige en el encabezado y Classer lo recuerda.
  Por defecto sigue al sistema, y en la aplicación de escritorio la barra de
  título de la ventana va a juego.
- **API local.** Corrida en modo servidor, Classer ofrece una API en JSON,
  solo para la propia máquina, con la que un script o un agente puede hacer
  todo lo que hace la interfaz.

## Capturas

| Ficha del profesor | Búsqueda avanzada |
|---|---|
| ![Ficha de una profesora: horas por semana, sedes, grupos por ciclo y su calendario](docs/img/profesor.png) | ![Búsqueda avanzada, con los filtros combinables y la tabla de resultados](docs/img/busqueda.png) |

El editor de horario, con la vista previa de la semana y la revisión en vivo:

![Editor de horario de un grupo, con la vista previa de la semana y la revisión del horario](docs/img/horario.png)

Y el mismo calendario del inicio, con el tema oscuro:

![Calendario semanal de Classer con el tema oscuro, con las clases coloreadas por materia](docs/img/calendario-oscuro.png)

## Cómo está hecho

| Capa | Tecnología |
|---|---|
| Escritorio | [Wails](https://v3.wails.io) v3.1: Go y la WebView nativa del sistema |
| Interfaz | React 19, TypeScript, Vite 8, Tailwind CSS 4 |
| Componentes | shadcn/ui con base `ui-sdk` |
| Backend | Go 1.27, GORM, migraciones con gormigrate |
| Base de datos | PostgreSQL (código portable a SQLite) |
| Reportes | [excelize](https://github.com/qax-os/excelize) |

```mermaid
flowchart LR
    UI["Interfaz<br/>React + TypeScript"] -- bindings generados --> S["Servicios<br/>*_service.go"]
    S --> SCH["scheduling<br/>lógica pura de horarios"]
    S --> DOM["domain<br/>modelos y reglas"]
    S --> ST["store<br/>GORM + migraciones"]
    S --> REP["reports<br/>Excel"]
    ST --> PG[(PostgreSQL)]
```

El backend resuelve y la interfaz solo acomoda: los colores, los choques y las
horas de la leyenda de un calendario salen ya calculados de Go; en TypeScript
solo hay geometría y texto, en funciones puras.

### Detalles de ingeniería

- **Núcleo de horarios puro.** `internal/scheduling` no toca la base ni la
  interfaz: solapes con descanso, conflictos entre ciclos que se solapan,
  máximo de horas, colisiones guardadas y disponibilidad por sede, cubiertos
  con tests de tabla.
- **Dos revisiones, y la que manda es la del servidor.** La revisión en vivo
  espera 250 ms entre cambios y descarta lo que llega tarde; al guardar, el
  backend **repite la revisión dentro de la transacción**, así que la interfaz
  nunca da por bueno lo que vio.
- **Errores con detalle.** Un error tipado viaja con sus errores por campo, con
  lo que impide borrar o con la revisión que lo causó, y la interfaz lo
  explica en el sitio.
- **Borrados a prueba de carrera.** Entre el conteo de dependencias y el
  borrado puede aparecer una fila nueva: la clave foránea lo impide y el error
  vuelve a explicar qué usa el elemento.
- **Capa de datos portable.** Sin SQL de un solo dialecto, para poder sumar
  SQLite después, y listas ordenadas con las reglas del español.
- **Un solo calendario.** La ficha del profesor, las de sede y materia, la
  lista de grupos y la búsqueda reutilizan el mismo componente.
- **Una sola lógica para la interfaz y para la API.** La API local llama a
  los mismos servicios que la interfaz: un horario se revisa igual venga de
  donde venga. Y sale de una tabla de operaciones, de la que también sale su
  propio índice.
- **Calidad automatizada.** Tests de integración contra una base de pruebas
  desechable, `go vet`, `staticcheck`, `modernize`, `go fix` y `tsc`, todos
  limpios antes de cada entrega.

## Empezar

### Requisitos

- Go 1.27 o superior
- Node.js 20.18 o superior y npm
- PostgreSQL: una base de datos propia y un usuario con permisos sobre ella
- En macOS, las Command Line Tools de Xcode
- La CLI de Wails v3: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`

### Primer arranque

1. Instala las dependencias del frontend:

   ```sh
   cd frontend && npm install
   ```

2. Ejecuta en modo desarrollo:

   ```sh
   wails3 task dev
   ```

   La primera vez, Classer no tiene base de datos configurada y muestra la
   pantalla de conexión. Pega ahí la cadena de conexión de PostgreSQL:

   ```text
   postgres://usuario:contraseña@servidor:5432/basedatos?sslmode=require
   ```

   Puedes probarla antes de guardarla. Al guardar, la aplicación crea el
   esquema por sí sola y recuerda la conexión en un archivo local fuera del
   repositorio (`%APPDATA%\classer\config.json` en Windows o
   `~/Library/Application Support/classer/config.json` en macOS). También vale
   la variable de entorno `CLASSER_DB_DSN`, que tiene prioridad sobre el
   archivo.

3. Para verla con datos, carga la institución de demostración:

   ```sh
   go run ./cmd/seed
   ```

   Son datos inventados —tres sedes, veinte grupos y sus horarios— con las
   fechas relativas a hoy: siempre hay un ciclo activo, uno por empezar y uno
   terminado. No sobrescribe una base con datos; para sustituirlos, añade
   `-reemplazar`.

   Para quedarte con la base vacía y capturar datos reales:

   ```sh
   go run ./cmd/vaciar
   ```

   Borra todos los datos de la base configurada —sedes, aulas, profesores,
   materias, ciclos, grupos y horarios— y conserva el esquema y los ajustes
   globales. Pide escribir `borrar` para confirmar; con `-si` no pregunta.

### Comandos habituales

| Qué | Comando |
|---|---|
| Desarrollo con recarga | `wails3 task dev` |
| Compilar | `wails3 task build` |
| Datos de demostración | `go run ./cmd/seed` |
| Vaciar la base de datos | `go run ./cmd/vaciar` |
| Tests de Go | `go test . ./cmd/... ./internal/...` |
| Revisión estática de Go | `go vet . ./cmd/... ./internal/...` |
| Tipos del frontend | `cd frontend && npx tsc --noEmit` |
| Compilar el frontend | `cd frontend && npm run build` |
| Probar sin ventana nativa | `wails3 task run:server` y abrir <http://localhost:8080>; ahí está también la API, en <http://localhost:8080/api/v1> |

Los tests de integración usan la base de datos indicada en `CLASSER_TEST_DSN` o
en `database.dsnPruebas` del archivo de configuración local. Debe ser una base
desechable cuyo nombre termine en `test`, porque los tests borran su contenido.
Sin ella, esos tests se omiten.

### Instaladores

En Windows, con [NSIS](https://nsis.sourceforge.io) en el PATH:

```sh
wails3 task package
```

Queda en `bin/classer-amd64-installer.exe`: instala Classer entre los
programas, con atajos y desinstalador. Con `INSTALL_SCOPE=user` se genera uno
que no pide permiso de administrador. En macOS y en Linux cada instalador se
compila en su propio sistema; los comandos están en «Despliegue» de
[`docs/SPEC.md`](docs/SPEC.md).

### API local

Para operar Classer desde un script o un agente —cargar datos, revisar
horarios, exportar— arráncala en modo servidor y usa su API:

```sh
wails3 task run:server
curl http://localhost:8080/api/v1/estado
```

Acepta lo mismo que la interfaz: altas, cambios y borrados de cada entidad,
grupos con su horario, calendario, búsqueda, Excel y ajustes. Solo responde a
la propia máquina, y usa la misma base que la aplicación de escritorio. La
referencia, con recetas de `curl`, está en [`docs/API.md`](docs/API.md).

## Estado

El plan de la especificación está completo: cimientos; profesores, materias y
ciclos; grupos con su editor de horario; calendarios; y búsqueda avanzada. A
eso se sumaron las colisiones sin resolver, la exportación del horario de
cada profesor, el tema claro u oscuro y la API local.

Está **desarrollada y probada en Windows 11**. Los instaladores de macOS y de
Linux están preparados, pero sin verificar.

Lo que sigue está en el [roadmap](docs/SPEC.md#13-roadmap-posterior): clonar los
grupos de un ciclo al siguiente, plantillas de horario por materia, varios
profesores por grupo, feriados y sugerencias automáticas de horario.

## Estructura

```
.
├── main.go, *_service.go    Servicios que la interfaz llama a través de los bindings
├── api*.go                  La API local del modo servidor, en JSON
├── internal/
│   ├── domain/              Modelos y tipos del dominio
│   ├── scheduling/          Lógica pura de horarios: solapes, ciclos, conflictos
│   ├── store/               Acceso a datos y migraciones
│   ├── reports/             Archivos de Excel
│   ├── seed/                Datos de demostración (el comando está en cmd/seed)
│   └── config/              Configuración local
├── frontend/
│   ├── src/features/        Una carpeta por área funcional
│   ├── src/components/      Calendario, editor de horario y controles compartidos
│   ├── src/lib/             Lógica de la interfaz, en funciones puras
│   └── bindings/            Generados por Wails; no se editan a mano
└── docs/                    Especificación, referencia de la API y capturas
```

## Documentación

- [`docs/SPEC.md`](docs/SPEC.md): especificación funcional completa, con las
  reglas de horarios y el plan por hitos.
- [`docs/API.md`](docs/API.md): la API local, operación por operación, con
  recetas de `curl`.
- [`AGENTS.md`](AGENTS.md): cómo está construido, los comandos y las reglas
  para cambiarlo.

## Licencia

MIT. El texto completo está en [`LICENSE`](LICENSE).
