package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// prefijoAPI es donde cuelga la API bajo el servidor de Classer.
const prefijoAPI = "/api/v1"

// api es la API local de Classer, en JSON: todo lo que puede hacer la interfaz
// con los datos, para operar Classer desde scripts y agentes. La sirve el modo
// servidor, y solo acepta peticiones de la propia máquina (ver soloLocal).
//
// Se define con una tabla de operaciones (ver api_rutas.go): de ella salen a la
// vez las rutas y el índice que responde GET /api/v1.
type api struct {
	app           *AppService
	sedes         *SedesService
	aulas         *AulasService
	ciclos        *CiclosService
	configuracion *ConfiguracionService
	profesores    *ProfesoresService
	materias      *MateriasService
	grupos        *GruposService
	calendarios   *CalendariosService
	busqueda      *BusquedaService
}

// nuevaAPI arma la API sobre los servicios de la aplicación.
func nuevaAPI(app *AppService, sedes *SedesService, aulas *AulasService, ciclos *CiclosService,
	configuracion *ConfiguracionService, profesores *ProfesoresService, materias *MateriasService,
	grupos *GruposService, calendarios *CalendariosService, busqueda *BusquedaService) *api {
	return &api{app, sedes, aulas, ciclos, configuracion, profesores, materias, grupos, calendarios, busqueda}
}

// operacion es una fila de la tabla que define la API.
type operacion struct {
	metodo      string
	ruta        string
	descripcion string
	// cuerpo y respuesta nombran los tipos Go del JSON que entra y sale, para
	// que el índice remita a la documentación.
	cuerpo    string
	respuesta string
	manejador http.HandlerFunc
}

// conAPI hace que las peticiones bajo /api/v1 las atienda la API, y las demás
// el servidor de archivos de la interfaz.
func (a *api) conAPI(siguiente http.Handler) http.Handler {
	mux := http.NewServeMux()
	operaciones := a.operaciones()
	for _, op := range operaciones {
		mux.HandleFunc(op.metodo+" "+prefijoAPI+op.ruta, op.manejador)
	}
	mux.HandleFunc("GET "+prefijoAPI, a.indice(operaciones))
	protegido := soloLocal(mux)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != prefijoAPI && !strings.HasPrefix(r.URL.Path, prefijoAPI+"/") {
			siguiente.ServeHTTP(w, r)
			return
		}
		// El enrutador responde por su cuenta, en texto plano, a una ruta que
		// no existe o a un método que no es. Aquí se contesta luego en JSON.
		registro := &conEstado{ResponseWriter: w}
		protegido.ServeHTTP(registro, r)
		if registro.plano {
			mensaje := "Esa operación no existe. Consulta GET " + prefijoAPI + " para ver las que hay."
			if registro.estado == http.StatusMethodNotAllowed {
				mensaje = "Ese método no sirve para esa operación. Consulta GET " + prefijoAPI + "."
			}
			w.Header().Set("X-Content-Type-Options", "nosniff")
			escribirJSON(w, registro.estado, errorEnJSON{Error: errorDeAPI(mensaje)})
		}
	})
}

// conEstado recuerda si el enrutador respondió por su cuenta, en texto plano.
type conEstado struct {
	http.ResponseWriter
	estado int
	plano  bool
}

func (w *conEstado) WriteHeader(estado int) {
	w.estado = estado
	w.plano = (estado == http.StatusNotFound || estado == http.StatusMethodNotAllowed) &&
		strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain")
	if w.plano {
		// Aún no: se responde después, en JSON.
		return
	}
	w.ResponseWriter.WriteHeader(estado)
}

// Unwrap deja que http.ResponseController llegue al escritor de verdad.
func (w *conEstado) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *conEstado) Write(cuerpo []byte) (int, error) {
	if w.plano {
		return len(cuerpo), nil
	}
	return w.ResponseWriter.Write(cuerpo)
}

// indiceDeAPI es lo que responde GET /api/v1: las operaciones que hay.
type indiceDeAPI struct {
	Nombre        string           `json:"nombre"`
	Descripcion   string           `json:"descripcion"`
	Prefijo       string           `json:"prefijo"`
	Documentacion string           `json:"documentacion"`
	Operaciones   []operacionDeAPI `json:"operaciones"`
}

