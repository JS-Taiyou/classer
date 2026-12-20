package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// archivoFalso hace de servidor de archivos de la interfaz: responde 418, para
// saber cuándo una petición no era de la API.
func archivoFalso(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusTeapot)
}

// apiDePrueba monta la API, con la demostración cargada, tal como la sirve el
// modo servidor.
func apiDePrueba(t *testing.T) (http.Handler, store.Datos) {
	t.Helper()
	conexion, datos := nuevaTiendaDeServicio(t)
	a := nuevaAPI(
		&AppService{conexion: conexion}, &SedesService{conexion: conexion}, &AulasService{conexion: conexion},
		&CiclosService{conexion: conexion}, &ConfiguracionService{conexion: conexion}, &ProfesoresService{conexion: conexion},
		&MateriasService{conexion: conexion}, &GruposService{conexion: conexion}, &CalendariosService{conexion: conexion},
		&BusquedaService{conexion: conexion},
	)
	return a.conAPI(http.HandlerFunc(archivoFalso)), datos
}

// pedir manda una petición a la API como lo haría un cliente de la propia
// máquina. cuerpo, si no es nil, va como JSON.
func pedir(h http.Handler, metodo, ruta string, cuerpo any) *httptest.ResponseRecorder {
	var lector io.Reader
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			panic(err)
		}
		lector = bytes.NewReader(datos)
	}
	req := httptest.NewRequest(metodo, ruta, lector)
	req.RemoteAddr = "127.0.0.1:54321"
	req.Host = "localhost:8080"
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// respuestaDe decodifica el JSON del cuerpo de una respuesta.
func respuestaDe[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("la respuesta no es el JSON esperado (estado %d): %v\n%s", rec.Code, err, rec.Body.String())
	}
	return v
}

// revisado revisa el estado y devuelve la respuesta, para seguir leyéndola.
func revisado(t *testing.T, rec *httptest.ResponseRecorder, estado int) *httptest.ResponseRecorder {
	t.Helper()
	if rec.Code != estado {
		t.Fatalf("estado = %d, se esperaba %d. Cuerpo:\n%s", rec.Code, estado, rec.Body.String())
	}
	return rec
}

// espera revisa el estado y devuelve el error de la API, si lo hubo.
func espera(t *testing.T, rec *httptest.ResponseRecorder, estado int) *ErrorAPI {
	t.Helper()
	rec = revisado(t, rec, estado)
	if !strings.HasPrefix(strings.TrimSpace(rec.Body.String()), `{"error"`) {
		return nil
	}
	return respuestaDe[errorEnJSON](t, rec).Error
}

func TestIndice(t *testing.T) {
	h, _ := apiDePrueba(t)
	rec := pedir(h, http.MethodGet, "/api/v1", nil)
	indice := respuestaDe[indiceDeAPI](t, revisado(t, rec, http.StatusOK))

	vistas := map[string]bool{}
	for _, op := range indice.Operaciones {
		if !strings.HasPrefix(op.Ruta, prefijoAPI+"/") {
			t.Errorf("la operación %s %s no cuelga de %s", op.Metodo, op.Ruta, prefijoAPI)
		}
		vistas[op.Metodo+" "+op.Ruta] = true
		if op.Descripcion == "" {
			t.Errorf("%s %s no tiene descripción", op.Metodo, op.Ruta)
		}
	}
	// Lo mínimo que promete la API: el CRUD de cada entidad.
	for _, op := range []string{
		"POST /api/v1/sedes", "GET /api/v1/sedes", "GET /api/v1/sedes/{id}", "PUT /api/v1/sedes/{id}", "DELETE /api/v1/sedes/{id}",
		"POST /api/v1/aulas", "GET /api/v1/aulas", "GET /api/v1/aulas/{id}", "PUT /api/v1/aulas/{id}", "DELETE /api/v1/aulas/{id}",
		"POST /api/v1/profesores", "GET /api/v1/profesores", "GET /api/v1/profesores/{id}", "PUT /api/v1/profesores/{id}", "DELETE /api/v1/profesores/{id}",
		"POST /api/v1/materias", "GET /api/v1/materias", "GET /api/v1/materias/{id}", "PUT /api/v1/materias/{id}", "DELETE /api/v1/materias/{id}",
		"POST /api/v1/ciclos", "GET /api/v1/ciclos", "GET /api/v1/ciclos/{id}", "PUT /api/v1/ciclos/{id}", "DELETE /api/v1/ciclos/{id}",
		"POST /api/v1/grupos", "GET /api/v1/grupos", "GET /api/v1/grupos/{id}", "PUT /api/v1/grupos/{id}", "DELETE /api/v1/grupos/{id}",
		"GET /api/v1/configuracion", "PUT /api/v1/configuracion",
	} {
		if !vistas[op] {
			t.Errorf("falta en el índice: %s", op)
		}
	}
}

