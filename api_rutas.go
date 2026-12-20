package main

import (
	"encoding/base64"
	"mime"
	"net/http"
	"net/url"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
)

// operaciones es la tabla completa de la API. Cada fila aparece, en este orden,
// en el índice (GET /api/v1) y en docs/API.md.
func (a *api) operaciones() []operacion {
	return []operacion{
		consulta("/estado", "Cómo está la base de datos: si hay conexión guardada, si responde y con qué versión del servidor. No incluye la cadena de conexión.",
			a.estado),

		// Sedes
		consulta("/sedes", "Lista las sedes. `q` busca por nombre o dirección.",
			func(r *http.Request) ([]domain.Sede, error) {
				return a.sedes.Listar(r.Context(), r.URL.Query().Get("q"))
			}),
		alta("/sedes", "Crea una sede.",
			func(r *http.Request, e SedeEntrada) (domain.Sede, error) { return a.sedes.Crear(r.Context(), e) }),
		consulta("/sedes/{id}", "Devuelve una sede.",
			func(r *http.Request) (domain.Sede, error) { return a.sedes.Obtener(r.Context(), r.PathValue("id")) }),
		cambio("/sedes/{id}", "Actualiza una sede.",
			func(r *http.Request, e SedeEntrada) (domain.Sede, error) {
				return a.sedes.Actualizar(r.Context(), r.PathValue("id"), e)
			}),
		baja("/sedes/{id}", "Borra una sede. No se puede si tiene aulas, grupos o ciclos.",
			func(r *http.Request) error { return a.sedes.Eliminar(r.Context(), r.PathValue("id")) }),
		consulta("/sedes/{id}/dependencias", "Qué usa a una sede y se lo impediría borrar, con el número de filas de cada tabla.",
			func(r *http.Request) (map[string]int, error) {
				return a.sedes.Dependencias(r.Context(), r.PathValue("id"))
			}),

		// Aulas
		consulta("/aulas", "Lista las aulas. `sedeId` las deja en una sola sede; `q` busca por nombre.",
			func(r *http.Request) ([]domain.Aula, error) {
				q := r.URL.Query()
				return a.aulas.Listar(r.Context(), q.Get("sedeId"), q.Get("q"))
			}),
		alta("/aulas", "Crea un aula en la sede indicada por `sedeId`.",
			func(r *http.Request, e AulaEntrada) (domain.Aula, error) { return a.aulas.Crear(r.Context(), e) }),
		consulta("/aulas/{id}", "Devuelve un aula.",
			func(r *http.Request) (domain.Aula, error) { return a.aulas.Obtener(r.Context(), r.PathValue("id")) }),
		cambio("/aulas/{id}", "Actualiza un aula.",
			func(r *http.Request, e AulaEntrada) (domain.Aula, error) {
				return a.aulas.Actualizar(r.Context(), r.PathValue("id"), e)
			}),
		baja("/aulas/{id}", "Borra un aula. No se puede si algún grupo la usa.",
			func(r *http.Request) error { return a.aulas.Eliminar(r.Context(), r.PathValue("id")) }),

		// Profesores
		consulta("/profesores", "Lista los profesores con sus horas de clase por semana, sus sedes y, en `sedesDisponibles`, dónde tienen disponibilidad capturada. `q` busca por nombre, RFC o correo.",
			func(r *http.Request) ([]ProfesorEnLista, error) {
				return a.profesores.Listar(r.Context(), r.URL.Query().Get("q"))
			}),
		alta("/profesores", "Crea un profesor.",
			func(r *http.Request, e ProfesorEntrada) (domain.Profesor, error) {
				return a.profesores.Crear(r.Context(), e)
			}),
		consulta("/profesores/{id}", "La ficha de un profesor: sus datos, su carga semanal, sus grupos y sus clases en colisión.",
			func(r *http.Request) (FichaDeProfesor, error) {
				return a.profesores.Ficha(r.Context(), r.PathValue("id"))
			}),
		cambio("/profesores/{id}", "Actualiza un profesor.",
			func(r *http.Request, e ProfesorEntrada) (domain.Profesor, error) {
				return a.profesores.Actualizar(r.Context(), r.PathValue("id"), e)
			}),
		baja("/profesores/{id}", "Borra un profesor. No se puede si tiene grupos.",
			func(r *http.Request) error { return a.profesores.Eliminar(r.Context(), r.PathValue("id")) }),
		consulta("/profesores/{id}/dependencias", "Qué usa a un profesor y le impediría borrarse, con el número de filas de cada tabla.",
			func(r *http.Request) (map[string]int, error) {
				return a.profesores.Dependencias(r.Context(), r.PathValue("id"))
			}),
		consulta("/profesores/{id}/ciclos", "Los ciclos del profesor y cuántos grupos tiene en cada uno.",
			func(r *http.Request) ([]CicloConClases, error) {
				return a.profesores.CiclosDelProfesor(r.Context(), r.PathValue("id"))
			}),
		consulta("/profesores/{id}/disponibilidad", "En qué sedes, días y horarios puede dar clase el profesor, en franjas. Vacía si no la tiene capturada: entonces puede en cualquier sede y a cualquier hora.",
			func(r *http.Request) (DisponibilidadEntrada, error) {
				return a.profesores.ObtenerDisponibilidad(r.Context(), r.PathValue("id"))
			}),
		cambio("/profesores/{id}/disponibilidad", "Reemplaza toda su disponibilidad. Si con la nueva algún grupo suyo de un ciclo sin terminar quedara con una clase fuera, responde 409 con tipo `conflicto`, con los grupos en `errores`, y no guarda.",
			func(r *http.Request, e DisponibilidadEntrada) (DisponibilidadEntrada, error) {
				return a.profesores.GuardarDisponibilidad(r.Context(), r.PathValue("id"), e)
			}),
		a.excelDeProfesor(),

		// Materias
		consulta("/materias", "Lista las materias con el número de grupos de cada una. `q` busca por nombre o código.",
			func(r *http.Request) ([]MateriaEnLista, error) {
				return a.materias.Listar(r.Context(), r.URL.Query().Get("q"))
			}),
		alta("/materias", "Crea una materia.",
			func(r *http.Request, e MateriaEntrada) (domain.Materia, error) {
				return a.materias.Crear(r.Context(), e)
			}),
		consulta("/materias/{id}", "Devuelve una materia.",
			func(r *http.Request) (domain.Materia, error) {
				return a.materias.Obtener(r.Context(), r.PathValue("id"))
			}),
		cambio("/materias/{id}", "Actualiza una materia.",
			func(r *http.Request, e MateriaEntrada) (domain.Materia, error) {
				return a.materias.Actualizar(r.Context(), r.PathValue("id"), e)
			}),
		baja("/materias/{id}", "Borra una materia. No se puede si tiene grupos.",
			func(r *http.Request) error { return a.materias.Eliminar(r.Context(), r.PathValue("id")) }),
		consulta("/materias/{id}/dependencias", "Qué usa a una materia y le impediría borrarse, con el número de filas de cada tabla.",
			func(r *http.Request) (map[string]int, error) {
				return a.materias.Dependencias(r.Context(), r.PathValue("id"))
			}),
		consulta("/materias/{id}/grupos", "Los grupos de una materia en un ciclo. Requiere `cicloId`; para verlos en todos los ciclos, usa GET /grupos con `materiaId`.",
			func(r *http.Request) ([]scheduling.ResumenDeGrupo, error) {
				cicloID := r.URL.Query().Get("cicloId")
				if cicloID == "" {
					return nil, errorDeAPI("Indica el ciclo con el parámetro cicloId.")
				}
				return a.materias.Grupos(r.Context(), r.PathValue("id"), cicloID)
			}),

		// Ciclos
		consulta("/ciclos", "Lista los ciclos con su estado (activo, programado o finalizado) y cuál se toma por defecto al abrir un grupo.",
			func(r *http.Request) ([]CicloConEstado, error) { return a.ciclos.Listar(r.Context()) }),
		alta("/ciclos", "Crea un ciclo. Las fechas van como AAAA-MM-DD.",
			func(r *http.Request, e CicloEntrada) (domain.Ciclo, error) { return a.ciclos.Crear(r.Context(), e) }),
		consulta("/ciclos/fecha-fin", "Propone el último día de un ciclo a partir de su inicio y su duración.",
			func(r *http.Request) (fechaFin, error) {
				fecha, err := a.ciclos.FechaFinSugerida(r.URL.Query().Get("inicio"), r.URL.Query().Get("duracion"))
				return fechaFin{FechaFin: fecha}, err
			}),
		consulta("/ciclos/{id}", "Devuelve un ciclo.",
			func(r *http.Request) (domain.Ciclo, error) { return a.ciclos.Obtener(r.Context(), r.PathValue("id")) }),
		cambio("/ciclos/{id}", "Actualiza un ciclo. Si las fechas nuevas dejan clases del mismo profesor pisándose, responde 409 con tipo `colisiones`; repite la petición con `aceptarColisiones` para aceptarlo.",
			func(r *http.Request, e CicloEntrada) (domain.Ciclo, error) {
				return a.ciclos.Actualizar(r.Context(), r.PathValue("id"), e)
			}),
		baja("/ciclos/{id}", "Borra un ciclo. No se puede si tiene grupos.",
			func(r *http.Request) error { return a.ciclos.Eliminar(r.Context(), r.PathValue("id")) }),
		a.excelDeCiclo(),

		// Grupos
		consulta("/grupos", "Lista los grupos. Filtros: `q`, `sedeId`, `materiaId`, `profesorId`, `cicloId` y `dia` (1 es lunes); `vigentes=true` deja solo los de ciclos sin terminar.",
			func(r *http.Request) ([]GrupoEnLista, error) {
				filtro, e := filtroDeGrupos(r.URL.Query())
				if e != nil {
					return nil, e.api
				}
				return a.grupos.Listar(r.Context(), filtro)
			}),
		alta("/grupos", "Crea un grupo con su horario. Si el profesor tiene disponibilidad capturada, la sede y cada clase tienen que caber en ella; si no, 422 con el error en `profesorId` o en el bloque. Si queda con clases pegadas en sedes distintas, responde 409 con tipo `confirmacion` y la revisión; repite la petición con `confirmarTraslado` para aceptarlo.",
			func(r *http.Request, e GrupoEntrada) (domain.GrupoDetalle, error) {
				return a.grupos.Crear(r.Context(), e)
			}),
		consulta("/grupos/colisiones", "Las clases del mismo profesor que se pisan entre ciclos y todavía no se resuelven.",
			func(r *http.Request) ([]scheduling.Colision, error) {
				return a.grupos.ColisionesSinResolver(r.Context())
			}),
		a.revisarGrupo(),
		consulta("/grupos/sugerir-nombre", "El nombre que Classer propone a un grupo nuevo: la materia y el número que le toca.",
			func(r *http.Request) (nombreSugerido, error) {
				q := r.URL.Query()
				nombre, err := a.grupos.SugerirNombre(r.Context(), q.Get("sedeId"), q.Get("materiaId"), q.Get("cicloId"))
				return nombreSugerido{Nombre: nombre}, err
			}),
		consulta("/grupos/{id}", "Devuelve un grupo con su horario, su sede, su materia, su profesor y sus aulas.",
			func(r *http.Request) (domain.GrupoDetalle, error) {
				return a.grupos.Obtener(r.Context(), r.PathValue("id"))
			}),
		cambio("/grupos/{id}", "Reemplaza los datos y el horario de un grupo. Responde 409 igual que al crear.",
			func(r *http.Request, e GrupoEntrada) (domain.GrupoDetalle, error) {
				return a.grupos.Actualizar(r.Context(), r.PathValue("id"), e)
			}),
		baja("/grupos/{id}", "Borra un grupo con su horario.",
			func(r *http.Request) error { return a.grupos.Eliminar(r.Context(), r.PathValue("id")) }),

		// Vistas
		consulta("/calendario", "La semana de un ciclo para el calendario: sus clases, ya coloreadas y con las que se pisan marcadas. Sin `cicloId` se toma el ciclo por defecto; `sedeId`, `materiaId`, `profesorId` y `gruposIds` (separados por comas) filtran.",
			func(r *http.Request) (CalendarioSemanal, error) {
				return a.calendarios.Ver(r.Context(), filtroDeCalendario(r.URL.Query()))
			}),
		consulta("/busqueda/{tipo}", "La búsqueda avanzada. `tipo`: profesores, sedes, materias, grupos o aulas. Filtros: `cicloId`, `vigentes`, `sedeId`, `materiaId`, `profesorId`, `aulaId`, `dia`, `modalidad`, `inicioDesde`, `inicioHasta`, `horasDesde` y `horasHasta` (las horas, como 16:00 o en minutos).",
			func(r *http.Request) (scheduling.ResultadoDeBusqueda, error) {
				tipo := scheduling.TipoDeResultado(r.PathValue("tipo"))
				if !tipo.Valida() {
					return scheduling.ResultadoDeBusqueda{}, errorDeAPI("El tipo de resultado debe ser profesores, sedes, materias, grupos o aulas.")
				}
				criterios, e := criteriosDeBusqueda(r.URL.Query())
				if e != nil {
					return scheduling.ResultadoDeBusqueda{}, e.api
				}
				return a.busqueda.Buscar(r.Context(), tipo, criterios)
			}),

		// Configuración
		consulta("/configuracion", "Los ajustes globales: duración del ciclo por defecto, máximo de horas por profesor y margen entre sedes.",
			func(r *http.Request) (domain.Configuracion, error) { return a.configuracion.Obtener(r.Context()) }),
		cambio("/configuracion", "Guarda los ajustes globales.",
			func(r *http.Request, e ConfiguracionEntrada) (domain.Configuracion, error) {
				return a.configuracion.Guardar(r.Context(), e)
			}),

		// Todos los datos
		a.vaciar(),
	}
}

