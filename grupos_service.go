package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// GruposService expone los grupos a la interfaz: listarlos, abrirlos,
// editarlos, borrarlos y revisar su horario mientras se edita.
type GruposService struct {
	conexion *conexion
}

// BloqueEntrada es una reunión semanal de un grupo tal como la envía la
// interfaz.
type BloqueEntrada struct {
	DiaSemana     int                    `json:"diaSemana"`
	InicioMin     int                    `json:"inicioMin"`
	DuracionMin   int                    `json:"duracionMin"`
	DescansoMin   int                    `json:"descansoMin"`
	DescansoEnMin int                    `json:"descansoEnMin"`
	Modalidad     domain.ModalidadBloque `json:"modalidad"`
	AulaID        *string                `json:"aulaId"`
}

// GrupoEntrada son los campos editables de un grupo con su horario completo.
// Al editar, el horario se reemplaza por el que venga aquí.
type GrupoEntrada struct {
	SedeID     string          `json:"sedeId"`
	CicloID    string          `json:"cicloId"`
	MateriaID  string          `json:"materiaId"`
	ProfesorID *string         `json:"profesorId"`
	Nombre     string          `json:"nombre"`
	Notas      string          `json:"notas"`
	Bloques    []BloqueEntrada `json:"bloques"`
	// ConfirmarTraslado indica que el usuario aceptó las clases en sedes
	// distintas demasiado seguidas, tras ver el aviso.
	ConfirmarTraslado bool `json:"confirmarTraslado"`
}

// FiltroGrupos limita el listado global de grupos. Los campos vacíos no filtran.
type FiltroGrupos struct {
	Texto      string `json:"texto"`
	SedeID     string `json:"sedeId"`
	MateriaID  string `json:"materiaId"`
	ProfesorID string `json:"profesorId"`
	// CicloID es un ciclo concreto; si se deja vacío decide Vigentes.
	CicloID string `json:"cicloId"`
	// Vigentes deja solo los grupos de los ciclos que no han terminado.
	Vigentes bool `json:"vigentes"`
	// Dia es un día de la semana (1 = lunes); con 0 no filtra.
	Dia int `json:"dia"`
}

// GrupoEnLista es un grupo de la lista global.
type GrupoEnLista struct {
	Resumen scheduling.ResumenDeGrupo `json:"resumen"`
	// Aulas son los nombres de las aulas que usa el grupo.
	Aulas []string `json:"aulas"`
}

// RevisionEnVivo es el resultado de revisar un horario mientras se edita: lo
// que impide guardarlo, lo que solo avisa y las clases que el profesor ya
// tiene, para dibujar la vista previa de la semana.
type RevisionEnVivo struct {
	Revision scheduling.Revision `json:"revision"`
	// Semana son las clases que el profesor ya tiene, en todas las sedes y en
	// los ciclos que se solapan con el del grupo. Vacío si no tiene profesor.
	Semana []scheduling.BloqueExistente `json:"semana"`
	// Disponibilidad son las franjas que el profesor tiene en la sede del
	// grupo, para sombrearlas en la vista previa. Vacía si no las tiene.
	Disponibilidad []scheduling.FranjaSemanal `json:"disponibilidad"`
	// MaximoHoras y MargenEntreSedesMin son los ajustes con que se revisó.
	MaximoHoras         int `json:"maximoHoras"`
	MargenEntreSedesMin int `json:"margenEntreSedesMin"`
}

