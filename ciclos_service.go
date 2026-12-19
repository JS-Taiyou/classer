package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/reports"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// CiclosService expone los ciclos y la exportación a Excel. Los ciclos son
// globales: no pertenecen a ninguna sede.
type CiclosService struct {
	conexion *conexion
}

// CicloConEstado es un ciclo con su situación respecto a la fecha de hoy.
type CicloConEstado struct {
	Ciclo  domain.Ciclo       `json:"ciclo"`
	Estado domain.EstadoCiclo `json:"estado"`
	// PorDefecto señala el ciclo que se preselecciona al abrir un grupo.
	PorDefecto bool `json:"porDefecto"`
}

// Exportacion es el resultado de exportar a Excel: un ciclo, o el horario de
// un profesor.
type Exportacion struct {
	// Ruta es dónde quedó el archivo en la aplicación de escritorio. Queda
	// vacía si el usuario canceló el diálogo de guardar.
	Ruta string `json:"ruta"`
	// NombreArchivo es el nombre con que se propone guardar el libro.
	NombreArchivo string `json:"nombreArchivo"`
	// ContenidoBase64 trae el libro cuando no hay ventana nativa que lo guarde
	// (modo servidor) y lo descarga el navegador. Va en base64 para viajar
	// como texto.
	ContenidoBase64 string `json:"contenidoBase64,omitempty"`
}

// Listar devuelve todos los ciclos, del que empieza más recientemente al más
// antiguo, con su estado.
func (s *CiclosService) Listar(ctx context.Context) ([]CicloConEstado, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	ciclos, err := st.ListarCiclos(ctx)
	if err != nil {
		return nil, errorAPI(err)
	}

	hoy := domain.Hoy()
	porDefecto, _ := scheduling.CicloPorDefecto(ciclos, hoy)
	resultado := make([]CicloConEstado, 0, len(ciclos))
	for i, ciclo := range ciclos {
		resultado = append(resultado, CicloConEstado{
			Ciclo:      ciclo,
			Estado:     scheduling.EstadoCiclo(ciclo, hoy),
			PorDefecto: i == porDefecto,
		})
	}
	return resultado, nil
}

// Obtener devuelve un ciclo por su identificador.
func (s *CiclosService) Obtener(ctx context.Context, id string) (domain.Ciclo, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Ciclo{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	ciclo, err := st.ObtenerCiclo(ctx, id)
	return ciclo, errorAPI(err)
}

// CicloEntrada son los campos editables de un ciclo. Las fechas van como AAAA-MM-DD.
type CicloEntrada struct {
	Nombre      string `json:"nombre"`
	Duracion    string `json:"duracion"`
	FechaInicio string `json:"fechaInicio"`
	FechaFin    string `json:"fechaFin"`
	// AceptarColisiones declara que el usuario sabe que las fechas nuevas
	// dejan clases del mismo profesor pisándose y que lo resolverá después.
	// Solo hace falta cuando el backend lo pide (ver Actualizar).
	AceptarColisiones bool `json:"aceptarColisiones"`
}

// aCiclo convierte la entrada en el modelo, ya normalizado.
func (e CicloEntrada) aCiclo() domain.Ciclo {
	ciclo := domain.Ciclo{
		Nombre:      e.Nombre,
		Duracion:    domain.DuracionCiclo(e.Duracion),
		FechaInicio: domain.Date(e.FechaInicio),
		FechaFin:    domain.Date(e.FechaFin),
	}
	ciclo.Normalizar()
	return ciclo
}

// FechaFinSugerida propone el último día de un ciclo: el mismo día de mes N
// meses después del inicio, menos un día. La interfaz la pide cuando cambian
// el inicio o la duración; el usuario puede corregirla.
func (s *CiclosService) FechaFinSugerida(inicio, duracion string) (string, error) {
	fecha, err := domain.ParsearFecha(inicio)
	if err != nil {
		return "", &ErrorAPI{Tipo: tipoValidacion, Mensaje: "Indica una fecha de inicio válida para proponer el fin."}
	}
	d := domain.DuracionCiclo(duracion)
	if !d.Valida() {
		return "", &ErrorAPI{Tipo: tipoValidacion, Mensaje: "La duración no es válida."}
	}
	return scheduling.FechaFinSugerida(fecha, d).String(), nil
}

// Crear guarda un ciclo nuevo.
func (s *CiclosService) Crear(ctx context.Context, entrada CicloEntrada) (domain.Ciclo, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Ciclo{}, err
	}
	ciclo := entrada.aCiclo()
	if errs := ciclo.Validar(); !errs.Valida() {
		return domain.Ciclo{}, errorAPI(errs)
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if err := st.CrearCiclo(ctx, &ciclo); err != nil {
		return domain.Ciclo{}, errorAPI(err)
	}
	return ciclo, nil
}

// Actualizar guarda los campos editables de un ciclo existente. Si las fechas
// nuevas hacen que clases del mismo profesor se pisan, no guarda hasta que la
// entrada traiga AceptarColisiones (ver revisarColisionesDeCiclo).
func (s *CiclosService) Actualizar(ctx context.Context, id string, entrada CicloEntrada) (domain.Ciclo, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Ciclo{}, err
	}
	ciclo := entrada.aCiclo()
	if errs := ciclo.Validar(); !errs.Valida() {
		return domain.Ciclo{}, errorAPI(errs)
	}
	ciclo.ID = id
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	// La revisión y el guardado van juntos: contra una base en la red, otro
	// usuario podría cambiar un horario entre una cosa y la otra.
	err = st.EnTransaccion(ctx, func(tx *store.Store) error {
		if err := revisarColisionesDeCiclo(ctx, tx, ciclo, entrada.AceptarColisiones); err != nil {
			return err
		}
		return tx.ActualizarCiclo(ctx, &ciclo)
	})
	if err != nil {
		return domain.Ciclo{}, errorAPI(err)
	}
	guardado, err := st.ObtenerCiclo(ctx, id)
	return guardado, errorAPI(err)
}