// estadoDeAPI es cómo llega el estado de la conexión. Sin la cadena de
// conexión: lleva la contraseña.
type estadoDeAPI struct {
	Configurada bool   `json:"configurada"`
	Conectada   bool   `json:"conectada"`
	Detalle     string `json:"detalle"`
}

func (a *api) estado(r *http.Request) (estadoDeAPI, error) {
	estado := a.app.Estado(r.Context())
	return estadoDeAPI{Configurada: estado.Configurada, Conectada: estado.Conectada, Detalle: estado.Detalle}, nil
}

// fechaFin es la respuesta de GET /ciclos/fecha-fin.
type fechaFin struct {
	FechaFin string `json:"fechaFin"`
}

// nombreSugerido es la respuesta de GET /grupos/sugerir-nombre.
type nombreSugerido struct {
	Nombre string `json:"nombre"`
}

// revisarEntrada es el cuerpo de POST /grupos/revisar.
type revisarEntrada struct {
	GrupoEntrada
	// ExceptoGrupoId es el grupo que se está editando: el horario que se revisa
	// no choca con las clases que ese grupo ya tiene. Se omite al abrir uno nuevo.
	ExceptoGrupoID string `json:"exceptoGrupoId,omitempty"`
}

// revisarGrupo arma POST /grupos/revisar: la revisión en vivo de un horario,
// sin guardarlo.
func (a *api) revisarGrupo() operacion {
	return conCuerpo[revisarEntrada, RevisionEnVivo](http.MethodPost, http.StatusOK, "/grupos/revisar",
		"Revisa un horario sin guardarlo: qué impide guardarlo (choque con otra clase del profesor, clase fuera de su disponibilidad, pasarse del máximo de horas) y qué solo avisa (aula ocupada, clases pegadas en sedes distintas). Es lo que la interfaz consulta al capturar. `disponibilidad` trae las franjas del profesor en la sede del grupo.",
		func(r *http.Request, e revisarEntrada) (RevisionEnVivo, error) {
			return a.grupos.Revisar(r.Context(), e.ExceptoGrupoID, e.GrupoEntrada)
		})
}

