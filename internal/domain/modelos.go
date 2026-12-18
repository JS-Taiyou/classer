package domain

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// NuevoID genera el identificador de una fila nueva.
// Se usan UUID v7 en texto: son únicos sin coordinación y conservan el orden
// de creación, lo que ayuda a los índices.
func NuevoID() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.New().String()
	}
	return id.String()
}

// ErrorCampo señala un problema en un campo concreto de un formulario.
type ErrorCampo struct {
	Campo   string `json:"campo"`
	Mensaje string `json:"mensaje"`
}

// ErroresValidacion reúne los errores de campo de una operación.
// Cumple la interfaz error para poder devolverse tal cual.
type ErroresValidacion []ErrorCampo

func (e ErroresValidacion) Error() string {
	partes := make([]string, len(e))
	for i, err := range e {
		partes[i] = err.Campo + ": " + err.Mensaje
	}
	return "datos inválidos: " + strings.Join(partes, "; ")
}

// Valida indica si no hay errores.
func (e ErroresValidacion) Valida() bool {
	return len(e) == 0
}

// validador acumula errores de campo mientras se revisa un modelo.
type validador struct {
	errores ErroresValidacion
}

func (v *validador) requerido(campo, valor string) {
	if strings.TrimSpace(valor) == "" {
		v.errores = append(v.errores, ErrorCampo{campo, "Este campo es obligatorio."})
	}
}

func (v *validador) maximo(campo, valor string, limite int) {
	if len([]rune(valor)) > limite {
		v.errores = append(v.errores, ErrorCampo{campo, fmt.Sprintf("No puede superar los %d caracteres.", limite)})
	}
}

// rango marca un valor numérico fuera del intervalo [minimo, maximo].
func (v *validador) rango(campo string, valor, minimo, maximo int) {
	if valor < minimo || valor > maximo {
		v.errores = append(v.errores, ErrorCampo{campo, fmt.Sprintf("Debe estar entre %d y %d.", minimo, maximo)})
	}
}

// Modelo lleva los campos técnicos comunes a todas las tablas.
type Modelo struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	CreatedAt time.Time `gorm:"not null" json:"createdAt"`
	UpdatedAt time.Time `gorm:"not null" json:"updatedAt"`
}

// Las referencias entre tablas se declaran como campos puntero con json:"-":
// sirven para que las migraciones creen las claves foráneas en cualquier
// dialecto, no se envían a la interfaz y se dejan en nil al guardar.

// Sede es un campus o punto físico donde se imparten clases.
type Sede struct {
	Modelo
	Nombre    string `gorm:"size:200;not null;uniqueIndex" json:"nombre"`
	Direccion string `gorm:"size:300" json:"direccion"`
}

func (Sede) TableName() string { return "sedes" }

// Normalizar limpia los valores editables antes de guardarlos.
func (s *Sede) Normalizar() {
	s.Nombre = strings.TrimSpace(s.Nombre)
	s.Direccion = strings.TrimSpace(s.Direccion)
}

// Validar revisa los campos de la sede.
func (s Sede) Validar() ErroresValidacion {
	v := &validador{}
	v.requerido("nombre", s.Nombre)
	v.maximo("nombre", s.Nombre, 200)
	v.maximo("direccion", s.Direccion, 300)
	return v.errores
}