// revisarColisionesDeCiclo mira si las fechas nuevas de un ciclo hacen que dos
// clases del mismo profesor, que hasta ahora no se pisaban, empiecen a
// pisarse. Solo pueden ser una clase de un grupo de este ciclo con la de otro
// ciclo que ahora le solape: los demás ciclos no cambian. Si hay choques
// nuevos, devuelve un error de tipo colisiones con su detalle, salvo que el
// usuario ya haya aceptado que lo resolverá después.
func revisarColisionesDeCiclo(ctx context.Context, st *store.Store, nuevo domain.Ciclo, aceptar bool) error {
	actual, err := st.ObtenerCiclo(ctx, nuevo.ID)
	if err != nil {
		if errors.Is(err, store.ErrNoEncontrado) {
			return &ErrorAPI{Tipo: tipoNoEncontrado, Mensaje: "Este ciclo ya no existe. Puede que otro usuario lo haya borrado."}
		}
		return err
	}
	if actual.FechaInicio == nuevo.FechaInicio && actual.FechaFin == nuevo.FechaFin {
		return nil
	}
	delCiclo, err := st.GruposDeCiclo(ctx, nuevo.ID)
	if err != nil || len(delCiclo) == 0 {
		return err
	}
	// Un ciclo sin grupos con profesor no puede dejar nada pisándose.
	ids := idsDeProfesores(delCiclo)
	if len(ids) == 0 {
		return nil
	}
	// Todos los grupos de esos profesores, los de este ciclo incluidos.
	grupos, err := st.GruposDeProfesores(ctx, ids)
	if err != nil {
		return err
	}
	esDelCiclo := func(grupo domain.GrupoDetalle) bool { return grupo.Grupo.CicloID == nuevo.ID }
	antes := scheduling.ColisionesExistentes(grupos, esDelCiclo)
	for i := range grupos {
		if esDelCiclo(grupos[i]) {
			grupos[i].Ciclo = nuevo
		}
	}
	nuevas := scheduling.ColisionesNuevas(antes, scheduling.ColisionesExistentes(grupos, esDelCiclo))
	if len(nuevas) == 0 || aceptar {
		return nil
	}
	plural := "colisiones"
	if len(nuevas) == 1 {
		plural = "colisión"
	}
	return &ErrorAPI{
		Tipo: tipoColisiones,
		Mensaje: fmt.Sprintf("Con estas fechas, %d clases del mismo profesor se pisan: habría %d %s sin resolver. Corrige el horario o marca que lo resolverás después.",
			scheduling.CuentaClases(nuevas), len(nuevas), plural),
		Colisiones: nuevas,
	}
}

// Eliminar borra un ciclo que ya no tiene grupos.
func (s *CiclosService) Eliminar(ctx context.Context, id string) error {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	return errorAPI(st.EliminarCiclo(ctx, id))
}

// ExportarExcel genera el libro de un ciclo: una hoja con todos los profesores
// y sus horas, la primera, y una hoja por sede con sus grupos (ver
// reports.CicloExcel).
func (s *CiclosService) ExportarExcel(ctx context.Context, id string) (Exportacion, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return Exportacion{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()

	ciclo, err := st.ObtenerCiclo(ctx, id)
	if err != nil {
		return Exportacion{}, errorAPI(err)
	}
	sedes, err := st.ListarSedes(ctx, store.FiltroSede{})
	if err != nil {
		return Exportacion{}, errorAPI(err)
	}
	profesores, err := st.ListarProfesores(ctx, store.FiltroProfesor{})
	if err != nil {
		return Exportacion{}, errorAPI(err)
	}
	grupos, err := st.GruposDeCiclo(ctx, id)
	if err != nil {
		return Exportacion{}, errorAPI(err)
	}

	// El diálogo de guardar puede tardar lo que el usuario quiera: el libro se
	// genera antes de que venza el plazo de la llamada.
	contenido, err := reports.CicloExcel(reports.DatosCiclo{Grupos: grupos, Sedes: sedes, Profesores: profesores})
	if err != nil {
		return Exportacion{}, errorAPI(fmt.Errorf("no se pudo generar el archivo: %w", err))
	}
	resultado, err := guardarExportacion("Exportar ciclo a Excel", reports.NombreArchivoCiclo(ciclo), contenido.Bytes())
	return resultado, errorAPI(err)
}