func TestAPISoloLocalYBienFormada(t *testing.T) {
	h, _ := apiDePrueba(t)

	t.Run("desde otra máquina no", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/sedes", nil)
		req.RemoteAddr = "192.168.1.25:4000"
		req.Host = "localhost:8080"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		err := espera(t, rec, http.StatusForbidden)
		if err == nil || err.Tipo != tipoPeticion {
			t.Errorf("se esperaba un error de petición, llegó %v", err)
		}
	})

	t.Run("con el nombre de otro sitio no, aunque venga de 127.0.0.1", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/sedes", nil)
		req.RemoteAddr = "127.0.0.1:4000"
		req.Host = "otro-sitio.ejemplo"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		espera(t, rec, http.StatusForbidden)
	})

	t.Run("por IPv6 de bucle invertido sí", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/sedes", nil)
		req.RemoteAddr = "[::1]:4000"
		req.Host = "[::1]:8080"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		espera(t, rec, http.StatusOK)
	})

	t.Run("lo que no es de la API va al servidor de archivos", func(t *testing.T) {
		for _, ruta := range []string{"/", "/sedes", "/assets/app.js", "/api", "/api-docs"} {
			if rec := pedir(h, http.MethodGet, ruta, nil); rec.Code != http.StatusTeapot {
				t.Errorf("GET %s lo atendió la API (estado %d)", ruta, rec.Code)
			}
		}
	})

	t.Run("método que no es y ruta que no existen, también como error de la API", func(t *testing.T) {
		// Los pone el enrutador, en texto plano: la API los vuelve a responder en JSON.
		rec := pedir(h, http.MethodPatch, "/api/v1/sedes", map[string]any{})
		err := espera(t, rec, http.StatusMethodNotAllowed)
		if err == nil || err.Tipo != tipoPeticion {
			t.Errorf("PATCH /sedes dio %+v, se esperaba un error de petición", err)
		}
		if permitidos := rec.Header().Get("Allow"); !strings.Contains(permitidos, "GET") || !strings.Contains(permitidos, "POST") {
			t.Errorf("el 405 no dijo qué métodos sí valen: Allow: %q", permitidos)
		}
		err = espera(t, pedir(h, http.MethodGet, "/api/v1/sedes/x/aulas", nil), http.StatusNotFound)
		if err == nil || err.Tipo != tipoPeticion {
			t.Errorf("una ruta que no existe dio %+v, se esperaba un error de petición", err)
		}
	})

	t.Run("el cuerpo tiene que ser JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sedes", strings.NewReader("nombre=Norte"))
		req.RemoteAddr = "127.0.0.1:4000"
		req.Host = "localhost:8080"
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		espera(t, rec, http.StatusUnsupportedMediaType)

		req = httptest.NewRequest(http.MethodPost, "/api/v1/sedes", strings.NewReader("{no es json"))
		req.RemoteAddr = "127.0.0.1:4000"
		req.Host = "localhost:8080"
		req.Header.Set("Content-Type", "application/json")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		espera(t, rec, http.StatusBadRequest)
	})

	t.Run("un campo que no existe se rechaza", func(t *testing.T) {
		rec := pedir(h, http.MethodPost, "/api/v1/sedes", map[string]any{"nombré": "Norte"})
		err := espera(t, rec, http.StatusBadRequest)
		if err == nil || !strings.Contains(err.Mensaje, "nombré") {
			t.Errorf("se esperaba un error que nombrara el campo, llegó %+v", err)
		}
	})

	t.Run("un parámetro de consulta mal escrito se rechaza", func(t *testing.T) {
		for _, ruta := range []string{"/api/v1/grupos?dia=ocho", "/api/v1/busqueda/grupos?inicioDesde=25:00", "/api/v1/busqueda/grupos?horasHasta=tarde"} {
			if rec := pedir(h, http.MethodGet, ruta, nil); rec.Code != http.StatusBadRequest {
				t.Errorf("GET %s dio %d, se esperaba 400:\n%s", ruta, rec.Code, rec.Body.String())
			}
		}
	})

	t.Run("la base sin conexión se reporta como no disponible", func(t *testing.T) {
		a := nuevaAPI(&AppService{conexion: nuevaConexion("")}, &SedesService{conexion: nuevaConexion("")}, nil, nil, nil, nil, nil, nil, nil, nil)
		h := a.conAPI(http.HandlerFunc(archivoFalso))
		err := espera(t, pedir(h, http.MethodGet, "/api/v1/sedes", nil), http.StatusServiceUnavailable)
		if err == nil || err.Tipo != tipoSinConexion {
			t.Errorf("se esperaba un error sinConexion, llegó %+v", err)
		}
		// Y el estado no revela la cadena de conexión.
		rec := pedir(h, http.MethodGet, "/api/v1/estado", nil)
		espera(t, rec, http.StatusOK)
		if strings.Contains(rec.Body.String(), "dsn") {
			t.Errorf("el estado incluye la cadena de conexión:\n%s", rec.Body.String())
		}
	})
}

func TestAPISedeDePrincipioAFin(t *testing.T) {
	h, _ := apiDePrueba(t)

	rec := pedir(h, http.MethodPost, "/api/v1/sedes", map[string]any{"nombre": "Sede Norte", "direccion": "Av. Norte 10"})
	creada := respuestaDe[domain.Sede](t, revisado(t, rec, http.StatusCreated))
	if creada.ID == "" || creada.Nombre != "Sede Norte" || creada.Direccion != "Av. Norte 10" {
		t.Fatalf("la sede creada llegó incompleta: %+v", creada)
	}

	rec = pedir(h, http.MethodGet, "/api/v1/sedes/"+creada.ID, nil)
	if leida := respuestaDe[domain.Sede](t, revisado(t, rec, http.StatusOK)); leida.ID != creada.ID || leida.Nombre != "Sede Norte" {
		t.Errorf("GET devolvió %+v", leida)
	}

	rec = pedir(h, http.MethodPut, "/api/v1/sedes/"+creada.ID, map[string]any{"nombre": "Sede Norte II", "direccion": "Av. Norte 12"})
	if actualizada := respuestaDe[domain.Sede](t, revisado(t, rec, http.StatusOK)); actualizada.Nombre != "Sede Norte II" || actualizada.Direccion != "Av. Norte 12" {
		t.Errorf("PUT devolvió %+v", actualizada)
	}

	t.Run("valida y no deja duplicar", func(t *testing.T) {
		rec := pedir(h, http.MethodPost, "/api/v1/sedes", map[string]any{"nombre": "  ", "direccion": ""})
		err := espera(t, rec, http.StatusUnprocessableEntity)
		if err == nil || err.Tipo != tipoValidacion || len(err.Errores) == 0 || err.Errores[0].Campo != "nombre" {
			t.Errorf("se esperaba un error de validación del nombre, llegó %+v", err)
		}
		rec = pedir(h, http.MethodPost, "/api/v1/sedes", map[string]any{"nombre": "Sede Norte II"})
		err = espera(t, rec, http.StatusConflict)
		if err == nil || err.Tipo != tipoDuplicado {
			t.Errorf("se esperaba un error de duplicado, llegó %+v", err)
		}
	})

	t.Run("la búsqueda por texto la encuentra", func(t *testing.T) {
		rec := pedir(h, http.MethodGet, "/api/v1/sedes?q=norte", nil)
		if lista := respuestaDe[[]domain.Sede](t, revisado(t, rec, http.StatusOK)); len(lista) != 1 || lista[0].ID != creada.ID {
			t.Errorf("GET /sedes?q=norte devolvió %+v", lista)
		}
	})

	t.Run("lo que no existe da 404", func(t *testing.T) {
		err := espera(t, pedir(h, http.MethodGet, "/api/v1/sedes/no-existe", nil), http.StatusNotFound)
		if err == nil || err.Tipo != tipoNoEncontrado {
			t.Errorf("se esperaba noEncontrado, llegó %+v", err)
		}
		espera(t, pedir(h, http.MethodDelete, "/api/v1/sedes/no-existe", nil), http.StatusNotFound)
	})

	t.Run("borrar", func(t *testing.T) {
		rec := pedir(h, http.MethodDelete, "/api/v1/sedes/"+creada.ID, nil)
		espera(t, rec, http.StatusNoContent)
		if rec.Body.Len() != 0 {
			t.Errorf("DELETE respondió con cuerpo: %q", rec.Body.String())
		}
		espera(t, pedir(h, http.MethodGet, "/api/v1/sedes/"+creada.ID, nil), http.StatusNotFound)
	})
}

