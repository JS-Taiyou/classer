# Especificación de Classer

Aplicación de escritorio que asiste en la asignación de horarios de profesores.

- **Estado:** los cuatro hitos del plan hechos (ver §12), más las colisiones
  sin resolver, el exporte del horario de cada profesor, los instaladores de
  Windows (§14) y el tema claro u oscuro (§9.1). Desarrollada y probada en
  Windows; sin verificar en macOS ni en Linux.
- **Última actualización:** 2026-12-18.

Este documento es la fuente de verdad de *qué* debe hacer Classer. *Cómo* está
construido y qué reglas respetar al cambiarlo está en [`AGENTS.md`](../AGENTS.md).

---

## 1. Objetivo

Classer ayuda a una institución con varias sedes a abrir grupos, asignarles
profesor y horario, y **evitar que un profesor quede en dos lugares a la vez**.
Respeta un **máximo de horas** por profesor y avisa cuando le quedan clases en
sedes distintas a horas demasiado seguidas. Mantiene el historial: los grupos
pertenecen a ciclos, y los ciclos pasados se conservan. Cada ciclo se puede
llevar a **Excel**.

Fuera del alcance de la versión 1 (ver §13): varios profesores por grupo,
grupos de varias materias, feriados, sugerencias automáticas de horario.

## 2. Glosario

| Término | Significado |
|---|---|
| **Sede** | Campus o punto físico. Agrupa aulas y grupos. |
| **Aula** | Espacio físico de una sede. |
| **Profesor** | Quien imparte grupos. Puede dar clase en varias sedes. |
| **Materia** | Lo que se enseña. Da color a los grupos en el calendario. |
| **Ciclo** | Periodo con fecha de inicio y de fin en que se imparte un grupo. Es global: aplica a todas las sedes. |
| **Grupo** | Alumnos de una materia con un profesor y un horario, dentro de un ciclo y de una sede. |
| **Bloque** | Una reunión semanal de un grupo: un día, una hora de inicio, una duración y, opcionalmente, un descanso. |
| **Tramo ocupado** | Tiempo total que reserva un bloque, descanso incluido. |
| **Ajustes globales** | Reglas de toda la institución: duración de ciclo por defecto, máximo de horas por profesor y margen entre sedes. |

## 3. Decisiones tomadas

| Tema | Decisión | Por qué |
|---|---|---|
| Escritorio | Wails v3.1.0, template `react` | Estable desde oct-2026. Un binario por plataforma, con la interfaz en webview. |
| Interfaz | React 19, TypeScript, Vite 8, Tailwind 4 | Lo que exige la base de componentes elegida. |
| Componentes | shadcn/ui, base `ui-sdk` | Pedido explícito. Los componentes viven en el repo y son legibles para agentes. |
| Base de datos | PostgreSQL, con capa portable | En producción será una instancia Neon. El código evita SQL de un solo dialecto para poder sumar SQLite después. |
| Acceso a datos | GORM + gormigrate | Soporta ambos dialectos con un solo código; filtros dinámicos sencillos. |
| Nombres | Español en el dominio, inglés en lo técnico | 1:1 con este documento y con la interfaz. |
| Rutas | Hash (`#/sedes`) | Robustas con el esquema propio de la ventana. |
| Gestor de paquetes | npm | Valor por defecto del Taskfile de Wails. |
| Ciclos | **Globales**, no por sede | El calendario académico es de toda la institución. Un mismo ciclo vale en todas las sedes. |
| Máximo de horas | Global y configurable; **bloquea** guardar | Se pidió un tope. Al ser global, un solo ajuste sirve para todos; se cambia en Configuración. |
| Traslado entre sedes | No se descuenta tiempo; **solo avisa** y pide confirmar | Un profesor puede dar 10:00–12:00 en una sede y 12:00–13:00 en otra: es válido, pero conviene que el usuario lo sepa. |
| Exporte | Excel (`.xlsx`), desde la lista de ciclos | Formato pedido por el usuario para compartir e imprimir. |
| Datos de demostración | Seed con fechas relativas a hoy | Siempre hay un ciclo activo, uno por empezar y uno terminado, cualquier día que se cargue. |

**Consejo aplicado (duración por defecto del ciclo):** es un **ajuste global**.
Al ser los ciclos globales, una duración por sede no tendría sentido: un ciclo
tiene una sola duración. Se propone al crear un ciclo y cada ciclo puede usar
otra.

## 4. Modelo de datos

### 4.1 Tablas

| Tabla | Columnas | Integridad |
|---|---|---|
| `configuracion` | `duracion_ciclo_por_defecto`, `maximo_horas_profesor`, `margen_entre_sedes_min` | Una sola fila (`id = "global"`), creada por la migración; CHECKs de rangos |
| `sedes` | `nombre`, `direccion` | `nombre` único |
| `aulas` | `sede_id`, `nombre`, `capacidad`, `notas` | FK a `sedes`; `nombre` único por sede |
| `profesores` | `nombres`, `apellidos`, `rfc`, `email`, `telefonos` | `rfc` y `email` únicos |
| `materias` | `nombre`, `codigo`, `descripcion`, `color` | `nombre` y `codigo` únicos |
| `ciclos` | `nombre`, `duracion`, `fecha_inicio`, `fecha_fin` | `nombre` único; fin ≥ inicio |
| `grupos` | `sede_id`, `ciclo_id`, `materia_id`, `profesor_id`, `nombre`, `notas` | FKs; `nombre` único por ciclo y sede; `profesor_id` admite nulo |
| `bloques_horario` | `grupo_id`, `dia_semana`, `inicio_min`, `duracion_min`, `descanso_min`, `descanso_en_min`, `modalidad`, `aula_id` | FKs; CHECKs de §5 |
| `disponibilidad` | `profesor_id`, `sede_id`, `dia_semana`, `inicio_min`, `fin_min` | FKs a `profesores` y `sedes`, con borrado en cascada; única por profesor, sede, día y tramo (§7.2); CHECKs de rangos |

Además: `id` (UUID v7 en texto), `created_at` y `updated_at` en todas.

Reglas que no son claves foráneas y se comprueban en la aplicación:

