package main

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// FranjaEntrada es lo que se captura de la disponibilidad de un profesor: los
// mismos días de la semana y el mismo tramo de horas, en una sede.
type FranjaEntrada struct {
	SedeID    string `json:"sedeId"`
	Dias      []int  `json:"dias"`
	InicioMin int    `json:"inicioMin"`
	FinMin    int    `json:"finMin"`
}

// DisponibilidadEntrada es toda la disponibilidad de un profesor, tal como se
// captura y tal como se devuelve: una lista de franjas. Al guardarla reemplaza
// la anterior. Sin franjas, el profesor no tiene restricciones: puede en
// cualquier sede y a cualquier hora.
type DisponibilidadEntrada struct {
	Franjas []FranjaEntrada `json:"franjas"`
}

// validar revisa cada franja: su sede, que tenga al menos un día, que los días
// sean de la semana y no se repitan, y que el tramo termine después de empezar
// sin cruzar la medianoche. Las franjas pueden pisarse entre sí, en la misma
// sede o en otras: es válido, y lo que sea dos veces lo mismo se guarda una vez.
func (e DisponibilidadEntrada) validar() domain.ErroresValidacion {
	var errs domain.ErroresValidacion
	for i, franja := range e.Franjas {
		campo := func(nombre string) string { return fmt.Sprintf("franjas.%d.%s", i, nombre) }
		if strings.TrimSpace(franja.SedeID) == "" {
			errs = append(errs, domain.ErrorCampo{Campo: campo("sedeId"), Mensaje: "Este campo es obligatorio."})
		}
		if len(franja.Dias) == 0 {
			errs = append(errs, domain.ErrorCampo{Campo: campo("dias"), Mensaje: "Elige al menos un día."})
		}
		vistos := map[int]bool{}
		for _, dia := range franja.Dias {
			if dia < 1 || dia > 7 {
				errs = append(errs, domain.ErrorCampo{Campo: campo("dias"), Mensaje: "Los días deben estar entre 1 (lunes) y 7 (domingo)."})
				break
			}
			if vistos[dia] {
				errs = append(errs, domain.ErrorCampo{Campo: campo("dias"), Mensaje: "Hay días repetidos."})
				break
			}
			vistos[dia] = true
		}
		switch {
		case franja.InicioMin < 0:
			errs = append(errs, domain.ErrorCampo{Campo: campo("inicioMin"), Mensaje: "La hora de inicio no es válida."})
		case franja.FinMin <= franja.InicioMin:
			errs = append(errs, domain.ErrorCampo{Campo: campo("finMin"), Mensaje: "La franja debe terminar después de empezar."})
		case franja.FinMin > domain.MinutosPorDia:
			errs = append(errs, domain.ErrorCampo{Campo: campo("finMin"), Mensaje: "La franja termina después de medianoche."})
		}
	}
	return errs
}

// aFilas convierte las franjas en una fila por día. Las que coinciden en sede,
// día y horas se guardan una sola vez. Quedan en un orden fijo, para que
// guardar dos veces lo mismo deje la base igual.
func (e DisponibilidadEntrada) aFilas(profesorID string) []domain.Disponibilidad {
	var filas []domain.Disponibilidad
	vistas := map[domain.Disponibilidad]bool{}
	for _, franja := range e.Franjas {
		for _, dia := range franja.Dias {
			fila := domain.Disponibilidad{ProfesorID: profesorID, SedeID: franja.SedeID, DiaSemana: dia, InicioMin: franja.InicioMin, FinMin: franja.FinMin}
			if vistas[fila] {
				continue
			}
			vistas[fila] = true
			filas = append(filas, fila)
		}
	}
	slices.SortFunc(filas, func(a, b domain.Disponibilidad) int {
		return cmp.Or(cmp.Compare(a.SedeID, b.SedeID), cmp.Compare(a.DiaSemana, b.DiaSemana), cmp.Compare(a.InicioMin, b.InicioMin))
	})
	return filas
}

// franjasDe agrupa filas guardadas en lo que se captura: una franja por cada
// sede y tramo de horas, con sus días. Del más temprano al más tarde.
func franjasDe(filas []domain.Disponibilidad) []FranjaEntrada {
	type clave struct {
		sedeID      string
		inicio, fin int
	}
	porClave := map[clave]*FranjaEntrada{}
	var orden []clave
	for _, fila := range filas {
		k := clave{fila.SedeID, fila.InicioMin, fila.FinMin}
		if porClave[k] == nil {
			porClave[k] = &FranjaEntrada{SedeID: fila.SedeID, InicioMin: fila.InicioMin, FinMin: fila.FinMin, Dias: []int{}}
			orden = append(orden, k)
		}
		porClave[k].Dias = append(porClave[k].Dias, fila.DiaSemana)
	}
	slices.SortFunc(orden, func(a, b clave) int {
		return cmp.Or(cmp.Compare(a.inicio, b.inicio), cmp.Compare(a.fin, b.fin), cmp.Compare(a.sedeID, b.sedeID))
	})
	franjas := make([]FranjaEntrada, 0, len(orden))
	for _, k := range orden {
		franjas = append(franjas, *porClave[k])
	}
	return franjas
}