// vaciarEntrada es el cuerpo de POST /datos/vaciar.
type vaciarEntrada struct {
	Confirmacion string `json:"confirmacion"`
}

// vaciarResultado es la respuesta de POST /datos/vaciar: cuántas filas quitó de
// cada tabla.
type vaciarResultado struct {
	Borrado map[string]int64 `json:"borrado"`
}

// vaciar arma POST /datos/vaciar. Como borra todo, exige la palabra de
// confirmación en el cuerpo.
func (a *api) vaciar() operacion {
	return conCuerpo[vaciarEntrada, vaciarResultado](http.MethodPost, http.StatusOK, "/datos/vaciar",
		"Borra todos los datos de la base —sedes, aulas, profesores y su disponibilidad, materias, ciclos, grupos y horarios— y conserva el esquema y los ajustes globales. Exige {\"confirmacion\": \"borrar\"}.",
		func(r *http.Request, e vaciarEntrada) (vaciarResultado, error) {
			borrado, err := a.app.VaciarDatos(r.Context(), e.Confirmacion)
			return vaciarResultado{Borrado: borrado}, err
		})
}

/* Excel */

// tipoXLSX es el tipo MIME de un libro de Excel.
const tipoXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// excelDeCiclo arma GET /ciclos/{id}/excel.
func (a *api) excelDeCiclo() operacion {
	return operacion{
		metodo: http.MethodGet, ruta: "/ciclos/{id}/excel",
		descripcion: "El ciclo en un libro de Excel: una hoja con todos los profesores, la primera, y una por sede con sus grupos. Responde el archivo .xlsx.",
		manejador: func(w http.ResponseWriter, r *http.Request) {
			export, err := a.ciclos.ExportarExcel(r.Context(), r.PathValue("id"))
			if err != nil {
				escribirError(w, err)
				return
			}
			enviarXLSX(w, export)
		},
	}
}