func TestAPILasDemasEntidades(t *testing.T) {
	h, demo := apiDePrueba(t)

	// Aula
	rec := pedir(h, http.MethodPost, "/api/v1/aulas", map[string]any{"sedeId": demo.Sedes[0].ID, "nombre": "Aula por API", "capacidad": 15, "notas": "nueva"})
	aula := respuestaDe[domain.Aula](t, revisado(t, rec, http.StatusCreated))
	rec = pedir(h, http.MethodPut, "/api/v1/aulas/"+aula.ID, map[string]any{"sedeId": demo.Sedes[0].ID, "nombre": "Aula por API", "capacidad": 20})
	if x := respuestaDe[domain.Aula](t, revisado(t, rec, http.StatusOK)); x.Capacidad == nil || *x.Capacidad != 20 {
		t.Errorf("PUT /aulas devolvió %+v", x)
	}
	rec = pedir(h, http.MethodGet, "/api/v1/aulas?sedeId="+demo.Sedes[0].ID+"&q=por%20api", nil)
	if lista := respuestaDe[[]domain.Aula](t, revisado(t, rec, http.StatusOK)); len(lista) != 1 {
		t.Errorf("GET /aulas con filtros devolvió %+v", lista)
	}

	// Profesor
	rec = pedir(h, http.MethodPost, "/api/v1/profesores", map[string]any{
		"nombres": "Marina", "apellidos": "Prueba API", "rfc": "PAMR000000X01", "email": "marina@example.com", "telefonos": []string{"55 0000 0010"},
	})
	profesor := respuestaDe[domain.Profesor](t, revisado(t, rec, http.StatusCreated))
	rec = pedir(h, http.MethodPut, "/api/v1/profesores/"+profesor.ID, map[string]any{
		"nombres": "Marina", "apellidos": "Prueba API", "rfc": "PAMR000000X01", "email": "marina2@example.com", "telefonos": []string{},
	})
	if x := respuestaDe[domain.Profesor](t, revisado(t, rec, http.StatusOK)); x.Email != "marina2@example.com" {
		t.Errorf("PUT /profesores devolvió %+v", x)
	}
	rec = pedir(h, http.MethodPost, "/api/v1/profesores", map[string]any{"nombres": "Mal", "apellidos": "Correo", "rfc": "ABC", "email": "marina@@example.com"})
	err := espera(t, rec, http.StatusUnprocessableEntity)
	if err == nil || len(err.Errores) < 2 {
		t.Errorf("se esperaban errores de rfc y de email, llegó %+v", err)
	}
	rec = pedir(h, http.MethodGet, "/api/v1/profesores/"+profesor.ID, nil)
	if ficha := respuestaDe[FichaDeProfesor](t, revisado(t, rec, http.StatusOK)); ficha.Profesor.ID != profesor.ID || ficha.Grupos == nil {
		t.Errorf("GET /profesores/{id} devolvió %+v", ficha)
	}
	espera(t, pedir(h, http.MethodGet, "/api/v1/profesores/"+profesor.ID+"/ciclos", nil), http.StatusOK)

	// Materia
	rec = pedir(h, http.MethodPost, "/api/v1/materias", map[string]any{"nombre": "Materia por API", "codigo": "MA-01", "descripcion": "d", "color": "#2563eb"})
	materia := respuestaDe[domain.Materia](t, revisado(t, rec, http.StatusCreated))
	rec = pedir(h, http.MethodPut, "/api/v1/materias/"+materia.ID, map[string]any{"nombre": "Materia por API", "descripcion": "cambiada", "color": "#16a34a"})
	if x := respuestaDe[domain.Materia](t, revisado(t, rec, http.StatusOK)); x.Descripcion != "cambiada" || x.Codigo != nil {
		t.Errorf("PUT /materias devolvió %+v", x)
	}
	rec = pedir(h, http.MethodGet, "/api/v1/materias?q=por%20api", nil)
	if lista := respuestaDe[[]MateriaEnLista](t, revisado(t, rec, http.StatusOK)); len(lista) != 1 || lista[0].Grupos != 0 {
		t.Errorf("GET /materias?q= devolvió %+v", lista)
	}

	// Ciclo
	rec = pedir(h, http.MethodPost, "/api/v1/ciclos", map[string]any{"nombre": "Ciclo por API", "duracion": "mensual", "fechaInicio": "2030-01-07", "fechaFin": "2030-02-06"})
	ciclo := respuestaDe[domain.Ciclo](t, revisado(t, rec, http.StatusCreated))
	rec = pedir(h, http.MethodPut, "/api/v1/ciclos/"+ciclo.ID, map[string]any{"nombre": "Ciclo por API", "duracion": "mensual", "fechaInicio": "2030-01-14", "fechaFin": "2030-02-13"})
	if x := respuestaDe[domain.Ciclo](t, revisado(t, rec, http.StatusOK)); string(x.FechaInicio) != "2030-01-14" {
		t.Errorf("PUT /ciclos devolvió %+v", x)
	}
	rec = pedir(h, http.MethodPost, "/api/v1/ciclos", map[string]any{"nombre": "Malo", "duracion": "mensual", "fechaInicio": "2030-02-06", "fechaFin": "2030-01-07"})
	if err := espera(t, rec, http.StatusUnprocessableEntity); err == nil || err.Tipo != tipoValidacion {
		t.Errorf("un ciclo que termina antes de empezar dio %+v", err)
	}
	rec = pedir(h, http.MethodGet, "/api/v1/ciclos/fecha-fin?inicio=2030-01-07&duracion=mensual", nil)
	if x := respuestaDe[fechaFin](t, revisado(t, rec, http.StatusOK)); x.FechaFin != "2030-02-06" {
		t.Errorf("la fecha de fin propuesta es %q", x.FechaFin)
	}
	rec = pedir(h, http.MethodGet, "/api/v1/ciclos", nil)
	// Se listan del que empieza más recientemente al más antiguo: el nuevo, de 2030, va primero.
	if lista := respuestaDe[[]CicloConEstado](t, revisado(t, rec, http.StatusOK)); len(lista) != len(demo.Ciclos)+1 || lista[0].Ciclo.ID != ciclo.ID {
		ids := make([]string, len(lista))
		for i, c := range lista {
			ids[i] = c.Ciclo.Nombre
		}
		t.Errorf("GET /ciclos devolvió %d ciclos y el primero no es el nuevo: %v", len(lista), ids)
	}

	// Grupo, con su horario
	rec = pedir(h, http.MethodGet, "/api/v1/grupos/sugerir-nombre?sedeId="+demo.Sedes[0].ID+"&materiaId="+materia.ID+"&cicloId="+ciclo.ID, nil)
	nombre := respuestaDe[nombreSugerido](t, revisado(t, rec, http.StatusOK)).Nombre
	if nombre == "" {
		t.Fatal("no se sugirió nombre para el grupo")
	}
	horario := []map[string]any{
		{"diaSemana": 1, "inicioMin": 480, "duracionMin": 60, "descansoMin": 0, "descansoEnMin": 0, "modalidad": "aula", "aulaId": aula.ID},
		{"diaSemana": 3, "inicioMin": 480, "duracionMin": 60, "descansoMin": 15, "descansoEnMin": 30, "modalidad": "distancia"},
	}
	grupo := map[string]any{"sedeId": demo.Sedes[0].ID, "cicloId": ciclo.ID, "materiaId": materia.ID, "profesorId": profesor.ID, "nombre": nombre, "bloques": horario}

	rec = pedir(h, http.MethodPost, "/api/v1/grupos/revisar", grupo)
	revisada := respuestaDe[RevisionEnVivo](t, revisado(t, rec, http.StatusOK))
	if len(revisada.Revision.Errores) != 0 || len(revisada.Revision.Conflictos) != 0 || revisada.Revision.Horas.ClaseMin != 120 {
		t.Errorf("la revisión del horario limpio no quedó limpia: %+v", revisada.Revision)
	}
	// Una lista sin elementos llega como [], nunca como null.
	for _, lista := range []string{`"errores":[]`, `"conflictos":[]`} {
		if !strings.Contains(rec.Body.String(), lista) {
			t.Errorf("la revisión no trae %s: %s", lista, rec.Body.String())
		}
	}

	rec = pedir(h, http.MethodPost, "/api/v1/grupos", grupo)
	creado := respuestaDe[domain.GrupoDetalle](t, revisado(t, rec, http.StatusCreated))
	if len(creado.Bloques) != 2 || creado.Materia.ID != materia.ID || creado.Profesor == nil || creado.Profesor.ID != profesor.ID {
		t.Fatalf("el grupo creado llegó incompleto: %+v", creado)
	}
	rec = pedir(h, http.MethodGet, "/api/v1/grupos/"+creado.Grupo.ID, nil)
	if x := respuestaDe[domain.GrupoDetalle](t, revisado(t, rec, http.StatusOK)); len(x.Bloques) != 2 || len(x.Aulas) != 1 {
		t.Errorf("GET /grupos/{id} devolvió %+v", x)
	}
	rec = pedir(h, http.MethodPut, "/api/v1/grupos/"+creado.Grupo.ID, map[string]any{
		"sedeId": demo.Sedes[0].ID, "cicloId": ciclo.ID, "materiaId": materia.ID, "profesorId": profesor.ID, "nombre": nombre, "notas": "cambiado",
		"bloques": horario[:1],
	})
	if x := respuestaDe[domain.GrupoDetalle](t, revisado(t, rec, http.StatusOK)); len(x.Bloques) != 1 || x.Grupo.Notas != "cambiado" {
		t.Errorf("PUT /grupos/{id} devolvió %+v", x.Bloques)
	}
	rec = pedir(h, http.MethodGet, "/api/v1/grupos?cicloId="+ciclo.ID+"&vigentes=true", nil)
	if lista := respuestaDe[[]GrupoEnLista](t, revisado(t, rec, http.StatusOK)); len(lista) != 1 || lista[0].Resumen.ID != creado.Grupo.ID {
		t.Errorf("GET /grupos con filtros devolvió %+v", lista)
	}

	t.Run("un horario que choca con otra clase del profesor no se guarda", func(t *testing.T) {
		// El mismo profesor, el mismo ciclo, encima del lunes que ya tiene.
		choca := map[string]any{"sedeId": demo.Sedes[0].ID, "cicloId": ciclo.ID, "materiaId": materia.ID, "profesorId": profesor.ID,
			"nombre": "Otro grupo", "bloques": []map[string]any{{"diaSemana": 1, "inicioMin": 510, "duracionMin": 60, "modalidad": "distancia"}}}
		err := espera(t, pedir(h, http.MethodPost, "/api/v1/grupos", choca), http.StatusConflict)
		if err == nil || err.Tipo != tipoConflicto || err.Revision == nil || len(err.Revision.Conflictos) != 1 {
			t.Errorf("se esperaba un conflicto con su revisión, llegó %+v", err)
		}
	})

	t.Run("lo que está en uso no se borra, y se dice qué lo usa", func(t *testing.T) {
		err := espera(t, pedir(h, http.MethodDelete, "/api/v1/profesores/"+profesor.ID, nil), http.StatusConflict)
		if err == nil || err.Tipo != tipoEnUso || err.Uso["grupos"] != 1 {
			t.Errorf("se esperaba un error de uso con 1 grupo, llegó %+v", err)
		}
		rec := pedir(h, http.MethodGet, "/api/v1/profesores/"+profesor.ID+"/dependencias", nil)
		if uso := respuestaDe[map[string]int](t, revisado(t, rec, http.StatusOK)); uso["grupos"] != 1 {
			t.Errorf("las dependencias del profesor son %v", uso)
		}
		err = espera(t, pedir(h, http.MethodDelete, "/api/v1/sedes/"+demo.Sedes[0].ID, nil), http.StatusConflict)
		if err == nil || err.Tipo != tipoEnUso || err.Uso["aulas"] == 0 {
			t.Errorf("borrar la sede dio %+v", err)
		}
	})

	t.Run("borrar en orden", func(t *testing.T) {
		espera(t, pedir(h, http.MethodDelete, "/api/v1/grupos/"+creado.Grupo.ID, nil), http.StatusNoContent)
		espera(t, pedir(h, http.MethodDelete, "/api/v1/ciclos/"+ciclo.ID, nil), http.StatusNoContent)
		espera(t, pedir(h, http.MethodDelete, "/api/v1/materias/"+materia.ID, nil), http.StatusNoContent)
		espera(t, pedir(h, http.MethodDelete, "/api/v1/profesores/"+profesor.ID, nil), http.StatusNoContent)
		espera(t, pedir(h, http.MethodDelete, "/api/v1/aulas/"+aula.ID, nil), http.StatusNoContent)
	})
}