// Aula es un espacio físico de una sede.
type Aula struct {
	Modelo
	SedeID    string `gorm:"size:36;not null;index;uniqueIndex:idx_aulas_sede_nombre" json:"sedeId"`
	Sede      *Sede  `gorm:"foreignKey:SedeID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
	Nombre    string `gorm:"size:120;not null;uniqueIndex:idx_aulas_sede_nombre" json:"nombre"`
	Capacidad *int   `gorm:"check:chk_aulas_capacidad,capacidad IS NULL OR capacidad > 0" json:"capacidad"`
	Notas     string `gorm:"type:text" json:"notas"`
}

func (Aula) TableName() string { return "aulas" }

// Normalizar limpia los valores editables antes de guardarlos.
func (a *Aula) Normalizar() {
	a.Nombre = strings.TrimSpace(a.Nombre)
	a.Notas = strings.TrimSpace(a.Notas)
	if a.Capacidad != nil && *a.Capacidad <= 0 {
		a.Capacidad = nil
	}
}

// Validar revisa los campos del aula.
func (a Aula) Validar() ErroresValidacion {
	v := &validador{}
	v.requerido("sedeId", a.SedeID)
	v.requerido("nombre", a.Nombre)
	v.maximo("nombre", a.Nombre, 120)
	return v.errores
}

// patronRFC acepta el RFC de persona física (13 caracteres) y el de persona
// moral (12): 3 o 4 letras, 6 dígitos y una homoclave de 3 letras o dígitos.
var patronRFC = regexp.MustCompile(`^[A-ZÑ&]{3,4}[0-9]{6}[A-Z0-9]{3}$`)

// Profesor es quien imparte uno o varios grupos, en una o varias sedes.
// Nombres, Apellidos, RFC y correo son obligatorios y se pueden buscar; los
// teléfonos son opcionales, puede haber varios y no se buscan.
type Profesor struct {
	Modelo
	Nombres   string `gorm:"size:120;not null" json:"nombres"`
	Apellidos string `gorm:"size:200;not null" json:"apellidos"`
	// RFC se guarda en mayúsculas, para que dos escrituras distintas no eludan
	// la unicidad.
	RFC   string `gorm:"column:rfc;size:13;not null;uniqueIndex" json:"rfc"`
	Email string `gorm:"size:254;not null;uniqueIndex" json:"email"`
	// Telefonos se guarda como una lista JSON en una columna de texto: viaja con
	// el profesor en la misma consulta y funciona igual en cualquier dialecto.
	Telefonos []string `gorm:"serializer:json;type:text;not null" json:"telefonos"`
}

func (Profesor) TableName() string { return "profesores" }

// NombreCompleto une nombres y apellidos para mostrar.
func (p Profesor) NombreCompleto() string {
	return strings.TrimSpace(p.Nombres + " " + p.Apellidos)
}

// ClaveDeOrden ordena a los profesores por apellidos, como en un padrón.
func (p Profesor) ClaveDeOrden() string {
	return p.Apellidos + ", " + p.Nombres
}

// Normalizar limpia los valores editables antes de guardarlos.
func (p *Profesor) Normalizar() {
	p.Nombres = strings.TrimSpace(p.Nombres)
	p.Apellidos = strings.TrimSpace(p.Apellidos)
	p.RFC = strings.ToUpper(strings.TrimSpace(p.RFC))
	p.Email = strings.ToLower(strings.TrimSpace(p.Email))
	// Un teléfono en blanco (un renglón sin llenar del formulario) se descarta.
	telefonos := make([]string, 0, len(p.Telefonos))
	for _, telefono := range p.Telefonos {
		if telefono = strings.TrimSpace(telefono); telefono != "" {
			telefonos = append(telefonos, telefono)
		}
	}
	p.Telefonos = telefonos
}

// Validar revisa los campos del profesor.
func (p Profesor) Validar() ErroresValidacion {
	v := &validador{}
	v.requerido("nombres", p.Nombres)
	v.maximo("nombres", p.Nombres, 120)
	v.requerido("apellidos", p.Apellidos)
	v.maximo("apellidos", p.Apellidos, 200)
	v.requerido("rfc", p.RFC)
	if p.RFC != "" && !patronRFC.MatchString(p.RFC) {
		v.errores = append(v.errores, ErrorCampo{"rfc", "El RFC debe tener 12 o 13 caracteres: 3 o 4 letras, 6 dígitos y 3 letras o dígitos."})
	}
	v.requerido("email", p.Email)
	v.maximo("email", p.Email, 254)
	if p.Email != "" {
		// ParseAddress también acepta "Nombre <correo>"; aquí solo vale la dirección.
		if direccion, err := mail.ParseAddress(p.Email); err != nil || direccion.Address != p.Email {
			v.errores = append(v.errores, ErrorCampo{"email", "El correo no es válido."})
		}
	}
	for _, telefono := range p.Telefonos {
		v.maximo("telefonos", telefono, 40)
	}
	return v.errores
}

// patronColor acepta un color hexadecimal de seis dígitos, como el que
// produce el selector de color de la interfaz.
var patronColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// Materia es lo que se enseña en un grupo.
type Materia struct {
	Modelo
	Nombre      string  `gorm:"size:200;not null;uniqueIndex" json:"nombre"`
	Codigo      *string `gorm:"size:40;uniqueIndex" json:"codigo"`
	Descripcion string  `gorm:"type:text" json:"descripcion"`
	Color       string  `gorm:"size:20" json:"color"`
}

func (Materia) TableName() string { return "materias" }

// Normalizar limpia los valores editables antes de guardarlos.
func (m *Materia) Normalizar() {
	m.Nombre = strings.TrimSpace(m.Nombre)
	m.Descripcion = strings.TrimSpace(m.Descripcion)
	// El color se guarda en minúsculas, para que el mismo color escrito de dos
	// formas quede igual.
	m.Color = strings.ToLower(strings.TrimSpace(m.Color))
	if m.Codigo != nil {
		codigo := strings.TrimSpace(*m.Codigo)
		if codigo == "" {
			m.Codigo = nil
		} else {
			m.Codigo = &codigo
		}
	}
}

// Validar revisa los campos de la materia.
func (m Materia) Validar() ErroresValidacion {
	v := &validador{}
	v.requerido("nombre", m.Nombre)
	v.maximo("nombre", m.Nombre, 200)
	if m.Codigo != nil {
		v.maximo("codigo", *m.Codigo, 40)
	}
	if m.Color != "" && !patronColor.MatchString(m.Color) {
		v.errores = append(v.errores, ErrorCampo{"color", "El color debe ser hexadecimal de seis dígitos, como #2563eb, o quedar vacío."})
	}
	return v.errores
}

// Ciclo es el periodo en que se imparte un grupo. Es global: un mismo ciclo
// aplica a todas las sedes.
type Ciclo struct {
	Modelo
	Nombre      string        `gorm:"size:120;not null;uniqueIndex" json:"nombre"`
	Duracion    DuracionCiclo `gorm:"size:20;not null" json:"duracion"`
	FechaInicio Date          `gorm:"type:date;not null;index" json:"fechaInicio"`
	FechaFin    Date          `gorm:"type:date;not null;check:chk_ciclos_fechas,fecha_fin >= fecha_inicio" json:"fechaFin"`
}

func (Ciclo) TableName() string { return "ciclos" }

// Normalizar limpia los valores editables antes de guardarlos.
func (c *Ciclo) Normalizar() {
	c.Nombre = strings.TrimSpace(c.Nombre)
	c.Duracion = DuracionCiclo(strings.TrimSpace(string(c.Duracion)))
}

// Validar revisa los campos del ciclo.
func (c Ciclo) Validar() ErroresValidacion {
	v := &validador{}
	v.requerido("nombre", c.Nombre)
	v.maximo("nombre", c.Nombre, 120)
	if !c.Duracion.Valida() {
		v.errores = append(v.errores, ErrorCampo{"duracion", "La duración no es válida."})
	}
	if !c.FechaInicio.Valida() {
		v.errores = append(v.errores, ErrorCampo{"fechaInicio", "Indica la fecha de inicio."})
	}
	if !c.FechaFin.Valida() {
		v.errores = append(v.errores, ErrorCampo{"fechaFin", "Indica la fecha de fin."})
	} else if c.FechaInicio.Valida() && c.FechaFin.AntesDe(c.FechaInicio) {
		v.errores = append(v.errores, ErrorCampo{"fechaFin", "No puede ser anterior a la fecha de inicio."})
	}
	return v.errores
}

// Grupo reúne a los alumnos de una materia con un profesor y un horario.
// Su nombre es único dentro del ciclo y la sede.
type Grupo struct {
	Modelo
	SedeID     string    `gorm:"size:36;not null;index;uniqueIndex:idx_grupos_ciclo_sede_nombre" json:"sedeId"`
	Sede       *Sede     `gorm:"foreignKey:SedeID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
	CicloID    string    `gorm:"size:36;not null;index;uniqueIndex:idx_grupos_ciclo_sede_nombre" json:"cicloId"`
	Ciclo      *Ciclo    `gorm:"foreignKey:CicloID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
	MateriaID  string    `gorm:"size:36;not null;index" json:"materiaId"`
	Materia    *Materia  `gorm:"foreignKey:MateriaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
	ProfesorID *string   `gorm:"size:36;index" json:"profesorId"`
	Profesor   *Profesor `gorm:"foreignKey:ProfesorID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
	Nombre     string    `gorm:"size:160;not null;uniqueIndex:idx_grupos_ciclo_sede_nombre" json:"nombre"`
	Notas      string    `gorm:"type:text" json:"notas"`
}

func (Grupo) TableName() string { return "grupos" }

// Normalizar limpia los valores editables antes de guardarlos.
func (g *Grupo) Normalizar() {
	g.Nombre = strings.TrimSpace(g.Nombre)
	g.Notas = strings.TrimSpace(g.Notas)
	if g.ProfesorID != nil && strings.TrimSpace(*g.ProfesorID) == "" {
		g.ProfesorID = nil
	}
}

// Validar revisa los campos del grupo. El horario se valida aparte, en el
// paquete scheduling, porque sus reglas cruzan varios bloques.
func (g Grupo) Validar() ErroresValidacion {
	v := &validador{}
	v.requerido("sedeId", g.SedeID)
	v.requerido("cicloId", g.CicloID)
	v.requerido("materiaId", g.MateriaID)
	v.requerido("nombre", g.Nombre)
	v.maximo("nombre", g.Nombre, 160)
	return v.errores
}

// BloqueHorario es una reunión semanal de un grupo: un día, una hora de
// inicio, una duración de clase y, opcionalmente, un descanso intermedio.
//
// La modalidad vive aquí y no en el grupo para que un mismo grupo pueda
// combinar clases en aula un día y a distancia otro.
type BloqueHorario struct {
	Modelo
	GrupoID       string          `gorm:"size:36;not null;index" json:"grupoId"`
	Grupo         *Grupo          `gorm:"foreignKey:GrupoID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	DiaSemana     int             `gorm:"not null;check:chk_bloques_dia,dia_semana BETWEEN 1 AND 7" json:"diaSemana"`
	InicioMin     int             `gorm:"not null;check:chk_bloques_inicio,inicio_min >= 0 AND inicio_min <= 1439" json:"inicioMin"`
	DuracionMin   int             `gorm:"not null;check:chk_bloques_duracion,duracion_min >= 15" json:"duracionMin"`
	DescansoMin   int             `gorm:"not null;default:0;check:chk_bloques_descanso,descanso_min >= 0" json:"descansoMin"`
	DescansoEnMin int             `gorm:"not null;default:0;check:chk_bloques_fin,inicio_min + duracion_min + descanso_min <= 1440" json:"descansoEnMin"`
	Modalidad     ModalidadBloque `gorm:"size:20;not null;check:chk_bloques_regla_descanso,(descanso_min = 0 AND descanso_en_min = 0) OR (descanso_min > 0 AND descanso_en_min >= 15 AND descanso_en_min + descanso_min <= duracion_min - 15)" json:"modalidad"`
	AulaID        *string         `gorm:"size:36;index;check:chk_bloques_aula,(modalidad = 'distancia' AND aula_id IS NULL) OR modalidad = 'aula'" json:"aulaId"`
	Aula          *Aula           `gorm:"foreignKey:AulaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
}

func (BloqueHorario) TableName() string { return "bloques_horario" }

// Modelos lista todos los modelos persistidos.
func Modelos() []any {
	return []any{
		&Sede{}, &Aula{}, &Profesor{}, &Materia{}, &Ciclo{}, &Grupo{}, &BloqueHorario{}, &Configuracion{},
	}
}