- `nombre` de sede, materia y aula es único sin distinguir mayúsculas.
- El `rfc` del profesor se guarda en mayúsculas y el `email` en minúsculas, así
  la unicidad no depende de cómo se escriban.
- Los teléfonos se guardan como una lista JSON en una columna de texto: puede
  haber cuantos haga falta, o ninguno.
- El `color` de la materia es opcional. Si se indica, debe ser hexadecimal de
  seis dígitos (`#2563eb`) y se guarda en minúsculas.
- El `codigo` de la materia es opcional; escrito en blanco equivale a no tenerlo.

### 4.2 Campos del profesor

| Campo | Obligatorio | Se busca | Regla |
|---|---|---|---|
| Nombres | Sí | Sí | |
| Apellidos | Sí | Sí | |
| RFC | Sí | Sí | 12 o 13 caracteres: 3 o 4 letras, 6 dígitos y 3 letras o dígitos |
| Email | Sí | Sí | Tiene que ser una dirección de correo |
| Teléfonos | No | **No** | Cuantos haga falta; los renglones en blanco se descartan |

### 4.4 Tipos portables

| Concepto | Representación |
|---|---|
| Fecha | `domain.Date`, texto `AAAA-MM-DD` |
| Hora | Entero: minutos desde medianoche (0–1439) |
| Día de la semana | Entero ISO: 1 = lunes … 7 = domingo |
| Enum | Texto (`mensual`, `aula`, …) |

### 4.5 Por qué la modalidad está en el bloque

Un grupo puede dar clase en aula un día y a distancia otro. Como `modalidad` y
`aula_id` viven en `bloques_horario`, los **grupos mixtos no necesitan ninguna
migración**: solo falta exponerlos en la interfaz.

## 5. Reglas de horarios

Un bloque se define con: día, hora de inicio, duración de clase, y
opcionalmente duración del descanso y en qué minuto de clase se toma.

1. **El descanso no cuenta como hora de clase.** Una clase de 1.5 h con 30 min
   de descanso ocupa **2 h** en total.
2. **Fin del bloque** = inicio + duración + descanso.
3. **Regla de los 15 minutos:** el descanso se toma al menos 15 minutos de
   clase después de empezar y deja al menos 15 minutos de clase después.
4. Sin descanso no hay posición que indicar.
5. **Ningún bloque cruza la medianoche.**
6. Un bloque dura entre 15 minutos y 12 horas.
7. Un bloque a distancia no tiene aula. Un bloque en aula puede dejarla "por
   asignar".
8. Un grupo puede tener **varios bloques el mismo día** (mañana y tarde, por ejemplo).
9. El horario se repite **cada semana del ciclo**.

Cronología de un bloque con descanso:

```text
clase            descanso            clase
|───────────────|─────────|──────────────────|
inicio      inicio + en      + descanso       fin
```

Estas reglas están en `scheduling.ValidarBloque` y, como última línea de
defensa, en restricciones `CHECK` de la base de datos.

### 5.1 Editor de horario (diseño de interacción)

Es el punto donde el usuario describe el horario de un grupo. Un mismo control
tiene que servir tanto para "1 h de lunes a viernes" como para "5 h los sábados,
1 h los lunes y 2 h los miércoles, con almuerzo solo el sábado".

```text
Periodicidad   [ Lun–Vie ] [ Lun–Sáb ] [ Sáb ] [ Personalizado ]
               (activa y desactiva días)

[x] Duración distinta por día      ← apagado: un solo juego de controles
                                      para todos los días
                                 encendido: cada día tiene su propia fila

┌ Lunes ──────────────────────────────────────────────────────────────┐
│ Inicio [ 7:00 ]  Duración ●━━━━━━━━━━○━━━━  5 h   (30 min – 10 h)  │
│ Descanso ( ●)  ●━━━━━○━━━━━━━━  30 min   (5 – 120 min)             │
│ Tras ●━━━━━━━○━━━━━━━━  2 h 30 de clase                           │
│ ▓▓▓▓▓▓▓▓▓▓▓▓▓░░░░▓▓▓▓▓▓▓▓▓▓▓▓▓  7:00 – 8:30 clase · 8:30 – 9:00  │
│                                  descanso · 9:00 – 10:30 clase     │
│ [Aplicar a todos los días]                       5 h clase + 30 min │
└────────────────────────────────────────────────────────────────────┘
```

- **Duración:** deslizador de 30 min a 10 h en pasos de 15 min, con accesos
  rápidos (1 h, 1.5 h, 2 h, 3 h, 4 h, 6 h).
- **Descanso:** interruptor + duración de 5 a 120 min.
- **Posición del descanso:** deslizador en "minutos de clase transcurridos",
  entre 15 y (duración − descanso − 15). Se propone la mitad de la clase.
- **Aplicar a todos los días** copia la fila a los demás días activos.
- **Modalidad y aula:** global para el grupo, o por día. El aula por día
  necesita una fila por día: encender «Aula distinta por día» enciende también
  «Duración distinta por día», y este no se puede apagar mientras aquella siga
  encendida (se explica junto al interruptor).
- Siempre queda al menos un día activo.
- Si una clase se saldría del día al cambiar la hora de inicio, se acorta para
  terminar a las 24:00 en lugar de cruzar la medianoche.
- **Vista previa semanal** bajo el editor, con las clases que el profesor ya
  tiene y las colisiones en rojo. En pantallas muy anchas va a la derecha y se
  queda fija mientras se baja por el editor.

## 6. Ciclos

- Los ciclos son **globales**: no pertenecen a ninguna sede. Un mismo ciclo
  aplica a todas.
- Duraciones: mensual, bimestral, trimestral, cuatrimestral, semestral, anual.
- Al crear un ciclo, la duración por defecto es el ajuste global (ver §9.8) y
  se puede cambiar. `fecha_fin` se propone (mismo día, N meses después, menos un
  día) y se puede corregir.
- **Estado** (derivado, no se guarda): programado, activo o finalizado.
- Varios ciclos pueden solaparse (un curso intensivo dentro de un semestre, por
  ejemplo).

### 6.1 Ciclo preseleccionado al abrir grupo