type operacionDeAPI struct {
	Metodo      string `json:"metodo"`
	Ruta        string `json:"ruta"`
	Descripcion string `json:"descripcion"`
	Cuerpo      string `json:"cuerpo,omitempty"`
	Respuesta   string `json:"respuesta,omitempty"`
}

func (a *api) indice(operaciones []operacion) http.HandlerFunc {
	lista := make([]operacionDeAPI, 0, len(operaciones))
	for _, op := range operaciones {
		lista = append(lista, operacionDeAPI{
			Metodo: op.metodo, Ruta: prefijoAPI + op.ruta, Descripcion: op.descripcion,
			Cuerpo: op.cuerpo, Respuesta: op.respuesta,
		})
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		escribirJSON(w, http.StatusOK, indiceDeAPI{
			Nombre:  "API de Classer",
			Prefijo: prefijoAPI,
			Descripcion: "Solo acepta peticiones de esta máquina. Los errores llegan como " +
				`{"error": {"tipo": "…", "mensaje": "…"}}.`,
			Documentacion: "docs/API.md, en el repositorio",
			Operaciones:   lista,
		})
	}
}

// soloLocal deja pasar únicamente las peticiones que vienen de la propia
// máquina. Es lo que mantiene la API local aunque el servidor se exponga a la
// red. Y rechaza las que llegan con otro nombre de anfitrión: una página de
// otro sitio que apuntara a 127.0.0.1 se presentaría con el suyo.
func soloLocal(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !esBucle(r.RemoteAddr) || !esAnfitrionLocal(r.Host) {
			escribirJSON(w, http.StatusForbidden, errorEnJSON{Error: errorDeAPI("La API de Classer solo acepta peticiones desde esta máquina.")})
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}

// esBucle indica si una dirección (con o sin puerto) es de bucle invertido.
func esBucle(direccion string) bool {
	if host, _, err := net.SplitHostPort(direccion); err == nil {
		direccion = host
	}
	ip := net.ParseIP(direccion)
	return ip != nil && ip.IsLoopback()
}

// esAnfitrionLocal indica si el nombre con que se alcanzó al servidor es el de
// esta máquina: su IP de bucle invertido o «localhost».
func esAnfitrionLocal(anfitrion string) bool {
	nombre := anfitrion
	if host, _, err := net.SplitHostPort(anfitrion); err == nil {
		nombre = host
	}
	if ip := net.ParseIP(nombre); ip != nil {
		return ip.IsLoopback()
	}
	nombre = strings.ToLower(nombre)
	return nombre == "localhost" || strings.HasSuffix(nombre, ".localhost")
}

/* Armadores de operaciones: cada uno fija el método, el estado con que
   responde y cómo se lee la petición. */

// consulta arma una operación de lectura: no lleva cuerpo y responde 200.
func consulta[Out any](ruta, descripcion string, llamar func(r *http.Request) (Out, error)) operacion {
	return operacion{
		metodo: http.MethodGet, ruta: ruta, descripcion: descripcion, respuesta: nombreDeTipo[Out](),
		manejador: func(w http.ResponseWriter, r *http.Request) {
			resultado, err := llamar(r)
			if err != nil {
				escribirError(w, err)
				return
			}
			escribirJSON(w, http.StatusOK, resultado)
		},
	}
}

// alta arma una operación que crea: lleva cuerpo JSON y responde 201.
func alta[In, Out any](ruta, descripcion string, llamar func(r *http.Request, entrada In) (Out, error)) operacion {
	return conCuerpo[In, Out](http.MethodPost, http.StatusCreated, ruta, descripcion, llamar)
}

// cambio arma una operación que actualiza: lleva cuerpo JSON y responde 200.
func cambio[In, Out any](ruta, descripcion string, llamar func(r *http.Request, entrada In) (Out, error)) operacion {
	return conCuerpo[In, Out](http.MethodPut, http.StatusOK, ruta, descripcion, llamar)
}

// conCuerpo arma una operación que recibe un JSON.
func conCuerpo[In, Out any](metodo string, estado int, ruta, descripcion string, llamar func(r *http.Request, entrada In) (Out, error)) operacion {
	return operacion{
		metodo: metodo, ruta: ruta, descripcion: descripcion,
		cuerpo: nombreDeTipo[In](), respuesta: nombreDeTipo[Out](),
		manejador: func(w http.ResponseWriter, r *http.Request) {
			var entrada In
			if e := leerCuerpo(r, &entrada); e != nil {
				escribirJSON(w, e.estado, errorEnJSON{Error: e.api})
				return
			}
			resultado, err := llamar(r, entrada)
			if err != nil {
				escribirError(w, err)
				return
			}
			escribirJSON(w, estado, resultado)
		},
	}
}

// baja arma una operación que borra: responde 204, sin cuerpo.
func baja(ruta, descripcion string, llamar func(r *http.Request) error) operacion {
	return operacion{
		metodo: http.MethodDelete, ruta: ruta, descripcion: descripcion,
		manejador: func(w http.ResponseWriter, r *http.Request) {
			if err := llamar(r); err != nil {
				escribirError(w, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		},
	}
}

/* Leer la petición. */

// errorDePeticion es un problema con la petición misma: el estado con que se
// responde y el detalle.
type errorDePeticion struct {
	estado int
	api    *ErrorAPI
}

// leerCuerpo decodifica el JSON del cuerpo de la petición en valor. Solo
// acepta application/json: así un formulario de otra página no puede enviar
// peticiones en nombre del usuario. Y rechaza los campos que no existen, para
// que un nombre mal escrito dé un error claro en vez de pasarse por alto.
func leerCuerpo(r *http.Request, valor any) *errorDePeticion {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return &errorDePeticion{estado: http.StatusUnsupportedMediaType, api: errorDeAPI("Envía el cuerpo como JSON, con Content-Type: application/json.")}
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(valor); err != nil {
		return &errorDePeticion{estado: http.StatusBadRequest,
			api: errorDeAPI("El cuerpo no es el JSON que espera esta operación: " + err.Error())}
	}
	return nil
}

// enteroDe lee de la consulta un número entero opcional.
func enteroDe(q url.Values, clave string) (int, bool, *errorDePeticion) {
	texto := q.Get(clave)
	if texto == "" {
		return 0, false, nil
	}
	n, err := strconv.Atoi(texto)
	if err != nil {
		return 0, false, errorDeConsulta(clave, "debe ser un número entero")
	}
	return n, true, nil
}

// minutosDe lee de la consulta una hora, como «16:00», o bien los minutos
// desde medianoche con que Classer maneja las horas.
func minutosDe(q url.Values, clave string) (*int, *errorDePeticion) {
	texto := q.Get(clave)
	if texto == "" {
		return nil, nil
	}
	malo := func() (*int, *errorDePeticion) {
		return nil, errorDeConsulta(clave, "debe ser una hora como 16:00, o los minutos desde medianoche")
	}
	if hora, minuto, ok := strings.Cut(texto, ":"); ok {
		h, errH := strconv.Atoi(hora)
		m, errM := strconv.Atoi(minuto)
		if errH != nil || errM != nil || h > 23 || m > 59 || h < 0 || m < 0 {
			return malo()
		}
		n := h*60 + m
		return &n, nil
	}
	n, err := strconv.Atoi(texto)
	if err != nil {
		return malo()
	}
	return &n, nil
}

// ciertoDe lee de la consulta un valor verdadero o falso: «true» o «1».
func ciertoDe(q url.Values, clave string) bool {
	switch strings.ToLower(q.Get(clave)) {
	case "true", "1", "si", "sí":
		return true
	}
	return false
}

// listaDe lee de la consulta una lista separada por comas.
func listaDe(q url.Values, clave string) []string {
	var lista []string
	for parte := range strings.SplitSeq(q.Get(clave), ",") {
		if parte = strings.TrimSpace(parte); parte != "" {
			lista = append(lista, parte)
		}
	}
	return lista
}

func errorDeConsulta(clave, motivo string) *errorDePeticion {
	return &errorDePeticion{estado: http.StatusBadRequest,
		api: errorDeAPI("El parámetro «" + clave + "» " + motivo + ".")}
}

/* Escribir la respuesta. */

// errorEnJSON es cómo llega un error: el ErrorAPI dentro de «error», para
// distinguirlo de un resultado.
type errorEnJSON struct {
	Error *ErrorAPI `json:"error"`
}

// tipoPeticion es el tipo de error propio de la API: la petición está mal
// formada. Los demás tipos son los de conexion.go.
const tipoPeticion = "peticion"

// errorDeAPI arma un ErrorAPI con el tipo de la API.
func errorDeAPI(mensaje string) *ErrorAPI {
	return &ErrorAPI{Tipo: tipoPeticion, Mensaje: mensaje}
}

// tipoHora es el tipo de las marcas de tiempo de los modelos.
var tipoHora = reflect.TypeFor[time.Time]()

func escribirJSON(w http.ResponseWriter, estado int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	// Si falla, el encabezado ya se mandó y no queda nada mejor que hacer.
	_ = json.NewEncoder(w).Encode(sinNulos(reflect.ValueOf(valor)).Interface())
}

// sinNulos devuelve el valor con las listas y los mapas nulos cambiados por
// vacíos, y las horas en UTC. Los servicios usan nil para «sin elementos» y la
// interfaz no lo nota, pero por la API una lista sin elementos debe llegar como
// [] y no como null, para que quien la recorra no tenga que distinguir. Los
// punteros nulos (un profesor sin asignar, una capacidad sin fijar) se quedan
// como null.
func sinNulos(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Invalid:
		return v
	case reflect.Slice:
		if v.IsNil() {
			return reflect.MakeSlice(v.Type(), 0, 0)
		}
		// Se arma otra lista: los elementos de la original no se pueden modificar.
		otra := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := range v.Len() {
			otra.Index(i).Set(sinNulos(v.Index(i)))
		}
		return otra
	case reflect.Map:
		if v.IsNil() {
			return reflect.MakeMap(v.Type())
		}
		otro := reflect.MakeMapWithSize(v.Type(), v.Len())
		iter := v.MapRange()
		for iter.Next() {
			otro.SetMapIndex(iter.Key(), sinNulos(iter.Value()))
		}
		return otro
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		otro := reflect.New(v.Type().Elem())
		otro.Elem().Set(sinNulos(v.Elem()))
		return otro
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		return sinNulos(v.Elem())
	case reflect.Struct:
		// Las horas van en UTC: unas rutas devuelven la fila recién escrita y
		// otras la releen de la base, que la devuelve con el huso local.
		if v.Type() == tipoHora {
			return reflect.ValueOf(v.Interface().(time.Time).UTC())
		}
		// Con campos sin exportar no se puede armar una copia: se deja tal cual.
		for i := range v.NumField() {
			if !v.Type().Field(i).IsExported() {
				return v
			}
		}
		otro := reflect.New(v.Type()).Elem()
		for i := range v.NumField() {
			otro.Field(i).Set(sinNulos(v.Field(i)))
		}
		return otro
	}
	return v
}

// escribirError traduce a la respuesta HTTP el error de un servicio.
func escribirError(w http.ResponseWriter, err error) {
	api, ok := errors.AsType[*ErrorAPI](err)
	if !ok {
		// Un error que no es de la API no se le enseña al cliente: puede traer
		// detalles del servidor.
		slog.Error("error interno en la API", "error", err)
		api = &ErrorAPI{Tipo: tipoInterno, Mensaje: "Error interno del servidor."}
	}
	escribirJSON(w, estadoHTTPDe(api.Tipo), errorEnJSON{Error: api})
}

// estadoHTTPDe es el estado con que viaja cada tipo de error.
func estadoHTTPDe(tipo string) int {
	switch tipo {
	case tipoPeticion:
		return http.StatusBadRequest
	case tipoValidacion, tipoReferenciaInvalida:
		return http.StatusUnprocessableEntity
	case tipoNoEncontrado:
		return http.StatusNotFound
	case tipoEnUso, tipoDuplicado, tipoConflicto, tipoConfirmacion, tipoColisiones:
		return http.StatusConflict
	case tipoSinConexion:
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}

func nombreDeTipo[T any]() string {
	t := reflect.TypeFor[T]()
	if t.Name() != "" {
		return t.Name()
	}
	return t.String()
}