func TestAPIDisponibilidad(t *testing.T) {
	h, demo := apiDePrueba(t)
	profesorCon := func(apellidos string) domain.Profesor {
		t.Helper()
		for _, p := range demo.Profesores {
			if p.Apellidos == apellidos {
				return p
			}
		}
		t.Fatalf("no está el profesor %s en los datos de demostración", apellidos)
		return domain.Profesor{}
	}
	sede := func(nombre string) domain.Sede {
		t.Helper()
		for _, s := range demo.Sedes {
			if s.Nombre == nombre {
				return s
			}
		}
		t.Fatalf("no está la sede %s en los datos de demostración", nombre)
		return domain.Sede{}
	}
	ana, felipe := profesorCon("Torres Rangel"), profesorCon("Ríos Duarte")
	centro, delValle, satelite := sede("Centro"), sede("Del Valle"), sede("Satélite")
	rutaDe := func(p domain.Profesor) string { return "/api/v1/profesores/" + p.ID + "/disponibilidad" }
	// El ciclo actual de la demostración: el que empezó hace ocho días.
	var actual domain.Ciclo
	for _, c := range demo.Ciclos {
		if c.FechaInicio == domain.Hoy().AgregarDias(-8) {
			actual = c
		}
	}
	grupoDe := func(p domain.Profesor, sedeID string, dia, inicio int) map[string]any {
		return map[string]any{"sedeId": sedeID, "cicloId": actual.ID, "materiaId": demo.Materias[0].ID, "profesorId": p.ID, "nombre": "Prueba de disponibilidad",
			"bloques": []map[string]any{{"diaSemana": dia, "inicioMin": inicio, "duracionMin": 60, "modalidad": "distancia"}}}
	}

	// Ana tiene disponibilidad capturada: en Centro por la mañana y por la tarde, y
	// en Del Valle a mediodía. Llega del tramo más temprano al más tarde.
	rec := pedir(h, http.MethodGet, rutaDe(ana), nil)
	got := respuestaDe[DisponibilidadEntrada](t, revisado(t, rec, http.StatusOK))
	if len(got.Franjas) != 3 || got.Franjas[0].SedeID != centro.ID || !reflect.DeepEqual(got.Franjas[0].Dias, []int{1, 3}) ||
		got.Franjas[0].InicioMin != 600 || got.Franjas[0].FinMin != 780 || got.Franjas[1].SedeID != delValle.ID {
		t.Errorf("la disponibilidad de Ana llegó %+v", got.Franjas)
	}

	t.Run("sin disponibilidad capturada llega vacía, no nula", func(t *testing.T) {
		rec := pedir(h, http.MethodGet, rutaDe(felipe), nil)
		if cuerpo := revisado(t, rec, http.StatusOK).Body.String(); !strings.Contains(cuerpo, `"franjas":[]`) {
			t.Errorf("la disponibilidad sin capturar llegó %s", cuerpo)
		}
	})

	t.Run("lo que no existe y lo que no vale", func(t *testing.T) {
		err := espera(t, pedir(h, http.MethodGet, "/api/v1/profesores/no-existe/disponibilidad", nil), http.StatusNotFound)
		if err == nil || err.Tipo != tipoNoEncontrado {
			t.Errorf("se esperaba noEncontrado, llegó %+v", err)
		}
		espera(t, pedir(h, http.MethodPost, rutaDe(ana), DisponibilidadEntrada{}), http.StatusMethodNotAllowed)
		err = espera(t, pedir(h, http.MethodPut, rutaDe(felipe), map[string]any{"franjas": []any{
			map[string]any{"sedeId": centro.ID, "dias": []int{8}, "inicioMin": 600, "finMin": 700},
			map[string]any{"sedeId": centro.ID, "dias": []int{1}, "inicioMin": 700, "finMin": 600},
		}}), http.StatusUnprocessableEntity)
		if err == nil || err.Tipo != tipoValidacion || len(err.Errores) != 2 || err.Errores[0].Campo != "franjas.0.dias" || err.Errores[1].Campo != "franjas.1.finMin" {
			t.Errorf("se esperaba un error de validación por franja, llegó %+v", err)
		}
		err = espera(t, pedir(h, http.MethodPut, rutaDe(felipe), DisponibilidadEntrada{
			Franjas: []FranjaEntrada{{SedeID: "no-existe", Dias: []int{1}, InicioMin: 600, FinMin: 700}}}), http.StatusUnprocessableEntity)
		if err == nil || err.Tipo != tipoReferenciaInvalida {
			t.Errorf("se esperaba referenciaInvalida, llegó %+v", err)
		}
		err = espera(t, pedir(h, http.MethodPut, rutaDe(felipe), map[string]any{"franja": []any{}}), http.StatusBadRequest)
		if err == nil || !strings.Contains(err.Mensaje, `"franja"`) {
			t.Errorf("un campo que no existe se esperaba rechazado nombrándolo, llegó %+v", err)
		}
	})

	t.Run("no se guarda si deja grupos fuera, y dice cuáles", func(t *testing.T) {
		// Felipe da clase en Del Valle: solo poder en Centro deja sus dos grupos fuera.
		err := espera(t, pedir(h, http.MethodPut, rutaDe(felipe), DisponibilidadEntrada{
			Franjas: []FranjaEntrada{{SedeID: centro.ID, Dias: []int{1, 2, 3, 4, 5}, InicioMin: 540, FinMin: 600}}}), http.StatusConflict)
		if err == nil || err.Tipo != tipoConflicto || len(err.Errores) != 2 || !strings.Contains(err.Mensaje, "2 grupos") ||
			!strings.Contains(err.Errores[0].Mensaje+err.Errores[1].Mensaje, "Conversación – Intensivo") ||
			!strings.Contains(err.Errores[0].Mensaje+err.Errores[1].Mensaje, "Inglés Intermedio – Semestral") {
			t.Errorf("se esperaba un conflicto con los grupos que quedan fuera, llegó %+v", err)
		}
		rec := pedir(h, http.MethodGet, rutaDe(felipe), nil)
		if got := respuestaDe[DisponibilidadEntrada](t, revisado(t, rec, http.StatusOK)); len(got.Franjas) != 0 {
			t.Errorf("la disponibilidad que dejaba grupos fuera quedó guardada: %+v", got.Franjas)
		}
	})

	t.Run("se guarda, y desde entonces los grupos la respetan", func(t *testing.T) {
		quiere := DisponibilidadEntrada{Franjas: []FranjaEntrada{
			{SedeID: delValle.ID, Dias: []int{1, 2, 3, 4, 5}, InicioMin: 480, FinMin: 600},
			{SedeID: delValle.ID, Dias: []int{1, 3}, InicioMin: 1080, FinMin: 1200},
		}}
		rec := pedir(h, http.MethodPut, rutaDe(felipe), quiere)
		if got := respuestaDe[DisponibilidadEntrada](t, revisado(t, rec, http.StatusOK)); !reflect.DeepEqual(got, quiere) {
			t.Errorf("PUT devolvió %+v", got)
		}
		// Desde entonces, un grupo suyo en otra sede no se guarda.
		err := espera(t, pedir(h, http.MethodPost, "/api/v1/grupos", grupoDe(felipe, satelite.ID, 6, 600)), http.StatusUnprocessableEntity)
		if err == nil || err.Tipo != tipoValidacion || len(err.Errores) != 1 || err.Errores[0].Campo != "profesorId" {
			t.Errorf("se esperaba validacion en profesorId, llegó %+v", err)
		}
	})

	t.Run("la lista de profesores dice en qué sedes tiene disponibilidad", func(t *testing.T) {
		rec := pedir(h, http.MethodGet, "/api/v1/profesores?q=torres", nil)
		lista := respuestaDe[[]ProfesorEnLista](t, revisado(t, rec, http.StatusOK))
		if len(lista) != 1 || !mismoConjunto(lista[0].SedesDisponibles, []string{centro.ID, delValle.ID}) {
			t.Errorf("GET /profesores?q=torres devolvió %+v", lista)
		}
		rec = pedir(h, http.MethodGet, "/api/v1/profesores", nil)
		if cuerpo := revisado(t, rec, http.StatusOK).Body.String(); !strings.Contains(cuerpo, `"sedesDisponibles":[]`) {
			t.Errorf("hay un profesor sin disponibilidad y ningún sedesDisponibles llegó vacío: %s", cuerpo)
		}
	})

	t.Run("la revisión en vivo trae lo que el profesor puede en la sede del grupo", func(t *testing.T) {
		// Los jueves Ana puede en Centro de 16:00 a 19:00: a las 19:00 no, y se le dice cuándo.
		rec := pedir(h, http.MethodPost, "/api/v1/grupos/revisar", grupoDe(ana, centro.ID, 4, 1140))
		revisada := respuestaDe[RevisionEnVivo](t, revisado(t, rec, http.StatusOK))
		if len(revisada.Disponibilidad) != 4 || revisada.Disponibilidad[3].DiaSemana != 4 || revisada.Disponibilidad[3].Fin != 1140 ||
			!revisada.Revision.Bloquea() || revisada.Revision.Errores[0].Campo != "bloques.0.inicioMin" {
			t.Errorf("la revisión trae disponibilidad %+v y errores %+v", revisada.Disponibilidad, revisada.Revision.Errores)
		}
		// Lo que se guardó de Felipe en Del Valle, día por día: dos franjas los lunes
		// y miércoles, y una los demás días de la semana. Su clase del martes empieza
		// a las 9:00: una a las 8:00 le queda pegada y cabe en lo que puede.
		rec = pedir(h, http.MethodPost, "/api/v1/grupos/revisar", grupoDe(felipe, delValle.ID, 2, 480))
		revisada = respuestaDe[RevisionEnVivo](t, revisado(t, rec, http.StatusOK))
		if revisada.Revision.Bloquea() || len(revisada.Disponibilidad) != 7 || revisada.Disponibilidad[1].Inicio != 1080 {
			t.Errorf("la revisión de Felipe trae disponibilidad %+v y errores %+v", revisada.Disponibilidad, revisada.Revision.Errores)
		}
	})
}