1. El ciclo **activo** con el inicio más reciente.
2. Si no hay, el **próximo** en empezar.
3. Si no hay ninguno, el selector es obligatorio.

Siempre se puede cambiar.

## 7. Conflictos

**De profesor — bloquea guardar.**

Dos bloques chocan si caen el **mismo día de la semana** y sus **tramos
ocupados se solapan**. El tramo ocupado incluye el descanso: durante el
descanso el profesor sigue reservado. Dos bloques seguidos (uno termina cuando
empieza el otro) **no** chocan.

Solo se comparan grupos cuyos **ciclos se solapan en fechas**. Un grupo del
ciclo de septiembre y otro del ciclo de enero pueden usar la misma hora.

Se comparan los grupos del profesor en **todas las sedes**.

También se detecta un choque **entre bloques del mismo grupo**.

**De aula — solo advierte.** Misma regla, por aula.

**Máximo de horas — bloquea guardar.** Si al abrir o mover un grupo el profesor
queda, alguna semana del ciclo, por encima del máximo de horas (ajuste global,
ver §9.8), no se puede guardar. El cálculo es el de §8.

**Clases en sedes distintas muy seguidas — avisa y pide confirmar.** Dos clases
del mismo profesor, el mismo día, en sedes distintas, con menos minutos libres
entre una y otra que el **margen entre sedes** (ajuste global, 30 min por
defecto). Por ejemplo: de 10:00 a 12:00 en una sede y de 12:00 a 13:00 en otra.
No se descuenta tiempo de traslado de ningún sitio: el usuario decide si
continúa. Dos clases que ya se pisan no generan este aviso (son un conflicto).

**Colisiones sin resolver.** Una *colisión* es un choque ya guardado: dos o
más clases del mismo profesor que se pisan el mismo día y cuyos ciclos se
solapan. Al abrir o editar un grupo no puede quedar ninguna, porque el choque
bloquea guardar. Sí puede aparecer al **cambiar las fechas de un ciclo** que ya
tiene grupos, cuando con ellas el ciclo pasa a solaparse con otro:

- El cambio **se bloquea**. El diálogo muestra, por profesor, las clases que
  se pisarían, con día, hora, grupo, sede y ciclo.
- Con el check **«Sé que esto ocasiona problemas pero lo solucionaré más
  tarde»** el ciclo se guarda y las colisiones quedan como *sin resolver*.
  Cambiar solo el nombre, o unas fechas que no pisan nada nuevo, no lo pide.
- El aviso de colisiones sin resolver (§9.10) se mantiene en todas las vistas
  generales hasta que se corrigen: editando alguno de los grupos implicados o
  devolviendo al ciclo sus fechas.
- Si varias clases se pisan en cadena (A pisa a B y B pisa a C), cuentan como
  una sola colisión, con todas sus clases.

**Quién manda:** el backend valida al guardar y es la autoridad. La interfaz
avisa en vivo mientras se edita.

### 7.1 Mensaje de colisión

Junto al día afectado:

> ⚠ Este profesor no es compatible con este horario porque ya tiene asignada
> la clase `Matemáticas I – G1`

El icono abre un popover con el **día y la hora en rojo**, y la materia y la
sede:

```text
Miércoles 7:00 – 9:00
Matemáticas I · Sede Norte
```

### 7.2 Disponibilidad del profesor

Cada profesor puede declarar **en qué sedes, días y horarios puede dar clase**.
Se capta en su ficha (§9.4), **por sede**: de cada sede, una lista de franjas
con sus días de la semana y un tramo de horas. Es semanal, sin fechas: vale
para cualquier ciclo.

**Es opcional.** Un profesor sin disponibilidad capturada puede dar clase en
cualquier sede y a cualquier hora; para él nada cambia.

Con disponibilidad capturada, **un grupo tiene que caber en ella**, y
**bloquea guardar**:

- **La sede del grupo** tiene que ser una de las sedes donde el profesor tiene
  al menos una franja. Si no, el error es del grupo, no de una clase: se le
  asignó una sede en la que no puede dar clase.
- **Cada clase** tiene que caber entera —descanso incluido— en la
  disponibilidad de **ese día** en **la sede del grupo**.

Lo de una sede no tiene nada que ver con lo de otra:

- **Puede haber traslapes.** Un profesor puede decir que trabaja de lunes a
  viernes de 7:00 a 10:00 en dos sedes. Es válido, y la clase que se le asigne
  decide en cuál: una clase solo cuenta con la disponibilidad de la sede de su
  grupo.
- **Los cruces no son libres.** Que pueda los lunes y los martes, y que pueda
  en dos sedes, no significa que cualquier combinación valga: solo las que su
  disponibilidad admite a la vez en día y en sede. Si puede en Centro los
  lunes y en Del Valle los martes, el lunes en Del Valle no vale.

Varias franjas del mismo día en la misma sede **se suman**: las que se tocan o
se pisan se funden en el tiempo disponible, así que una clase puede abarcar dos
franjas pegadas. Lo que importa es el tiempo disponible, no cómo se capturó.

Los **ciclos terminados son historial**: no se exige disponibilidad a sus
grupos ni cuentan al cambiarla.

**Cambiar la disponibilidad.** Al guardar se reemplaza toda la del profesor.
Si con la nueva algún grupo suyo de un **ciclo que no ha terminado** quedara
con una clase fuera, **no se guarda nada** y el diálogo nombra cada grupo que
lo impide, con su sede y sus clases. Así nunca hay datos que contradigan la
disponibilidad: se corrige antes el horario de esos grupos o se amplia la
disponibilidad.

Lo demás sigue igual: las colisiones (§7), el máximo de horas y los traslados
se revisan con o sin disponibilidad.

Está en `scheduling.FueraDeDisponibilidad` (al revisar un horario) y
`scheduling.GruposFueraDeDisponibilidad` (al cambiar la disponibilidad).

## 8. Horas por semana

- Son **horas de clase**, sin descansos.
- Se suman los grupos del profesor en los ciclos **activos hoy**, en todas sus
  sedes.