// ObtenerDisponibilidad devuelve en qué sedes, días y horarios puede dar clase
// un profesor. Vacía si no lo tiene capturado: entonces no tiene restricciones.
func (s *ProfesoresService) ObtenerDisponibilidad(ctx context.Context, id string) (DisponibilidadEntrada, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return DisponibilidadEntrada{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if _, err := st.ObtenerProfesor(ctx, id); err != nil {
		return DisponibilidadEntrada{}, errorAPI(err)
	}
	filas, err := st.DisponibilidadDeProfesor(ctx, id)
	if err != nil {
		return DisponibilidadEntrada{}, errorAPI(err)
	}
	return DisponibilidadEntrada{Franjas: franjasDe(filas)}, nil
}

// GuardarDisponibilidad reemplaza toda la disponibilidad de un profesor.
//
// El backend es la autoridad: si con la disponibilidad nueva algún grupo del
// profesor de un ciclo que no ha terminado quedara con una clase fuera, no se
// guarda nada y dice cuáles lo impiden. Lo de los ciclos terminados es historial
// y no cuenta.
func (s *ProfesoresService) GuardarDisponibilidad(ctx context.Context, id string, entrada DisponibilidadEntrada) (DisponibilidadEntrada, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return DisponibilidadEntrada{}, err
	}
	if errs := entrada.validar(); !errs.Valida() {
		return DisponibilidadEntrada{}, errorAPI(errs)
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if _, err := st.ObtenerProfesor(ctx, id); err != nil {
		return DisponibilidadEntrada{}, errorAPI(err)
	}
	sedes := map[string]bool{}
	for _, franja := range entrada.Franjas {
		sedes[franja.SedeID] = true
	}
	// Las referencias se revisan antes que los horarios, igual que al guardar un grupo.
	existen, err := st.SedesExisten(ctx, slices.Sorted(maps.Keys(sedes)))
	if err != nil {
		return DisponibilidadEntrada{}, errorAPI(err)
	}
	if !existen {
		return DisponibilidadEntrada{}, errorAPI(store.ErrReferenciaInvalida)
	}
	filas := entrada.aFilas(id)
	disponibilidad := scheduling.NuevaDisponibilidad(filas)
	hoy := domain.Hoy()

	// Lo que ya tiene asignado en los ciclos que siguen vigentes tiene que
	// seguir cabiendo en la disponibilidad nueva.
	grupos, err := st.GruposDeProfesor(ctx, id, "")
	if err != nil {
		return DisponibilidadEntrada{}, errorAPI(err)
	}
	vigentes := make([]domain.GrupoDetalle, 0, len(grupos))
	for _, grupo := range grupos {
		if scheduling.EstadoCiclo(grupo.Ciclo, hoy) != domain.CicloFinalizado {
			vigentes = append(vigentes, grupo)
		}
	}
	if fuera := scheduling.GruposFueraDeDisponibilidad(vigentes, disponibilidad); len(fuera) > 0 {
		return DisponibilidadEntrada{}, errorDeGruposFuera(fuera)
	}
	if err := st.GuardarDisponibilidad(ctx, id, filas); err != nil {
		return DisponibilidadEntrada{}, errorAPI(err)
	}
	return DisponibilidadEntrada{Franjas: franjasDe(filas)}, nil
}

// errorDeGruposFuera explica que la disponibilidad no se guardó y qué grupos
// lo impiden, uno por línea.
func errorDeGruposFuera(fuera []scheduling.GrupoFueraDeDisponibilidad) error {
	mensaje := fmt.Sprintf("No se guardó: %d grupos quedarían fuera de la disponibilidad del profesor. Corrige sus horarios o amplia la disponibilidad.", len(fuera))
	if len(fuera) == 1 {
		mensaje = "No se guardó: 1 grupo quedaría fuera de la disponibilidad del profesor. Corrige su horario o amplia la disponibilidad."
	}
	errs := make(domain.ErroresValidacion, len(fuera))
	for i, grupo := range fuera {
		errs[i] = domain.ErrorCampo{Campo: "franjas", Mensaje: grupo.Descripcion()}
	}
	return &ErrorAPI{Tipo: tipoConflicto, Mensaje: mensaje, Errores: errs}
}
