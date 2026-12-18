package main

import (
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

// Exportacion es el resultado de exportar un ciclo a Excel.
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
func (s *CiclosService) Listar() ([]CicloConEstado, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada()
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

// ExportarExcel genera el libro de un ciclo: una hoja por sede con sus grupos
// y una hoja con todos los profesores y sus horas (ver reports.CicloExcel).
func (s *CiclosService) ExportarExcel(id string) (Exportacion, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return Exportacion{}, err
	}
	ctx, cancel := contextoDeLlamada()
	defer cancel()

	ciclo, err := st.ObtenerCiclo(ctx, id)
	if err != nil {
		return Exportacion{}, errorAPI(err)
	}
	sedes, err := st.ListarSedes(ctx, store.FiltroSede{})
	if err != nil {
		return Exportacion{}, errorAPI(err)
	}
	profesores, err := st.ListarProfesores(ctx)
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
	resultado, err := guardarExportacion(reports.NombreArchivoCiclo(ciclo), contenido.Bytes())
	return resultado, errorAPI(err)
}