- Cada semana solo cuentan los ciclos que la contienen. Dos ciclos cortos que
  conviven con uno largo **no se suman entre sí** si nunca coinciden en el
  calendario: en enero pesa lo de enero, en marzo lo de marzo.
- Para el máximo de horas se revisa **cada semana del ciclo** del grupo que se
  guarda, no solo la de hoy: un grupo de todo el semestre no puede colarse por
  empezar en una semana tranquila.
- Si no hay ningún ciclo activo, se muestran las del último ciclo, atenuadas.

## 9. Vistas

### 9.1 Marco

Barra lateral: Sedes, Profesores, Materias, **Ciclos**, Grupos, Calendario,
Búsqueda avanzada y **Configuración**. Encabezado con el estado de la base de
datos y el **tema**.

El tema es claro, oscuro o el del sistema. Por defecto es el del sistema, y lo
sigue si cambia mientras la aplicación está abierta. Se elige en el encabezado
y Classer lo recuerda. Con él cambia toda la interfaz y, en la ventana nativa,
el fondo y la barra de título: la ventana nace ya con el tema guardado y, en
Windows y en macOS, la barra cambia además al instante. En Linux la barra de
título toma el tema elegido al volver a abrir la aplicación. La pantalla de
conexión usa el tema guardado, aunque ahí no se ofrece el control.

### 9.2 Sedes

- Lista con búsqueda, alta, edición y borrado.
- Cada sede abre su **ficha**, con los botones **Abrir grupo** y **Calendario**
  y las pestañas **Aulas** y **Grupos**. Los ciclos no están aquí porque son
  globales (ver §9.7).
- **Abrir grupo vive aquí**, porque los grupos dependen de la sede. El botón
  está en la cabecera de la ficha y en cada fila de la lista de sedes.
- La pestaña **Grupos** lista los del ciclo que se elija (por defecto el activo
  y, si hoy no hay ninguno, el último que terminó) y permite editarlos y
  borrarlos.
- No se puede borrar una sede con aulas o grupos: se explica qué lo impide.

### 9.3 Abrir grupo

1. **Datos:** materia, profesor (opcional: «Sin asignar»), nombre del grupo
   (sugerido `Materia – G n`, que se actualiza hasta que se escribe a mano) y
   el ciclo.
2. El ciclo aparece **en gris** con el preseleccionado. Una **palomita** lo
   convierte en selector; junto a él, un botón **Nuevo ciclo** por si ninguno
   sirve: el ciclo que se cree queda elegido para el grupo. Al **editar** un
   grupo el ciclo es un selector desde el principio.
3. **Horario:** el editor de §5.1, con la vista previa y las colisiones.
4. **Aula:** global o por día.

**La disponibilidad del profesor** (§7.2) se revisa en vivo como lo demás:

- En el selector de profesor, quien tiene disponibilidad capturada y no
  incluye esta sede se distingue con «sin disponibilidad en esta sede». Si se
  elige, el error aparece bajo el selector y la revisión lleva a su ficha para
  capturarla.
- Una clase de un día o a una hora en que el profesor no puede se marca en
  rojo, como una colisión, y el motivo dice cuándo sí puede ese día en esa
  sede.
- La vista previa sombrea las horas en que el profesor puede en la sede del
  grupo.

Guardar queda deshabilitado mientras haya una colisión de profesor, una clase
inválida o fuera de su disponibilidad, un profesor que no puede en esta sede,
o el profesor quede por encima de su máximo de horas, y junto a los botones se
dice por qué. El aula ocupada y los traslados solo avisan y no impiden
guardar. Al guardar manda el backend: si hay traslados sin confirmar, pide
confirmar y luego guarda.

### 9.4 Profesores

Campos: **Nombres, Apellidos, RFC, email y Teléfonos** (ver §4.2). Todos son
obligatorios salvo los teléfonos, que admiten varios; todos se pueden buscar
salvo los teléfonos.

- Lista de tarjetas: nombre, **horas por semana** y las sedes donde imparte.
- Al abrir: sus datos, las horas por semana con su desglose por materia, las
  sedes, su **disponibilidad**, sus grupos de los ciclos que no han terminado,
  agrupados por ciclo; y su **calendario semanal coloreado por materia** (§11),
  con la leyenda de horas por materia, un selector de ciclo y los botones
  **Exportar a Excel** (§9.9) y **Ver en el calendario**.
- **Disponibilidad** (§7.2): una tarjeta lista, por sede, sus franjas —«Lun y
  Mié · 10:00 – 13:00»—. Sin ninguna dice que puede en cualquier sede y a
  cualquier hora. **Capturar disponibilidad** (o **Editar disponibilidad**)
  abre un diálogo con una fila por franja: sede, días y hora de inicio y de
  fin, con **Agregar horario**. Puede repetirse una misma hora en varias
  sedes. Al guardar se reemplaza todo; sin filas, el profesor queda sin
  restricciones. Si con lo capturado algún grupo de un ciclo que no ha
  terminado quedara fuera, no se guarda y el diálogo los nombra.
- Si tiene **colisiones sin resolver** (§7), la ficha lo dice arriba, en rojo,
  con cada choque y sus clases (§9.10).

### 9.5 Materias

- Lista con búsqueda. Cada materia abre sus grupos por sede, en el ciclo que se
  elija (por defecto el activo), y un botón **Calendario**.

### 9.6 Grupos

- Lista global con búsqueda y filtros rápidos (sede, materia, profesor, ciclo,
  día). Botón **Ver en calendario**: abre el calendario del ciclo elegido con
  los grupos de la lista; por eso pide elegir un ciclo concreto. Cada grupo
  lleva además su propio acceso al calendario.
- Cada grupo abre su **ficha**: horario semanal en una tabla (día, horario con
  el descanso, modalidad, aula, duración) y sus datos, con enlaces a la sede,
  el ciclo, la materia y el profesor. Botones Editar, Ver calendario y
  Eliminar.
- Se puede editar todo un grupo menos la sede (el grupo nace en una sede; para
  cambiarlo de sede hay que volver a abrirlo), incluido el ciclo. El borrado se
  pide confirmar y se lleva el horario.

### 9.7 Ciclos

