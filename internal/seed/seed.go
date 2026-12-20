// Package seed arma los datos de demostración de Classer y comprueba que
// cumplan las mismas reglas que aplicará la aplicación al guardar un grupo.
package seed

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// reunion es una reunión semanal de un grupo, tal como se declara en el seed.
type reunion struct {
	dias        []int // 1 = lunes … 7 = domingo
	inicio      string
	claseMin    int
	descansoMin int
	modalidad   domain.ModalidadBloque
	aula        *domain.Aula
}

// hora convierte "10:00" en minutos desde medianoche.
func hora(texto string) int {
	var h, m int
	_, _ = fmt.Sscanf(texto, "%d:%d", &h, &m)
	return h*60 + m
}

var meses = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}

// mes nombra un mes en minúscula: "diciembre 2026".
func mes(fecha domain.Date) string {
	return meses[fecha.Mes()-1] + " " + strconv.Itoa(fecha.Anio())
}

// mayusculaInicial pone la primera letra en mayúscula.
func mayusculaInicial(texto string) string {
	return strings.ToUpper(texto[:1]) + texto[1:]
}

// periodo describe un tramo largo: "sep 2026 – feb 2027".
func periodo(inicio, fin domain.Date) string {
	abrev := func(fecha domain.Date) string { return meses[fecha.Mes()-1][:3] + " " + strconv.Itoa(fecha.Anio()) }
	return abrev(inicio) + " – " + abrev(fin)
}