func TestAPIVistas(t *testing.T) {
	h, demo := apiDePrueba(t)

	t.Run("calendario", func(t *testing.T) {
		rec := pedir(h, http.MethodGet, "/api/v1/calendario?cicloId="+demo.Ciclos[0].ID, nil)
		cal := respuestaDe[CalendarioSemanal](t, revisado(t, rec, http.StatusOK))
		if len(cal.Semana.Clases) == 0 || cal.Ciclo.ID != demo.Ciclos[0].ID {
			t.Errorf("el calendario del ciclo llegó vacío o de otro ciclo: %+v", cal)
		}
		// Sin ciclo se toma el que se toma por defecto al abrir un grupo.
		rec = pedir(h, http.MethodGet, "/api/v1/calendario", nil)
		if porDefecto := respuestaDe[CalendarioSemanal](t, revisado(t, rec, http.StatusOK)); porDefecto.Ciclo.ID == "" {
			t.Error("sin cicloId el calendario no trajo ninguno")
		}
		espera(t, pedir(h, http.MethodGet, "/api/v1/calendario?cicloId=no-existe", nil), http.StatusNotFound)
	})

	t.Run("búsqueda avanzada", func(t *testing.T) {
		rec := pedir(h, http.MethodGet, "/api/v1/busqueda/grupos?sedeId="+demo.Sedes[0].ID+"&inicioDesde=07:00&inicioHasta=11:00", nil)
		res := respuestaDe[scheduling.ResultadoDeBusqueda](t, revisado(t, rec, http.StatusOK))
		if len(res.Grupos) == 0 {
			t.Errorf("la búsqueda no encontró grupos: %+v", res)
		}
		rec = pedir(h, http.MethodGet, "/api/v1/busqueda/profesores?q=ana", nil)
		espera(t, rec, http.StatusOK)
		err := espera(t, pedir(h, http.MethodGet, "/api/v1/busqueda/institutos", nil), http.StatusBadRequest)
		if err == nil {
			t.Error("un tipo de resultado que no existe dio 200")
		}
	})

	t.Run("grupos de una materia, colisiones y ciclos", func(t *testing.T) {
		grupo := demo.Grupos[0]
		rec := pedir(h, http.MethodGet, "/api/v1/materias/"+grupo.MateriaID+"/grupos?cicloId="+grupo.CicloID, nil)
		if lista := respuestaDe[[]scheduling.ResumenDeGrupo](t, revisado(t, rec, http.StatusOK)); len(lista) == 0 {
			t.Error("la materia no trajo grupos en su ciclo")
		}
		// Sin cicloId es una petición incompleta: 400, con la explicación.
		err := espera(t, pedir(h, http.MethodGet, "/api/v1/materias/"+grupo.MateriaID+"/grupos", nil), http.StatusBadRequest)
		if err == nil || !strings.Contains(err.Mensaje, "cicloId") {
			t.Errorf("se esperaba un error que pidiera cicloId, llegó %+v", err)
		}
		espera(t, pedir(h, http.MethodGet, "/api/v1/grupos/colisiones", nil), http.StatusOK)
	})

	t.Run("configuración", func(t *testing.T) {
		rec := pedir(h, http.MethodGet, "/api/v1/configuracion", nil)
		if cfg := respuestaDe[domain.Configuracion](t, revisado(t, rec, http.StatusOK)); cfg.MaximoHorasProfesor != domain.DefaultMaximoHorasProfesor {
			t.Errorf("la configuración inicial no es la por defecto: %+v", cfg)
		}
		rec = pedir(h, http.MethodPut, "/api/v1/configuracion", map[string]any{"duracionCicloPorDefecto": "trimestral", "maximoHorasProfesor": 24, "margenEntreSedesMin": 45})
		if cfg := respuestaDe[domain.Configuracion](t, revisado(t, rec, http.StatusOK)); cfg.MaximoHorasProfesor != 24 || cfg.MargenEntreSedesMin != 45 || cfg.DuracionCicloPorDefecto != domain.CicloTrimestral {
			t.Errorf("PUT /configuracion devolvió %+v", cfg)
		}
		err := espera(t, pedir(h, http.MethodPut, "/api/v1/configuracion", map[string]any{"maximoHorasProfesor": 0}), http.StatusUnprocessableEntity)
		if err == nil || err.Tipo != tipoValidacion {
			t.Errorf("un máximo de 0 horas dio %+v", err)
		}
	})

	t.Run("estado", func(t *testing.T) {
		rec := pedir(h, http.MethodGet, "/api/v1/estado", nil)
		estado := respuestaDe[estadoDeAPI](t, revisado(t, rec, http.StatusOK))
		if !estado.Conectada || !estado.Configurada || estado.Detalle == "" {
			t.Errorf("el estado llegó incompleto: %+v", estado)
		}
	})
}