Son globales: una sola lista para toda la institución.

- Lista con el estado visible (programado, activo o finalizado), del más
  reciente al más antiguo. Si hay varios activos, se señala cuál se toma por
  defecto al abrir un grupo.
- Alta, edición y borrado. No se puede borrar un ciclo con grupos: se explica
  qué lo impide.
- En el alta y en la edición, la duración propuesta es el ajuste global y el
  inicio, hoy. La fecha de fin se **propone** a partir del inicio y la duración
  (§6) cada vez que cambian; la que el usuario escribe a mano se respeta hasta
  entonces. Al editar, la fecha guardada cuenta como escrita a mano.
- **Exportar a Excel** en cada fila (ver §9.9).
- Si unas fechas nuevas dejan clases del mismo profesor pisándose, el guardado
  se bloquea y el diálogo las explica; con un check se acepta y quedan como
  colisiones sin resolver (§7).

### 9.8 Configuración

Ajustes globales, para toda la institución:

| Ajuste | Por defecto | Efecto |
|---|---|---|
| Duración de ciclo por defecto | Mensual | La que se propone al crear un ciclo |
| Máximo de horas por semana | 30 | Tope de horas de clase por profesor, sumando todas sus sedes. Bloquea guardar (ver §7) |
| Margen entre sedes | 30 min | Menos minutos libres que esto entre dos clases en sedes distintas provoca el aviso. Con 0 se apaga |

### 9.9 Exportar un ciclo a Excel

Desde la lista de ciclos. En la aplicación de escritorio se guarda con el
diálogo del sistema, proponiendo `Classer - <ciclo>.xlsx`.

El libro tiene una primera hoja de **Profesores** y **una hoja por sede**:

- **Hoja de Profesores:** va primero, y el libro abre en ella. Todos los
  profesores, con correo, teléfonos, las sedes y los grupos que tienen en ese
  ciclo y la columna **Total de horas asignadas** (sus horas de clase por
  semana del ciclo). Los que no tienen grupos aparecen con 0. Cada profesor
  ocupa una sola fila aunque dé clase en varias sedes: sus horas se suman.
- **Hoja de sede:** un grupo por fila, con `Grupo`, `Materia`, `Profesor` y una
  columna por día de lunes a domingo. Cada celda trae el horario (`10:00–12:00`)
  y, debajo, el aula (o "A distancia") y el descanso si lo hay. Un grupo con dos
  reuniones el mismo día las muestra las dos. La última columna, **Horas de
  clase**, son las horas semanales del grupo, y al pie va el total de la sede.
  Se ordena por materia y luego por grupo.

Los descansos no cuentan como horas de clase, igual que en el resto de la app.
El RFC no se exporta: es un dato fiscal que no hace falta para repartir
horarios.

**El horario de un profesor** se exporta desde su ficha, con **Exportar a
Excel**, junto a su calendario. Abre un diálogo con los ciclos en los que
tiene grupos: los **activos** vienen marcados, y los demás (terminados o por
empezar) se listan abajo para agregarlos. Se quitan o se ponen a voluntad,
pero hace falta elegir por lo menos uno. El archivo se propone como
`Classer - Horario de <profesor>.xlsx` y trae una hoja de **Resumen** (el
profesor y, de cada ciclo, sus fechas y sus horas de clase por semana) y **una
hoja por ciclo elegido**: una fila por clase, con `Día`, `Inicio`, `Fin`,
`Grupo`, `Materia`, `Sede`, `Aula` (o "A distancia") y **Horas de clase**,
ordenadas por día y por hora, con el total de la semana al pie. Las horas de
varios ciclos no se suman entre sí: son de semanas distintas.

### 9.10 Aviso de colisiones sin resolver

Mientras haya colisiones sin resolver (§7), todas las vistas generales —los
listados de sedes, profesores, materias, ciclos y grupos, y el calendario—
llevan una franja de aviso bajo el encabezado: **«N colisiones sin resolver»**,
qué significa y un botón **Solucionar**.

- El botón abre un modal con un listado de **profesores** en esa situación:
  cuántas tiene cada uno y una muestra de sus choques (día y hora en rojo,
  grupos, sedes y ciclos).
- Cada profesor lleva directo a **su ficha**. Ahí la lista en rojo da cada
  choque con sus clases, y cada clase lleva a editar su grupo; el calendario de
  la ficha pinta en rojo las dos o más clases que compiten por el mismo
  horario (§11).
- El aviso se actualiza al cambiar de página y al guardar un ciclo o borrar un
  grupo; desaparece cuando se corrige la última colisión.
- No aparece en fichas, formularios, ni en Configuración ni en Búsqueda
  avanzada.

## 10. Búsqueda

**De entidad.** Dentro de cada lista, al escribir. No distingue mayúsculas ni
acentos.

**Avanzada.** Una página con un constructor de filtros combinables (Y), según
qué se busca:

| Se busca | Filtros |
|---|---|
| Profesores | sede, materia, día, ciclo, aula, horas por semana (mín–máx) |
| Sedes | materia, profesor, día, ciclo |
| Materias | sede, profesor, día, ciclo |
| Grupos | sede, materia, profesor, ciclo, día, modalidad, aula, hora de inicio, horas por semana |
| Aulas | sede, día, ciclo |

Ejemplos que deben poder responderse: "profesores que dan clase en Sede Norte",
"sedes donde se imparte Matemáticas I", "grupos con clase los lunes".

Los resultados van en tabla y, cuando son grupos, pueden verse **en el
calendario**.

Cómo se entiende cada filtro:

- Se buscan siempre **grupos que tienen al menos una clase** que cumpla día,
  aula, modalidad y hora de inicio, además de su sede, materia, profesor y
  ciclo. Los filtros de clase se refieren a la **misma** clase: «los lunes a
  partir de las 15:00» pide una clase que cumpla las dos cosas.
- El ciclo es un ámbito: «En curso y próximos» (por defecto), «Todos los
  ciclos» o uno concreto.
- El aula se elige después de la sede, porque los nombres de aula solo son
  únicos dentro de una sede.
