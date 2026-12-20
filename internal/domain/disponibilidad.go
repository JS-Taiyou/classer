package domain

// Disponibilidad es una franja semanal en la que un profesor puede dar clase
// en una sede: un día de la semana y un tramo, de InicioMin a FinMin. Juntas,
// las franjas de un profesor dicen en qué sedes y en qué horarios se le puede
// asignar un grupo (ver scheduling.FueraDeDisponibilidad). Un profesor sin
// ninguna no tiene restricciones.
//
// Pueden pisarse: puede dar clase a la misma hora en dos sedes distintas, y lo
// decide el grupo que se le asigne. La misma franja no se guarda dos veces.
type Disponibilidad struct {
	Modelo
	ProfesorID string    `gorm:"size:36;not null;index;uniqueIndex:idx_disponibilidad_franja,priority:1" json:"profesorId"`
	Profesor   *Profesor `gorm:"foreignKey:ProfesorID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	SedeID     string    `gorm:"size:36;not null;index;uniqueIndex:idx_disponibilidad_franja,priority:2" json:"sedeId"`
	Sede       *Sede     `gorm:"foreignKey:SedeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	DiaSemana  int       `gorm:"not null;uniqueIndex:idx_disponibilidad_franja,priority:3;check:chk_disponibilidad_dia,dia_semana BETWEEN 1 AND 7" json:"diaSemana"`
	InicioMin  int       `gorm:"not null;uniqueIndex:idx_disponibilidad_franja,priority:4;check:chk_disponibilidad_inicio,inicio_min >= 0" json:"inicioMin"`
	FinMin     int       `gorm:"not null;uniqueIndex:idx_disponibilidad_franja,priority:5;check:chk_disponibilidad_fin,fin_min > inicio_min AND fin_min <= 1440" json:"finMin"`
}

func (Disponibilidad) TableName() string { return "disponibilidad" }

// Validar revisa los campos de una franja.
func (d Disponibilidad) Validar() ErroresValidacion {
	v := &validador{}
	v.requerido("profesorId", d.ProfesorID)
	v.requerido("sedeId", d.SedeID)
	v.rango("diaSemana", d.DiaSemana, 1, 7)
	if d.InicioMin < 0 {
		v.errores = append(v.errores, ErrorCampo{"inicioMin", "La hora de inicio no es válida."})
	}
	switch {
	case d.FinMin <= d.InicioMin:
		v.errores = append(v.errores, ErrorCampo{"finMin", "La franja debe terminar después de empezar."})
	case d.FinMin > MinutosPorDia:
		v.errores = append(v.errores, ErrorCampo{"finMin", "La franja termina después de medianoche."})
	}
	return v.errores
}