func TestAPIVaciar(t *testing.T) {
	h, demo := apiDePrueba(t)

	err := espera(t, pedir(h, http.MethodPost, "/api/v1/datos/vaciar", map[string]any{"confirmacion": "si"}), http.StatusUnprocessableEntity)
	if err == nil || err.Tipo != tipoValidacion || !strings.Contains(err.Mensaje, "borrar") {
		t.Errorf("se esperaba un error de validación que dijera la palabra, llegó %+v", err)
	}
	if lista := respuestaDe[[]domain.Sede](t, revisado(t, pedir(h, http.MethodGet, "/api/v1/sedes", nil), http.StatusOK)); len(lista) != len(demo.Sedes) {
		t.Fatal("sin la palabra exacta se borraron las sedes")
	}

	rec := pedir(h, http.MethodPost, "/api/v1/datos/vaciar", map[string]any{"confirmacion": "borrar"})
	borrado := respuestaDe[vaciarResultado](t, revisado(t, rec, http.StatusOK)).Borrado
	if borrado["sedes"] != int64(len(demo.Sedes)) || borrado["grupos"] != int64(len(demo.Grupos)) || borrado["bloques_horario"] == 0 {
		t.Errorf("lo borrado no coincide con la demostración: %v", borrado)
	}
	for _, ruta := range []string{"/sedes", "/aulas", "/profesores", "/materias", "/ciclos", "/grupos"} {
		rec := pedir(h, http.MethodGet, prefijoAPI+ruta, nil)
		espera(t, rec, http.StatusOK)
		if strings.TrimSpace(rec.Body.String()) == "null" {
			t.Errorf("GET %s con la base vacía respondió null; una lista vacía se escribe []", ruta)
		}
	}
	// Los ajustes globales no son datos: se quedan.
	if cfg := respuestaDe[domain.Configuracion](t, revisado(t, pedir(h, http.MethodGet, prefijoAPI+"/configuracion", nil), http.StatusOK)); cfg.MaximoHorasProfesor != domain.DefaultMaximoHorasProfesor {
		t.Errorf("vaciar tocó los ajustes globales: %+v", cfg)
	}
}