- **Horas por semana** de un resultado son las de la semana con más clases
  entre los grupos que cumplen los filtros: dos ciclos que no se solapan no
  suman. El filtro de horas (mínimo y máximo) se aplica a esa cifra y solo
  existe para profesores y para grupos.
- Los filtros que aplican dependen de lo que se busca (la tabla de arriba); los
  demás no se envían aunque sigan escritos.
- Cada resultado lleva sus enlaces: el profesor, la sede o la materia a su
  ficha; el grupo a la suya y, con el botón **Ver en calendario**, todos los
  grupos encontrados al calendario de su ciclo. Hace falta que sean de un solo
  ciclo; si abarcan varios, el botón lo explica.
- Lo que sale de cada tipo: profesores con sus grupos, sus horas y sus sedes;
  sedes y materias con sus grupos y sus horas; grupos como en su lista; aulas
  con su sede, su capacidad, los grupos que las usan y su ocupación semanal.

## 11. Calendario semanal

**Un solo componente, reutilizable** en todos los casos:

- Lunes a domingo. Los días sin clase se ven atenuados.
- Color por materia, con la opción de colorear por profesor o por sede. La
  leyenda lleva, con su color, las horas de clase de cada materia, profesor o
  sede. Una materia usa su propio color; profesores, sedes y materias sin color
  reciben colores de una paleta fija, distintos entre sí dentro de cada
  calendario. El rojo queda reservado para las colisiones.
- Cada bloque muestra el grupo y el aula, y repite el profesor o la sede solo
  cuando en la semana hay más de uno (o de una): en la ficha de un profesor no
  se repite su nombre en cada bloque, y si da clase en varias sedes, cada
  bloque dice en cuál es. La sede va al final, después del aula, porque en una
  clase de una hora no cabe todo. Coloreando por profesor, su nombre es el
  título del bloque y va siempre. El descanso se distingue dentro del bloque.
  Al pasar el puntero aparece un aviso con el detalle completo (horario, grupo,
  materia, profesor, sede y aula, o que es a distancia), y un clic abre la
  ficha del grupo.
- Las clases de una **colisión sin resolver** (§7) se pintan claramente en
  **rojo**: las dos o más que compiten por el mismo horario se reconocen de
  un vistazo. Cuando el choque cruza dos ciclos y el calendario muestra uno
  solo, la clase del otro ciclo se dibuja también, en rojo punteado y con su
  ciclo en el detalle, para que se vean juntas. Esas clases añadidas no
  cuentan en la leyenda de horas.
- Selector de ciclo (para ver el historial) y filtros compuestos: sede,
  materia y profesor. Los filtros viajan en la dirección (`#/calendario?sede=…`),
  así que se pueden compartir y las demás páginas traen los suyos. Sin ciclo
  en la dirección se muestra el que se toma por defecto; si se llega con unos
  grupos concretos (de una búsqueda o de la ficha de un grupo), el ciclo en
  que hay alguno de ellos.
- La semana ocupa lo que queda de ventana y se desplaza por dentro; las horas
  abarcan de las clases, con una de aire, y nunca menos de 7 a 21.

Se llega a él desde el detalle del profesor (que lo trae incrustado), desde
**Calendario** en la ficha de sede y de materia y en la lista de sedes, desde
la lista y la ficha de grupos y desde el formulario de un grupo ya guardado,
y desde la Búsqueda avanzada (H4).

## 12. Hitos y criterios de aceptación

### H0 — Cimientos ✓ hecho

- Proyecto Wails con React 19, Tailwind 4 y shadcn/ui sobre `ui-sdk`.
- Esquema completo de las ocho tablas, migrado, con claves foráneas y CHECK.
- Lógica de horarios con tests: regla de los 15 minutos, descanso fuera de la
  hora de clase, solapes (incluido el descanso), horas semanales por semana
  real, máximo de horas, aviso de traslado entre sedes, estado de ciclo, ciclo
  por defecto.
- Marco de la aplicación y pantalla de conexión.
- **Sedes y Aulas**: alta, edición, borrado, búsqueda y bloqueo de borrado en uso.
- **Configuración global**: duración de ciclo por defecto, máximo de horas y
  margen entre sedes.
- **Ciclos**: lista con estado y **exporte a Excel** (hoja por sede y hoja de
  profesores con horas).
- **Datos de demostración** (seed) con autocomprobación.

### H1 — Profesores, Materias y Ciclos ✓ hecho

- CRUD de las tres entidades. Profesores con los campos de §4.2.
- Profesores muestra horas por semana y sedes.
- Alta de ciclos, con estado y fecha de fin propuesta.
- Aceptación: cada entidad se crea, edita, busca y borra; un profesor sin
  grupos se puede borrar y uno con grupos no; el RFC y el correo no se repiten.

Además de lo previsto:

- La ficha del profesor desglosa las horas por materia y lista sus grupos por
  ciclo (los de los ciclos que no han terminado).
- La ficha de la materia lista sus grupos por sede, con un selector de ciclo.
- El color y el código de la materia son opcionales; el color se valida.
- El borrado bloqueado explica cuántos grupos lo impiden, en las tres entidades.

### H2 — Abrir grupo y editor de horario ✓ hecho

- Formulario de §9.3, con el ciclo en gris y la palomita.
- Editor de §5.1: duración distinta por día, descansos distintos y posición.
- Detección de conflictos en vivo y mensaje de §7.1.
- Máximo de horas (bloquea) y aviso de traslado entre sedes (pide confirmar).
- Aceptación: **no** se puede guardar un grupo que pise a otra clase del
  profesor; se puede con un hueco entre clases; el mensaje nombra al grupo, la
  materia y la sede; el mismo horario sí se acepta en un ciclo que no se solapa;
  un grupo que deje al profesor por encima de su máximo no se guarda; dos
  clases pegadas en sedes distintas avisan y, al confirmar, sí se guardan.

Además de lo previsto:

- El aviso de aula ocupada, que solo avisa, con el grupo que la usa.
- Lista global de grupos con filtros, ficha del grupo y edición, y la pestaña
  **Grupos** de la sede.
- «Nuevo ciclo» desde el formulario del grupo.
- Un resumen de la revisión (máximo del profesor, choques, traslados, aulas)
  junto a la vista previa.