// excelDeProfesor arma GET /profesores/{id}/excel.
func (a *api) excelDeProfesor() operacion {
	return operacion{
		metodo: http.MethodGet, ruta: "/profesores/{id}/excel",
		descripcion: "El horario de un profesor en un libro de Excel: una hoja de resumen y una por ciclo. Requiere `ciclos`, los identificadores separados por comas.",
		manejador: func(w http.ResponseWriter, r *http.Request) {
			export, err := a.profesores.ExportarExcel(r.Context(), r.PathValue("id"), listaDe(r.URL.Query(), "ciclos"))
			if err != nil {
				escribirError(w, err)
				return
			}
			enviarXLSX(w, export)
		},
	}
}

// enviarXLSX responde con el libro. El contenido llega en base64 porque así
// viaja también hacia el navegador; aquí se decodifica para que `curl -o` lo
// guarde tal cual. La API solo existe en el modo servidor, que es el único en
// que guardarExportacion entrega el contenido.
func enviarXLSX(w http.ResponseWriter, export Exportacion) {
	contenido, err := base64.StdEncoding.DecodeString(export.ContenidoBase64)
	if err != nil {
		escribirError(w, &ErrorAPI{Tipo: tipoInterno, Mensaje: "No se pudo generar el archivo."})
		return
	}
	w.Header().Set("Content-Type", tipoXLSX)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": export.NombreArchivo}))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(contenido)
}

