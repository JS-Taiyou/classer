# Classer

Aplicación de escritorio que asiste en la asignación de horarios de profesores
de una institución con varias sedes. Está en construcción: la especificación
completa está en [`docs/SPEC.md`](docs/SPEC.md), con el plan por hitos.

- **Especificación completa:** [`docs/SPEC.md`](docs/SPEC.md)
- **Guía para trabajar en el proyecto (humanos y agentes):** [`AGENTS.md`](AGENTS.md)

## Qué hace hoy

- **Sedes y aulas:** alta, edición, búsqueda y borrado.
- **Profesores:** nombres, apellidos, RFC, correo y varios teléfonos. Cada uno
  muestra sus horas de clase por semana y las sedes donde imparte; su ficha
  desglosa las horas por materia y lista sus grupos por ciclo.
- **Materias:** con código, descripción y color; su ficha lista los grupos de
  cada sede, ciclo por ciclo.
- **Ciclos:** globales, con su estado (programado, activo o finalizado). Al
  crear uno se propone la fecha de fin a partir del inicio y la duración.
- **Grupos y horario:** se abren desde la ficha de una sede, con materia,
  profesor, ciclo y un editor de horario semanal (periodicidad, duración,
  descanso y aula por día). Mientras se captura, Classer avisa en vivo de los
  choques con las clases del profesor, de las aulas ocupadas y de las clases en
  sedes distintas muy seguidas, y muestra una vista previa de la semana. Un
  choque o pasarse del máximo de horas impide guardar.
- **Colisiones sin resolver:** cambiar las fechas de un ciclo se bloquea si
  deja clases del mismo profesor pisándose. Si sabes que lo arreglarás
  después, lo aceptas con un check y Classer te lo recuerda con un aviso en
  todos los listados, con el listado de profesores afectados y sus clases en
  rojo en la ficha de cada uno y en el calendario.
- **Calendario semanal:** lunes a domingo, de un ciclo, coloreado por materia,
  profesor o sede, con la leyenda de horas de cada uno. Se acota por sede,
  materia y profesor, se llega a él desde las fichas de profesor, sede, materia
  y grupo, y las clases que se pisan se ven en rojo, cada una al lado de la
  clase con que compite.
- **Exporte a Excel** de cada ciclo: una hoja por sede con sus grupos y una con
  todos los profesores y sus horas.
- **Ajustes globales:** duración de ciclo por defecto, máximo de horas por
  profesor por semana y margen entre sedes.

- **Búsqueda avanzada:** por profesores, sedes, materias, grupos o aulas,
  combinando sede, materia, profesor, ciclo, día, aula, modalidad, hora de
  inicio y horas por semana. Los grupos encontrados se ven en el calendario.

Están construidos los cuatro hitos del plan. Lo que sigue está en el roadmap de
[`docs/SPEC.md`](docs/SPEC.md).

## Stack

| Capa | Tecnología |
|---|---|
| Escritorio | Wails v3.1.0 (Go 1.27) |
| Interfaz | React 19, TypeScript, Vite 8, Tailwind CSS 4 |
| Componentes | shadcn/ui con base `ui-sdk` (Vercel UI SDK) |
| Backend | Go: GORM, migraciones con gormigrate |
| Base de datos | PostgreSQL (código portable a SQLite) |

## Requisitos

- Go 1.27 o superior
- Node.js 20.18 o superior y npm
- PostgreSQL: una base de datos propia y un usuario con permisos sobre ella
- En macOS, las Command Line Tools de Xcode
- La CLI de Wails v3: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`

## Primer arranque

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
   `~/Library/Application Support/classer/config.json` en macOS).

   En lugar de la pantalla también vale la variable de entorno `CLASSER_DB_DSN`,
   que tiene prioridad sobre el archivo.

3. Para verla con datos, carga la institución de demostración:

   ```sh
   go run ./cmd/seed
   ```

   Son datos inventados, con las fechas relativas a hoy: siempre hay un ciclo
   activo, uno por empezar y uno terminado. No sobrescribe una base con datos;
   para sustituirlos, añade `-reemplazar`.

4. Para generar el ejecutable:

   ```sh
   wails3 task build
   ```

5. Para generar el instalador de Windows (necesita [NSIS](https://nsis.sourceforge.io) en el PATH):

   ```sh
   wails3 task package
   ```

   Queda en `bin/classer-amd64-installer.exe`; instala Classer entre los
   programas, con atajos y desinstalador. En macOS y en Linux se compila en
   cada sistema; los comandos están en «Despliegue» de `docs/SPEC.md`.

## Comandos habituales

| Qué | Comando |
|---|---|
| Desarrollo con recarga | `wails3 task dev` |
| Compilar | `wails3 task build` |
| Instalador de Windows | `wails3 task package` → `bin/classer-amd64-installer.exe` |
| Datos de demostración | `go run ./cmd/seed` |
| Tests de Go | `go test . ./cmd/... ./internal/...` |
| Revisión estática de Go | `go vet . ./cmd/... ./internal/...` |
| Tipos del frontend | `cd frontend && npx tsc --noEmit` |
| Compilar el frontend | `cd frontend && npm run build` |
| Probar sin ventana nativa | `wails3 task run:server` y abrir <http://localhost:8080> |

Los tests de integración usan la base de datos indicada en `CLASSER_TEST_DSN` o
en `database.dsnPruebas` del archivo de configuración local. Debe ser una base
desechable cuyo nombre termine en `test`, porque los tests borran su contenido.
Sin ella, esos tests se omiten.

## Estructura

- `internal/domain`: modelos y tipos del dominio (español).
- `internal/scheduling`: lógica pura de horarios, solapes, ciclos, máximo de horas.
- `internal/store`: acceso a datos y migraciones.
- `internal/reports`: archivos exportados (el Excel de un ciclo).
- `internal/seed`: datos de demostración; `cmd/seed` es el comando que los carga.
- `internal/config`: configuración local.
- `*_service.go`, `conexion.go`, `main.go`: servicios expuestos a la interfaz.
- `frontend/src/features`: una carpeta por área funcional.
- `frontend/bindings`: generado por Wails; no se edita a mano.
- `.agents/skills`: skills para agentes (`shadcn` y `ui-sdk`).

## Licencia

MIT. El texto completo está en [`LICENSE`](LICENSE).