// aGrupo convierte la entrada en el grupo y sus bloques. grupoID es el del
// grupo que se edita; al crear uno nuevo se usa una marca, porque los bloques
// deben decir a qué grupo pertenecen para ser válidos.
func (e GrupoEntrada) aGrupo(grupoID string) (*domain.Grupo, []domain.BloqueHorario) {
	grupo := domain.Grupo{
		SedeID:     e.SedeID,
		CicloID:    e.CicloID,
		MateriaID:  e.MateriaID,
		ProfesorID: e.ProfesorID,
		Nombre:     e.Nombre,
		Notas:      e.Notas,
	}
	grupo.Normalizar()
	if grupoID == "" {
		grupoID = "nuevo"
	}
	grupo.ID = grupoID
	bloques := make([]domain.BloqueHorario, 0, len(e.Bloques))
	for _, b := range e.Bloques {
		bloques = append(bloques, domain.BloqueHorario{
			GrupoID:       grupoID,
			DiaSemana:     b.DiaSemana,
			InicioMin:     b.InicioMin,
			DuracionMin:   b.DuracionMin,
			DescansoMin:   b.DescansoMin,
			DescansoEnMin: b.DescansoEnMin,
			Modalidad:     b.Modalidad,
			AulaID:        b.AulaID,
		})
	}
	return &grupo, bloques
}

// Listar devuelve los grupos que pasan el filtro, del ciclo más reciente al
// más antiguo y, dentro de cada ciclo, por sede, materia y nombre.
func (s *GruposService) Listar(ctx context.Context, filtro FiltroGrupos) ([]GrupoEnLista, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	detalles, err := st.ListarGrupos(ctx, store.FiltroGrupo{
		Texto:      filtro.Texto,
		SedeID:     filtro.SedeID,
		MateriaID:  filtro.MateriaID,
		ProfesorID: filtro.ProfesorID,
		CicloID:    filtro.CicloID,
		Vigentes:   filtro.Vigentes,
		Dia:        filtro.Dia,
	})
	if err != nil {
		return nil, errorAPI(err)
	}
	hoy := domain.Hoy()
	lista := make([]GrupoEnLista, 0, len(detalles))
	for _, detalle := range detalles {
		item := GrupoEnLista{Resumen: scheduling.ResumirGrupo(detalle, hoy)}
		for _, aula := range detalle.Aulas {
			item.Aulas = append(item.Aulas, aula.Nombre)
		}
		lista = append(lista, item)
	}
	// Los ciclos van del más reciente al más antiguo, como en su propia lista;
	// dentro de cada ciclo, por sede, materia y nombre.
	ciclos, err := st.ListarCiclos(ctx)
	if err != nil {
		return nil, errorAPI(err)
	}
	posicion := make(map[string]int, len(ciclos))
	for i, ciclo := range ciclos {
		posicion[ciclo.ID] = i
	}
	comparar := domain.ComparadorDeTexto()
	slices.SortStableFunc(lista, func(a, b GrupoEnLista) int {
		return cmp.Or(
			cmp.Compare(posicion[a.Resumen.CicloID], posicion[b.Resumen.CicloID]),
			comparar(a.Resumen.Sede, b.Resumen.Sede),
			comparar(a.Resumen.Materia, b.Resumen.Materia),
			comparar(a.Resumen.Nombre, b.Resumen.Nombre),
		)
	})
	return lista, nil
}