- La revisión en vivo excluye al propio grupo cuando se está editando.
- **Colisiones sin resolver** (§7 y §9.10): cambiar las fechas de un ciclo se
  bloquea si deja clases del mismo profesor pisándose; con el check se guarda
  y queda el aviso en todas las vistas generales, con el listado de profesores
  y las clases en rojo en la ficha de cada uno.

### H3 — Calendarios ✓ hecho

- Componente de §11 y sus entradas desde profesor, sede y materia.
- En el calendario del profesor, las clases de una colisión sin resolver se
  pintan en rojo (§11), junto con la clase del otro ciclo con que se pisan.
- Aceptación: el calendario del profesor colorea por materia y suma bien las
  horas; el de una sede y el de una materia muestran sus grupos en 7 días; con
  colisiones sin resolver, las clases que compiten se distinguen en rojo.

Además de lo previsto:

- Se colorea también por profesor y por sede, con las horas de cada uno en la
  leyenda.
- La semana del calendario general llena la ventana y se desplaza por dentro,
  con el encabezado de días y el callejón de horas fijos.
- El calendario llega con filtros en la dirección y con «Quitar filtros».
- La lista en rojo de la ficha del profesor se queda: es lo que lleva directo
  a editar cada grupo, que es donde se corrige un choque.
- La vista previa del editor de horario comparte con el calendario cómo se
  acomodan las clases que se pisan.
- Las materias sin color y las sedes y profesores reciben colores de una
  paleta, distintos dentro de cada calendario; el rojo se reserva para las
  colisiones y la materia de demostración que lo usaba cambió de color.

### H4 — Búsqueda avanzada ✓ hecho

- Constructor de filtros de §10 y "ver en calendario".
- Aceptación: los tres ejemplos de §10 devuelven lo esperado.

Además de lo previsto:

- Los filtros aplicados se ven como etiquetas que se quitan una a una.
- Las horas por semana no se suman entre ciclos que no se solapan: se toma la
  semana con más clases.
- Un rango al revés (mínimo mayor que máximo) se avisa junto a su campo.
- La tabla de grupos de la lista global ensanchaba la ventana en un monitor
  común; ahora se desplaza por dentro, como todas las tablas anchas.

### H5 — Disponibilidad del profesor ✓ hecho

- Captura por sede en la ficha del profesor (§9.4), en la tabla
  `disponibilidad`.
- La regla de §7.2 al abrir o editar un grupo y al cambiar de profesor.
- Aceptación: quien no la tiene capturada puede en cualquier sede y a cualquier
  hora; con ella, un grupo suyo en otra sede no se guarda (error en el
  profesor), ni una clase de un día o a una hora en que no puede (error en la
  clase, que dice cuándo sí); dos franjas pegadas del mismo día suman; lo que
  puede en otra sede no cuenta; un grupo de un ciclo terminado se libra; con
  disponibilidad capturada las colisiones y los traslados siguen revisándose;
  y capturar una disponibilidad que deja fuera a un grupo de un ciclo sin
  terminar no guarda nada y nombra a los grupos.

Además de lo previsto:

- La lista de profesores dice en qué sedes tiene disponibilidad cada uno, para
  distinguirlos al elegir profesor en un grupo.
- La vista previa del editor sombrea las horas en que el profesor puede en la
  sede del grupo.

## 13. Roadmap posterior

En orden sugerido:

1. Clonar los grupos de un ciclo al siguiente.
2. Plantillas de horario por materia, para abrir grupos más rápido.
3. Exponer grupos mixtos en la interfaz (los datos ya lo permiten).
4. Varias materias por grupo (migrar `materia_id` a `grupos_materias`).
5. Varios profesores por grupo.
6. Feriados y excepciones puntuales.
7. Periodicidad quincenal.
8. Un máximo de horas distinto por profesor (hoy el máximo es global).
9. Capacidad del grupo contra capacidad del aula.
10. Sugerencias automáticas de horario.
11. Más reportes: exportar a CSV, y otros formatos además del Excel por ciclo.
12. Archivar en vez de borrar.
13. Modo SQLite embebido, para usar Classer sin servidor.
14. Conexión cifrada del DSN en el llavero del sistema.

## 14. Despliegue

### Base de datos

- **Desarrollo y tests:** PostgreSQL 18 local.
- **Producción:** una instancia **Neon**. La aplicación crea el esquema al
  conectarse por primera vez.
- El usuario pega la cadena de conexión en la pantalla de conexión:
  `postgres://usuario:contraseña@servidor:5432/basedatos?sslmode=require`.
- La cadena se guarda en un archivo local, solo legible por el usuario:
  `%APPDATA%\classer\config.json` en Windows,
  `~/Library/Application Support/classer/config.json` en macOS.

### Datos de demostración

`go run ./cmd/seed` (o `wails3 task seed`) carga una institución ficticia en la
base que tenga configurada Classer: tres sedes, seis aulas, siete profesores,
cinco materias, cinco ciclos, veinte grupos y sus bloques.

- **Las fechas son relativas a hoy**: siempre hay un ciclo activo que se toma
  por defecto, otro activo anterior, un semestre en curso, uno por empezar y uno
  terminado.
- Ejercita cada regla: un profesor en dos sedes, un grupo mixto, clases con
  descanso, duraciones distintas por día, dos reuniones en un día, un profesor
  justo en su máximo de horas, dos casos de clases pegadas en sedes distintas y
  un grupo sin profesor. En la disponibilidad (§7.2): tres profesores sin
  capturarla, uno que solo puede en una sede, uno que puede a la misma hora en
  dos y una que el mismo día puede en una sede y no en otra.
- **Se comprueba solo antes de escribir**, con las mismas reglas que aplicará
  la aplicación. Si alguna cambia y el seed deja de ser válido, no se carga.
- No sobrescribe: si la base ya tiene datos, hay que añadir `-reemplazar`.
- Los ajustes globales no los toca.
- Todos los datos son inventados: correos en `example.com` y teléfonos que
  empiezan por 0000.