// Datos arma el conjunto de demostración: una institución con tres sedes, siete
// profesores y cinco ciclos. Las fechas son relativas a hoy, para que siempre
// haya ciclos activos, uno programado y uno finalizado.
//
// Está pensado para ejercitar cada regla: un profesor en varias sedes, un grupo
// mixto (aula y distancia), clases con descanso, duraciones distintas por día,
// dos reuniones en un mismo día, un profesor justo en su máximo de horas, clases
// pegadas en sedes distintas (que provocan el aviso de traslado) y un grupo sin
// profesor. Varios profesores tienen disponibilidad capturada: uno que solo
// puede en una sede, uno que puede a la misma hora en dos, y una que el mismo
// día puede en una sede y no en otra. Todos los datos son ficticios.
func Datos(hoy domain.Date) store.Datos {
	d := &store.Datos{}
	nuevo := func() domain.Modelo { return domain.Modelo{ID: domain.NuevoID()} }

	// --- Sedes y aulas -----------------------------------------------------
	centro := domain.Sede{Modelo: nuevo(), Nombre: "Centro", Direccion: "Calle 5 de Mayo 120, Col. Centro"}
	delValle := domain.Sede{Modelo: nuevo(), Nombre: "Del Valle", Direccion: "Insurgentes Sur 000, Col. Del Valle"}
	satelites := domain.Sede{Modelo: nuevo(), Nombre: "Satélite", Direccion: "Circuito Plaza 10, Cd. Satélite"}
	d.Sedes = []domain.Sede{satelites, centro, delValle}

	aula := func(sede domain.Sede, nombre string, capacidad int) domain.Aula {
		a := domain.Aula{Modelo: nuevo(), SedeID: sede.ID, Nombre: nombre, Capacidad: &capacidad}
		d.Aulas = append(d.Aulas, a)
		return a
	}
	cAula1 := aula(centro, "Aula 1", 20)
	cAula2 := aula(centro, "Aula 2", 20)
	cLaboratorio := aula(centro, "Laboratorio de idiomas", 12)
	vAulaA := aula(delValle, "Aula A", 15)
	vAulaB := aula(delValle, "Aula B", 30)
	// El mismo nombre de aula en otra sede: el nombre es único por sede.
	sAula1 := aula(satelites, "Aula 1", 18)

	// --- Profesores --------------------------------------------------------
	profesor := func(nombres, apellidos, rfc, correo string, telefonos ...string) *domain.Profesor {
		p := &domain.Profesor{Modelo: nuevo(), Nombres: nombres, Apellidos: apellidos, RFC: rfc, Email: correo, Telefonos: telefonos}
		d.Profesores = append(d.Profesores, *p)
		return p
	}
	ana := profesor("Ana Elena", "Torres Rangel", "TORA850212MQ7", "ana.torres@example.com", "+52 55 0000 0101", "+52 55 0000 0102")
	bruno := profesor("Bruno", "Medina Solís", "MESB8706304R8", "bruno.medina@example.com", "+52 55 0000 0103")
	carolina := profesor("Carolina", "Pérez Laguna", "PELC910407Q2W", "carolina.perez@example.com")
	daniel := profesor("Daniel", "Ortega Camacho", "OECD881123M5N", "daniel.ortega@example.com", "+52 55 0000 0104")
	erica := profesor("Erica", "Villaseñor Núñez", "VINE950828T6K", "erica.villasenor@example.com")
	felipe := profesor("Felipe", "Ríos Duarte", "RIDF9902158H3", "felipe.rios@example.com")
	// Gabriela todavía no tiene grupos.
	profesor("Gabriela", "Herrera Peña", "HEPG9207071L4", "gabriela.herrera@example.com", "+52 55 0000 0105")

	// --- Materias ----------------------------------------------------------
	materia := func(nombre, codigo, color string) domain.Materia {
		m := domain.Materia{Modelo: nuevo(), Nombre: nombre, Codigo: &codigo, Color: color}
		d.Materias = append(d.Materias, m)
		return m
	}
	basico := materia("Inglés Básico", "IB-101", "#2563eb")
	intermedio := materia("Inglés Intermedio", "II-201", "#7c3aed")
	frances := materia("Francés A1", "FR-101", "#059669")
	conversacion := materia("Conversación", "CO-201", "#d97706")
	toefl := materia("Preparación TOEFL", "TOE-101", "#0d9488")

	// --- Ciclos ------------------------------------------------------------
	ciclo := func(nombre string, duracion domain.DuracionCiclo, desde, hasta int) domain.Ciclo {
		c := domain.Ciclo{
			Modelo:      nuevo(),
			Nombre:      nombre,
			Duracion:    duracion,
			FechaInicio: hoy.AgregarDias(desde),
			FechaFin:    hoy.AgregarDias(hasta),
		}
		d.Ciclos = append(d.Ciclos, c)
		return c
	}
	deLunesAViernes := []int{1, 2, 3, 4, 5}
	deLunesAJueves := []int{1, 2, 3, 4}

	// Ya terminó: sirve para revisar datos históricos.
	anterior := ciclo(mayusculaInicial(mes(hoy.AgregarDias(-45))), domain.CicloMensual, -45, -16)
	// Un intensivo que empezó antes y convive con el ciclo actual.
	intensivo := ciclo("Intensivo de "+mes(hoy.AgregarDias(-20)), domain.CicloMensual, -20, 9)
	// El ciclo activo con el inicio más reciente: es el que se preselecciona.
	actual := ciclo(mayusculaInicial(mes(hoy.AgregarDias(-8))), domain.CicloMensual, -8, 21)
	semestre := ciclo("Semestre "+periodo(hoy.AgregarDias(-60), hoy.AgregarDias(119)), domain.CicloSemestral, -60, 119)
	// Todavía no empieza: sirve para abrir grupos con anticipación. Empieza 31
	// días después del actual para que sus nombres caigan en meses distintos.
	proximo := ciclo(mayusculaInicial(mes(hoy.AgregarDias(23))), domain.CicloMensual, 23, 52)

	// --- Grupos ------------------------------------------------------------
	grupo := func(sede domain.Sede, ciclo domain.Ciclo, materia domain.Materia, profesor *domain.Profesor, nombre string, reuniones ...reunion) {
		g := domain.Grupo{Modelo: nuevo(), SedeID: sede.ID, CicloID: ciclo.ID, MateriaID: materia.ID, Nombre: nombre}
		if profesor != nil {
			g.ProfesorID = &profesor.ID
		}
		d.Grupos = append(d.Grupos, g)
		for _, r := range reuniones {
			if r.modalidad == "" {
				r.modalidad = domain.ModalidadAula
			}
			for _, dia := range r.dias {
				b := domain.BloqueHorario{
					Modelo:      nuevo(),
					GrupoID:     g.ID,
					DiaSemana:   dia,
					InicioMin:   hora(r.inicio),
					DuracionMin: r.claseMin,
					DescansoMin: r.descansoMin,
					Modalidad:   r.modalidad,
				}
				if r.descansoMin > 0 {
					b.DescansoEnMin = scheduling.DescansoEnSugerido(r.claseMin, r.descansoMin)
				}
				if r.aula != nil {
					b.AulaID = &r.aula.ID
				}
				d.Bloques = append(d.Bloques, b)
			}
		}
	}
	enLinea := domain.ModalidadDistancia

	// Ciclo actual.
	grupo(centro, actual, intermedio, ana, "Inglés Intermedio – G1",
		reunion{dias: []int{1, 3}, inicio: "10:00", claseMin: 120, aula: &cAula1})
	// Pegada a la anterior, en otra sede: genera el aviso de traslado.
	grupo(delValle, actual, conversacion, ana, "Conversación – G1",
		reunion{dias: []int{1, 3}, inicio: "12:00", claseMin: 60, aula: &vAulaB})
	grupo(centro, actual, basico, ana, "Inglés Básico – G1",
		reunion{dias: []int{2, 4}, inicio: "16:00", claseMin: 120, aula: &cAula1})
	// Clase larga con descanso: 5 h de clase y 15 min de descanso cada día.
	grupo(satelites, actual, intermedio, bruno, "Inglés Intermedio – Matutino",
		reunion{dias: deLunesAViernes, inicio: "08:00", claseMin: 300, descansoMin: 15, aula: &sAula1})
	// Con estas dos, Bruno queda justo en las 30 horas por semana.
	grupo(satelites, actual, basico, bruno, "Inglés Básico – G2",
		reunion{dias: []int{2, 4}, inicio: "14:00", claseMin: 150, aula: &sAula1})
	grupo(delValle, actual, basico, carolina, "Inglés Básico – G3",
		reunion{dias: deLunesAJueves, inicio: "08:00", claseMin: 120, aula: &vAulaB})
	// Duración distinta cada día, pegada a la clase de las 8: no hay conflicto.
	grupo(delValle, actual, frances, carolina, "Francés A1 – G1",
		reunion{dias: []int{2}, inicio: "10:00", claseMin: 90, aula: &vAulaB},
		reunion{dias: []int{4}, inicio: "10:00", claseMin: 150, aula: &vAulaB})
	grupo(satelites, actual, basico, daniel, "Inglés Básico – En línea",
		reunion{dias: []int{2, 4}, inicio: "19:00", claseMin: 120, modalidad: enLinea})
	grupo(satelites, actual, conversacion, daniel, "Conversación – Sábado en línea",
		reunion{dias: []int{6}, inicio: "10:00", claseMin: 180, modalidad: enLinea})
	// Grupo mixto: en aula entre semana y a distancia el viernes.
	grupo(centro, actual, intermedio, erica, "Inglés Intermedio – G2",
		reunion{dias: []int{1, 3}, inicio: "15:00", claseMin: 120, aula: &cAula2},
		reunion{dias: []int{5}, inicio: "15:00", claseMin: 120, modalidad: enLinea})
	// Aún sin profesor.
	grupo(satelites, actual, frances, nil, "Francés A1 – G2",
		reunion{dias: []int{1, 3}, inicio: "16:00", claseMin: 120, aula: &sAula1})

	// Ciclo anterior: los mismos horarios pueden repetirse porque no se solapa.
	grupo(delValle, anterior, basico, carolina, "Inglés Básico – G1",
		reunion{dias: deLunesAJueves, inicio: "08:00", claseMin: 120, aula: &vAulaB})
	grupo(centro, anterior, conversacion, ana, "Conversación – G1",
		reunion{dias: []int{1, 3}, inicio: "12:00", claseMin: 60, aula: &cAula2})

	// Intensivo.
	grupo(delValle, intensivo, conversacion, felipe, "Conversación – Intensivo",
		reunion{dias: deLunesAViernes, inicio: "09:00", claseMin: 60, aula: &vAulaA})

	// Semestre: el sábado largo con descanso y un grupo nocturno.
	grupo(centro, semestre, toefl, erica, "Preparación TOEFL – G1",
		reunion{dias: []int{6}, inicio: "09:00", claseMin: 180, descansoMin: 20, aula: &cLaboratorio})
	grupo(delValle, semestre, intermedio, felipe, "Inglés Intermedio – Semestral",
		reunion{dias: []int{1, 3}, inicio: "18:00", claseMin: 120, aula: &vAulaA})

	// Ciclo próximo: se repiten horarios del actual, que ya habrá terminado.
	grupo(centro, proximo, basico, ana, "Inglés Básico – G1",
		reunion{dias: []int{1, 3}, inicio: "10:00", claseMin: 120, aula: &cAula1})
	grupo(satelites, proximo, intermedio, bruno, "Inglés Intermedio – G1",
		reunion{dias: deLunesAViernes, inicio: "08:00", claseMin: 300, descansoMin: 15, aula: &sAula1})
	grupo(delValle, proximo, frances, carolina, "Francés A1 – G1",
		reunion{dias: deLunesAJueves, inicio: "08:00", claseMin: 120, aula: &vAulaB},
		reunion{dias: []int{2}, inicio: "10:00", claseMin: 90, aula: &vAulaB},
		reunion{dias: []int{4}, inicio: "10:00", claseMin: 150, aula: &vAulaB})
	grupo(satelites, proximo, conversacion, daniel, "Conversación – Sábado en línea",
		reunion{dias: []int{6}, inicio: "10:00", claseMin: 180, modalidad: enLinea})

	// --- Disponibilidad ----------------------------------------------------
	// Solo la de algunos profesores: los demás no la tienen capturada y pueden
	// en cualquier sede y a cualquier hora. Con lo de arriba queda claro que
	// cada sede tiene lo suyo.
	disponibilidad := func(p *domain.Profesor, sede domain.Sede, dias []int, inicio, fin string) {
		for _, dia := range dias {
			d.Disponibilidad = append(d.Disponibilidad, domain.Disponibilidad{
				Modelo: nuevo(), ProfesorID: p.ID, SedeID: sede.ID, DiaSemana: dia,
				InicioMin: hora(inicio), FinMin: hora(fin),
			})
		}
	}
	// Ana puede en Centro por la mañana y por la tarde, y en Del Valle solo el
	// lunes y el miércoles de 12:00 a 13:00. Los martes y jueves también puede dar
	// clase, pero no en Del Valle: es lo que no se cruza.
	disponibilidad(ana, centro, []int{1, 3}, "10:00", "13:00")
	disponibilidad(ana, centro, []int{2, 4}, "16:00", "19:00")
	disponibilidad(ana, delValle, []int{1, 3}, "12:00", "13:00")
	// Carolina puede a la misma hora en dos sedes, aunque solo da clase en una.
	disponibilidad(carolina, centro, deLunesAViernes, "07:00", "10:00")
	disponibilidad(carolina, delValle, deLunesAJueves, "08:00", "10:00")
	disponibilidad(carolina, delValle, []int{2}, "10:00", "11:30")
	disponibilidad(carolina, delValle, []int{4}, "10:00", "12:30")
	// Daniel solo puede en Satélite: por la noche entre semana y los sábados.
	disponibilidad(daniel, satelites, []int{2, 4}, "19:00", "21:00")
	disponibilidad(daniel, satelites, []int{6}, "10:00", "13:00")
	// Erica, en Centro por la tarde y los sábados por la mañana.
	disponibilidad(erica, centro, deLunesAViernes, "14:00", "20:00")
	disponibilidad(erica, centro, []int{6}, "08:00", "13:00")

	return *d
}