// Obtener devuelve un grupo por su identificador, con su horario.
func (s *GruposService) Obtener(ctx context.Context, id string) (domain.GrupoDetalle, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.GrupoDetalle{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	grupo, err := st.ObtenerGrupo(ctx, id)
	return grupo, errorAPI(err)
}

// SugerirNombre propone el nombre de un grupo nuevo de una materia en una sede
// y un ciclo: «Materia – G n», con n siguiente a los que ya hay.
func (s *GruposService) SugerirNombre(ctx context.Context, sedeID, materiaID, cicloID string) (string, error) {
	if sedeID == "" || materiaID == "" || cicloID == "" {
		return "", nil
	}
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return "", err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	materia, err := st.ObtenerMateria(ctx, materiaID)
	if err != nil {
		return "", errorAPI(err)
	}
	n, err := st.SiguienteNumeroDeGrupo(ctx, sedeID, materiaID, cicloID)
	if err != nil {
		return "", errorAPI(err)
	}
	return fmt.Sprintf("%s – G%d", materia.Nombre, n), nil
}

// Revisar aplica las reglas de horario a lo que el usuario lleva capturado,
// sin guardar nada. La interfaz la llama mientras se edita para avisar en vivo.
// exceptoGrupoID es el grupo que se está editando, para que no se compare
// consigo mismo; va vacío cuando el grupo es nuevo.
func (s *GruposService) Revisar(ctx context.Context, exceptoGrupoID string, entrada GrupoEntrada) (RevisionEnVivo, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return RevisionEnVivo{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	// Un grupo no cambia de sede: si la entrada no la trae, es la del grupo que
	// se edita.
	if exceptoGrupoID != "" && entrada.SedeID == "" {
		existente, err := st.ObtenerGrupo(ctx, exceptoGrupoID)
		if err != nil {
			return RevisionEnVivo{}, errorAPI(err)
		}
		entrada.SedeID = existente.Grupo.SedeID
	}
	revisado, err := s.revisarHorario(ctx, st, entrada, exceptoGrupoID)
	return revisado, errorAPI(err)
}

// Crear guarda un grupo nuevo con su horario. El backend es la autoridad: si
// el horario pisa una clase del profesor, cae fuera de su disponibilidad o se
// pasa de su máximo de horas, no se guarda; si deja dos clases en sedes
// distintas demasiado seguidas, exige confirmación.
func (s *GruposService) Crear(ctx context.Context, entrada GrupoEntrada) (domain.GrupoDetalle, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.GrupoDetalle{}, err
	}
	grupo, bloques := entrada.aGrupo("")
	if err := validarGrupo(grupo, bloques); err != nil {
		return domain.GrupoDetalle{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()

	var guardado domain.GrupoDetalle
	err = st.EnTransaccion(ctx, func(tx *store.Store) error {
		if err := revisarDatos(ctx, tx, grupo, ""); err != nil {
			return err
		}
		revisado, err := s.revisarHorario(ctx, tx, entrada, "")
		if err != nil {
			return err
		}
		if err := decidirGuardado(revisado.Revision, entrada.ConfirmarTraslado); err != nil {
			return err
		}
		if err := tx.CrearGrupo(ctx, grupo, bloques); err != nil {
			return err
		}
		guardado, err = tx.ObtenerGrupo(ctx, grupo.ID)
		return err
	})
	return guardado, errorAPI(err)
}

// Actualizar guarda los campos editables de un grupo y reemplaza su horario.
// El grupo no cambia de sede: se queda en la suya.
func (s *GruposService) Actualizar(ctx context.Context, id string, entrada GrupoEntrada) (domain.GrupoDetalle, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.GrupoDetalle{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	existente, err := st.ObtenerGrupo(ctx, id)
	if err != nil {
		return domain.GrupoDetalle{}, errorAPI(err)
	}
	entrada.SedeID = existente.Grupo.SedeID
	grupo, bloques := entrada.aGrupo(id)
	if err := validarGrupo(grupo, bloques); err != nil {
		return domain.GrupoDetalle{}, err
	}

	var guardado domain.GrupoDetalle
	err = st.EnTransaccion(ctx, func(tx *store.Store) error {
		if err := revisarDatos(ctx, tx, grupo, id); err != nil {
			return err
		}
		revisado, err := s.revisarHorario(ctx, tx, entrada, id)
		if err != nil {
			return err
		}
		if err := decidirGuardado(revisado.Revision, entrada.ConfirmarTraslado); err != nil {
			return err
		}
		if err := tx.ActualizarGrupo(ctx, grupo, bloques); err != nil {
			return err
		}
		guardado, err = tx.ObtenerGrupo(ctx, id)
		return err
	})
	return guardado, errorAPI(err)
}

// Eliminar borra un grupo y su horario.
func (s *GruposService) Eliminar(ctx context.Context, id string) error {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	return errorAPI(st.EliminarGrupo(ctx, id))
}

// validarGrupo revisa lo que no depende de la base: los campos del grupo y
// cada bloque por separado. Un grupo necesita al menos una clase a la semana.
func validarGrupo(grupo *domain.Grupo, bloques []domain.BloqueHorario) error {
	errs := grupo.Validar()
	if len(bloques) == 0 {
		errs = append(errs, domain.ErrorCampo{Campo: "bloques", Mensaje: "El grupo necesita al menos una clase a la semana."})
	}
	errs = append(errs, scheduling.ValidarBloques(bloques)...)
	if errs.Valida() {
		return nil
	}
	return errorAPI(errs)
}

// revisarDatos comprueba, antes de mirar el horario, que la materia del grupo
// siga existiendo y que su nombre esté libre en el ciclo y la sede. Así los
// problemas de datos se avisan antes que los de horario.
func revisarDatos(ctx context.Context, st *store.Store, grupo *domain.Grupo, exceptoID string) error {
	if _, err := st.ObtenerMateria(ctx, grupo.MateriaID); err != nil {
		if errors.Is(err, store.ErrNoEncontrado) {
			return errorAPI(domain.ErroresValidacion{{Campo: "materiaId", Mensaje: "La materia ya no existe."}})
		}
		return errorAPI(err)
	}
	libre, err := st.NombreGrupoLibre(ctx, grupo, exceptoID)
	if err != nil {
		return errorAPI(err)
	}
	if !libre {
		return errorAPI(&store.ErrorDuplicado{Entidad: "un grupo", Campo: "nombre en ese ciclo"})
	}
	return nil
}

// revisarHorario aplica las reglas de §7 del spec al horario de la entrada,
// con lo que hay en la base en este momento. grupoID es el del grupo que se
// edita, o vacío si es nuevo: un grupo no choca consigo mismo.
func (s *GruposService) revisarHorario(ctx context.Context, st *store.Store, entrada GrupoEntrada, grupoID string) (RevisionEnVivo, error) {
	_, bloques := entrada.aGrupo(grupoID)
	revisado := RevisionEnVivo{
		Revision: scheduling.Revision{
			Errores: scheduling.ValidarBloques(bloques),
			Horas:   scheduling.HorasSemanales(bloques),
		},
	}
	// Sin ciclo no se sabe contra qué comparar: solo se revisan los bloques.
	if entrada.CicloID == "" {
		revisado.Revision.Conflictos = scheduling.ConflictosInternos(bloques)
		return revisado, nil
	}

	ciclo, err := st.ObtenerCiclo(ctx, entrada.CicloID)
	if errors.Is(err, store.ErrNoEncontrado) {
		return revisado, errorAPI(domain.ErroresValidacion{{Campo: "cicloId", Mensaje: "El ciclo ya no existe."}})
	}
	if err != nil {
		return revisado, err
	}
	cfg, err := st.Configuracion(ctx)
	if err != nil {
		return revisado, err
	}
	revisado.MaximoHoras = cfg.MaximoHorasProfesor
	revisado.MargenEntreSedesMin = cfg.MargenEntreSedesMin

	contexto := scheduling.ContextoHorario{
		Ciclo:               ciclo,
		SedeID:              entrada.SedeID,
		MaximoHoras:         cfg.MaximoHorasProfesor,
		MargenEntreSedesMin: cfg.MargenEntreSedesMin,
	}
	if entrada.ProfesorID != nil && *entrada.ProfesorID != "" {
		if _, err := st.ObtenerProfesor(ctx, *entrada.ProfesorID); err != nil {
			if errors.Is(err, store.ErrNoEncontrado) {
				return revisado, errorAPI(domain.ErroresValidacion{{Campo: "profesorId", Mensaje: "El profesor ya no existe."}})
			}
			return revisado, err
		}
		// Una sola consulta trae todos sus grupos, de todas las sedes.
		propios, err := st.GruposDeProfesor(ctx, *entrada.ProfesorID, grupoID)
		if err != nil {
			return revisado, err
		}
		contexto.BloquesDelProfesor = scheduling.BloquesDeGrupos(propios, &ciclo)
		contexto.Cargas = scheduling.CargasDeGrupos(propios)
		revisado.Semana = contexto.BloquesDelProfesor

		// Con disponibilidad capturada, el grupo tiene que caber en ella, sede y
		// horario. Un ciclo terminado es historial: allí no se exige, pero sí se
		// muestra lo que el profesor puede en la sede del grupo.
		filas, err := st.DisponibilidadDeProfesor(ctx, *entrada.ProfesorID)
		if err != nil {
			return revisado, err
		}
		disponibilidad := scheduling.NuevaDisponibilidad(filas)
		revisado.Disponibilidad = disponibilidad.EnSede(entrada.SedeID)
		if scheduling.EstadoCiclo(ciclo, domain.Hoy()) != domain.CicloFinalizado {
			contexto.Disponibilidad = disponibilidad
		}
	}

	aulasIDs := aulasUsadas(bloques)
	if len(aulasIDs) > 0 {
		usuarios, err := st.GruposQueUsanAulas(ctx, aulasIDs, grupoID)
		if err != nil {
			return revisado, err
		}
		contexto.BloquesDeAulas = scheduling.BloquesDeGrupos(usuarios, &ciclo)
	}

	revisado.Revision = scheduling.RevisarHorario(bloques, contexto)
	return revisado, nil
}

// aulasUsadas reúne, sin repetir, las aulas de los bloques.
func aulasUsadas(bloques []domain.BloqueHorario) []string {
	var ids []string
	vistas := map[string]bool{}
	for _, bloque := range bloques {
		if bloque.AulaID != nil && !vistas[*bloque.AulaID] {
			vistas[*bloque.AulaID] = true
			ids = append(ids, *bloque.AulaID)
		}
	}
	return ids
}

// decidirGuardado convierte la revisión en lo que debe pasar: nada, un error
// que bloquea o una petición de confirmación.
func decidirGuardado(revision scheduling.Revision, confirmarTraslado bool) error {
	switch {
	case len(revision.Errores) > 0:
		return errorAPI(revision.Errores)
	case len(revision.Conflictos) > 0:
		// Un choque contra otro grupo del profesor no es lo mismo que dos
		// clases de este grupo que se pisan entre sí.
		mensaje := "Dos clases de este grupo se pisan el mismo día. Corrige los días marcados."
		for _, conflicto := range revision.Conflictos {
			if conflicto.Con.GrupoID != "" {
				mensaje = "El profesor ya tiene clase en ese horario. Corrige los días marcados."
				break
			}
		}
		return &ErrorAPI{Tipo: tipoConflicto, Mensaje: mensaje, Revision: &revision}
	case revision.ExcesoDeHoras != nil:
		return &ErrorAPI{
			Tipo: tipoConflicto,
			Mensaje: fmt.Sprintf("Supera el máximo de horas: quedaría con %s de clase por semana y el máximo es %s.",
				domain.FormatearDuracion(revision.ExcesoDeHoras.TotalMin), domain.FormatearDuracion(revision.ExcesoDeHoras.MaximoMin)),
			Revision: &revision,
		}
	case len(revision.Traslados) > 0 && !confirmarTraslado:
		return &ErrorAPI{
			Tipo:     tipoConfirmacion,
			Mensaje:  "Hay clases en sedes distintas demasiado seguidas. Revísalas y confirma si quieres continuar.",
			Revision: &revision,
		}
	}
	return nil
}

// ColisionesSinResolver devuelve las clases ya guardadas del mismo profesor
// que se pisan (ver scheduling.ColisionesExistentes). Es el aviso que la
// interfaz mantiene a la vista en sus listados hasta que el usuario las
// corrige. Va vacío si no hay ninguna.
func (s *GruposService) ColisionesSinResolver(ctx context.Context) ([]scheduling.Colision, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	grupos, err := st.GruposConProfesor(ctx)
	if err != nil {
		return nil, errorAPI(err)
	}
	return scheduling.ColisionesExistentes(grupos, nil), nil
}