func TestAPISoloLeeLaMaquinaLocal(t *testing.T) {
	pruebas := []struct {
		direccion string
		bucle     bool
	}{
		{"127.0.0.1:5000", true}, {"127.5.4.3:1", true}, {"[::1]:5000", true}, {"::1", true}, {"127.0.0.1", true},
		{"192.168.1.25:4000", false}, {"::ffff:192.168.1.25", false}, {"", false}, {"localhost:5000", false},
	}
	for _, p := range pruebas {
		if got := esBucle(p.direccion); got != p.bucle {
			t.Errorf("esBucle(%q) = %v, se esperaba %v", p.direccion, got, p.bucle)
		}
	}
	anfitriones := map[string]bool{
		"localhost:8080": true, "LOCALHOST": true, "127.0.0.1:8080": true, "[::1]:8080": true,
		"otro-sitio.ejemplo": false, "localhost.ejemplo.com": false, "evil.localhost.ejemplo.com": false, "": false,
	}
	for anfitrion, local := range anfitriones {
		if got := esAnfitrionLocal(anfitrion); got != local {
			t.Errorf("esAnfitrionLocal(%q) = %v, se esperaba %v", anfitrion, got, local)
		}
	}
}

func TestAPIParametrosDeConsulta(t *testing.T) {
	q := url.Values{"dia": {"3"}, "mal": {"x"}, "hora": {"16:30"}, "min": {"990"}, "horaMala": {"24:00"},
		"si": {"true"}, "tambien": {"1"}, "no": {"false"}, "lista": {"a, b,,c"}}
	if n, ok, err := enteroDe(q, "dia"); n != 3 || !ok || err != nil {
		t.Errorf("enteroDe(dia) = (%d, %v, %v)", n, ok, err)
	}
	if _, _, err := enteroDe(q, "mal"); err == nil || err.estado != http.StatusBadRequest {
		t.Errorf("enteroDe(mal) no dio error de petición: %+v", err)
	}
	if n, ok, err := enteroDe(q, "ausente"); n != 0 || ok || err != nil {
		t.Errorf("enteroDe(ausente) = (%d, %v, %v)", n, ok, err)
	}
	for clave, esperado := range map[string]int{"hora": 990, "min": 990} {
		if got, err := minutosDe(q, clave); err != nil || got == nil || *got != esperado {
			t.Errorf("minutosDe(%s) = (%v, %v)", clave, got, err)
		}
	}
	if got, err := minutosDe(q, "horaMala"); err == nil || got != nil {
		t.Errorf("minutosDe(horaMala) = (%v, %v), se esperaba error", got, err)
	}
	if got, err := minutosDe(q, "ausente"); got != nil || err != nil {
		t.Errorf("minutosDe(ausente) = (%v, %v)", got, err)
	}
	if !ciertoDe(q, "si") || !ciertoDe(q, "tambien") || ciertoDe(q, "no") || ciertoDe(q, "ausente") {
		t.Error("ciertoDe no lee los valores como se documenta")
	}
	if lista := listaDe(q, "lista"); len(lista) != 3 || lista[2] != "c" {
		t.Errorf("listaDe = %v", lista)
	}
}