/* Filtros de la consulta */

// filtroDeGrupos lee los parámetros de GET /grupos.
func filtroDeGrupos(q url.Values) (FiltroGrupos, *errorDePeticion) {
	dia, _, e := enteroDe(q, "dia")
	if e != nil {
		return FiltroGrupos{}, e
	}
	return FiltroGrupos{
		Texto:      q.Get("q"),
		SedeID:     q.Get("sedeId"),
		MateriaID:  q.Get("materiaId"),
		ProfesorID: q.Get("profesorId"),
		CicloID:    q.Get("cicloId"),
		Vigentes:   ciertoDe(q, "vigentes"),
		Dia:        dia,
	}, nil
}

// filtroDeCalendario lee los parámetros de GET /calendario.
func filtroDeCalendario(q url.Values) FiltroCalendario {
	return FiltroCalendario{
		CicloID:    q.Get("cicloId"),
		SedeID:     q.Get("sedeId"),
		MateriaID:  q.Get("materiaId"),
		ProfesorID: q.Get("profesorId"),
		GruposIDs:  listaDe(q, "gruposIds"),
	}
}

// criteriosDeBusqueda lee los parámetros de GET /busqueda/{tipo}.
func criteriosDeBusqueda(q url.Values) (scheduling.CriteriosDeBusqueda, *errorDePeticion) {
	c := scheduling.CriteriosDeBusqueda{
		CicloID:    q.Get("cicloId"),
		Vigentes:   ciertoDe(q, "vigentes"),
		SedeID:     q.Get("sedeId"),
		MateriaID:  q.Get("materiaId"),
		ProfesorID: q.Get("profesorId"),
		AulaID:     q.Get("aulaId"),
		Modalidad:  domain.ModalidadBloque(q.Get("modalidad")),
	}
	var e *errorDePeticion
	if c.Dia, _, e = enteroDe(q, "dia"); e != nil {
		return c, e
	}
	if c.InicioDesdeMin, e = minutosDe(q, "inicioDesde"); e != nil {
		return c, e
	}
	if c.InicioHastaMin, e = minutosDe(q, "inicioHasta"); e != nil {
		return c, e
	}
	if c.HorasDesdeMin, e = minutosDe(q, "horasDesde"); e != nil {
		return c, e
	}
	if c.HorasHastaMin, e = minutosDe(q, "horasHasta"); e != nil {
		return c, e
	}
	return c, nil
}