Para empezar de cero con datos reales, `go run ./cmd/vaciar` (o
`wails3 task vaciar`) borra todos los datos de la base configurada en una sola
transacción y deja el esquema como recién migrado. **Pide confirmar**: dice
contra qué base va —sin la contraseña— y cuánto hay en ella, y hay que escribir
`borrar`; con `-si` no pregunta. Los ajustes globales se conservan, porque son
configuración de la institución y no datos de demostración.

### API local

Corrida en modo servidor (`wails3 task run:server`), Classer ofrece una API
HTTP en JSON en `http://localhost:8080/api/v1`, para operarla desde scripts y
agentes. La referencia completa está en [`docs/API.md`](API.md).

- **Hace lo que hace la interfaz**, llamando a los mismos servicios: altas,
  cambios y borrados de cada entidad, la disponibilidad de cada profesor,
  grupos con su horario y su revisión, calendario, búsqueda avanzada, Excel,
  ajustes y vaciar la base.
- **Solo responde a la propia máquina.** Exige que la petición venga de bucle
  invertido y con `localhost` o `127.0.0.1` como anfitrión. No hay
  contraseñas: eso es lo que la mantiene local.
- **Estricta con lo que recibe.** Cuerpos en JSON nada más; un campo
  desconocido es un error y no se ignora.
- **Los errores piden lo mismo que la interfaz.** Un horario que pisa una
  clase del profesor, o que cae fuera de su disponibilidad, no se guarda; una
  disponibilidad que deja grupos fuera tampoco; uno con clases en sedes
  distintas muy seguidas se guarda al repetir la petición con
  `confirmarTraslado`; unas fechas de ciclo que dejan clases pisándose, con
  `aceptarColisiones`.
- **Vaciar exige la palabra.** `POST /datos/vaciar` pide
  `{"confirmacion": "borrar"}`: el agente no se lo puede saltar.
- No existe en la aplicación de escritorio.

### Instaladores

El binario que da `wails3 task build` es un ejecutable suelto: no se registra
entre los programas instalados. Cada sistema tiene su instalador, y cada uno
se compila en su propio sistema, una sola vez; el resultado sirve para
cualquier equipo de ese sistema y arquitectura.

- **Windows, probado.** `wails3 task package` crea
  `bin/classer-amd64-installer.exe` con NSIS: asistente en español, atajos en
  el escritorio y en el menú Inicio, y entrada en los programas instalados,
  desde donde se desinstala. Pide permiso de administrador e instala en
  `Program Files\Jorge Pablo Solis Balderas\Classer`. Con
  `INSTALL_SCOPE=user` se genera `bin/classer-amd64-installer-usuario.exe`,
  que no pide permiso e instala solo para el usuario que lo corre. Si el
  equipo no tiene el runtime de WebView2, el instalador lo descarga.
  Desinstalar conserva `%APPDATA%\classer\config.json`.
- **macOS, sin verificar.** En una Mac, `wails3 task darwin:package:universal`
  da `bin/classer.app` para Apple Silicon e Intel, y `wails3 task
  darwin:package:dmg` da `bin/classer.dmg`. Requiere Go, Node y las Command
  Line Tools de Xcode.
- **Linux, sin verificar.** `wails3 task linux:package` crea un AppImage y
  paquetes deb, rpm y de Arch.

Sin certificado de firma, los instaladores van sin firmar. Windows muestra
SmartScreen al abrir uno descargado de Internet. En macOS, una app sin firmar
activa Gatekeeper: el usuario tiene que aprobarla en Ajustes del Sistema. Para
evitarlo hace falta firmar y notarizar con una cuenta de Apple Developer.

> El instalador por equipo de Windows se compiló y no se instaló: necesita el
> permiso de administrador, que solo puede aceptar una persona. El de usuario
> sí se instaló y se desinstaló de verdad. **Los empaquetados de macOS y de
> Linux no se han verificado**: se desarrolló y probó en Windows.

Compilar para macOS desde Windows es posible pero experimental: con el backend
sin CGO (`-tags purego`) o con el contenedor de compilación cruzada. El
resultado no se puede probar desde Windows. Para distribuir, lo recomendado es
compilar en cada sistema o con GitHub Actions (`macos-latest`, `ubuntu-latest`
y `windows-latest`) en cada tag.

## 15. Posibilidad a revisitar: PowerSync

Se planteó usar **PowerSync** con Neon. **Nada decidido.** Queda anotado para
revisitarlo cuando termine el prototipo.

**Qué es:** un motor de sincronización que mantiene una réplica SQLite local
sincronizada con una base Postgres. Daría a Classer lectura instantánea y
funcionamiento sin conexión, con Neon como fuente.

**Por qué podría interesar:** la base está en la nube y el usuario está en otra
red; cada pantalla hace consultas que viajan.

**Qué implicaría** (a confirmar):

- Los SDK de cliente documentados son para JS/web, Flutter, Kotlin, Swift,
  React Native y .NET. No figura un SDK Go: habría que mover el acceso a datos
  al lado web, o pasar por un servicio intermedio.
- Cambia la arquitectura actual, donde Go es el dueño de los datos y de las
  reglas (conflictos, validaciones).
- Es un servicio adicional, con su costo y su modelo de permisos.
- Hay que confirmar la integración con Neon y si encaja con una app de
  escritorio de un solo usuario por equipo.

**Cómo decidirlo:** medir con el prototipo terminado la latencia percibida
contra Neon. Si las pantallas se sienten lentas, vale la pena una prueba de
concepto; si no, no.

## 16. Preguntas abiertas

1. ¿Colisión de **aula** debe bloquear, o solo advertir como está hoy decidido?
2. ¿Es necesario distinguir tipos de aula (laboratorio, taller)?
3. ¿Habrá varios usuarios escribiendo a la vez contra el mismo Neon?

Ya resueltas (2026-12-18): el máximo de horas existe, es global y bloquea (§7);
el tiempo de traslado no se descuenta, solo se avisa (§7); los ciclos son
globales (§6); al cambiar las fechas de un ciclo que deja clases pisándose se
bloquea, y con un check se acepta y queda el aviso de colisiones sin resolver
(§7 y §9.10).