func TestSinNulos(t *testing.T) {
	type adentro struct {
		Lista   []string       `json:"lista"`
		Mapa    map[string]int `json:"mapa"`
		Puntero *int           `json:"puntero"`
		Libre   any            `json:"libre"`
	}
	n := 4
	entrada := struct {
		Adentro adentro   `json:"adentro"`
		Lista   []adentro `json:"lista"`
		Otros   []*int    `json:"otros"`
		Hora    time.Time `json:"hora"`
		Creada  time.Time `json:"creada"`
	}{
		Adentro: adentro{Puntero: &n, Libre: []string(nil)},
		Lista:   []adentro{{}, {Lista: []string{"a"}}},
		Otros:   []*int{nil, &n},
		// Las nueve de la mañana en el centro de México.
		Creada: time.Date(2026, 3, 3, 9, 0, 0, 0, time.FixedZone("local", -6*3600)),
	}
	esperado := `{"adentro":{"lista":[],"mapa":{},"puntero":4,"libre":[]},` +
		`"lista":[{"lista":[],"mapa":{},"puntero":null,"libre":null},{"lista":["a"],"mapa":{},"puntero":null,"libre":null}],` +
		`"otros":[null,4],"hora":"0001-01-01T00:00:00Z","creada":"2026-03-03T15:00:00Z"}`
	got, err := json.Marshal(sinNulos(reflect.ValueOf(entrada)).Interface())
	if err != nil || string(got) != esperado {
		t.Errorf("sinNulos dio %s (error %v), se esperaba %s", got, err, esperado)
	}
	// El original no se toca: sus listas siguen nulas.
	if entrada.Adentro.Lista != nil || entrada.Lista[0].Mapa != nil {
		t.Error("sinNulos modificó el valor que recibió")
	}
	// Nada (un nil sin tipo) sigue sin ser nada.
	if sinNulos(reflect.ValueOf(nil)).IsValid() {
		t.Error("sinNulos convirtió nil en algo")
	}
}

func TestEstadoHTTPDe(t *testing.T) {
	pruebas := map[string]int{
		tipoPeticion: 400, tipoValidacion: 422, tipoReferenciaInvalida: 422, tipoNoEncontrado: 404,
		tipoEnUso: 409, tipoDuplicado: 409, tipoConflicto: 409, tipoConfirmacion: 409, tipoColisiones: 409,
		tipoSinConexion: 503, tipoInterno: 500, "otro": 500,
	}
	for tipo, estado := range pruebas {
		if got := estadoHTTPDe(tipo); got != estado {
			t.Errorf("estadoHTTPDe(%q) = %d, se esperaba %d", tipo, got, estado)
		}
	}
}
