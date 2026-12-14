// Paquete api: el gestor de e-books como servicio web con JSON.
//
//	GET    /libros                 200  lista todos los contenidos
//	POST   /libros                 201  crea un libro o audiolibro · 400 · 409
//	GET    /libros/buscar?titulo=  200  busca por texto en el título · 400
//	GET    /libros/{id}            200  un contenido · 400 · 404
//	PUT    /libros/{id}            200  edita título, autor, total, narrador · 400 · 404 · 409
//	DELETE /libros/{id}            204  elimina · 400 · 404
//	PUT    /libros/{id}/avance     200  actualiza la página o minuto · 400 · 404
//	PUT    /libros/{id}/terminado  200  marca como terminado · 400 · 404 · 409
//	GET    /reporte                200  resumen general · 404 si no hay contenidos
//
// Las rutas se reconocen como en la Semana 6: un handler por ruta base y un
// switch sobre r.Method. El ID se lee de la URL con strings (ya usado en el
// Autónomo 2) y strconv.Atoi (el mismo que usaba consola.LeerEntero).
//
// Los handlers solo TRADUCEN: leen el JSON, llaman a la Biblioteca (que tiene
// el Mutex) y responden. El servidor net/http ejecuta cada solicitud en su
// propia goroutine (Semana 7).
package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"gestor-ebooks/biblioteca"
	"gestor-ebooks/modelo"
)

// API conecta los servicios web con la biblioteca.
// Tema: Struct con campo privado y constructor NewX (Semanas 4 y 5).
type API struct {
	biblio *biblioteca.Biblioteca
}

// NewAPI crea la API sobre una biblioteca ya creada.
func NewAPI(b *biblioteca.Biblioteca) *API {
	return &API{biblio: b}
}

// Rutas registra los handlers.
//
// Tema: net/http handlers (Semana 6). En un ServeMux clásico, "/libros"
// atiende solo esa ruta exacta y "/libros/" atiende todo lo que empieza con
// "/libros/" (el ID y las subrutas); cada handler decide según r.Method.
func (a *API) Rutas() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/libros", a.coleccion)
	mux.HandleFunc("/libros/", a.elemento)
	mux.HandleFunc("/reporte", a.reporte)
	return mux
}

// coleccion atiende /libros: GET lista y POST crea.
//
// Tema: switch con r.Method (Semanas 1 y 6) y REST (Semana 7).
func (a *API) coleccion(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		responder(w, http.StatusOK, listaJSON(a.biblio.Listar()))
	case http.MethodPost:
		a.crear(w, r)
	default:
		metodoNoPermitido(w, "GET, POST")
	}
}

// elemento atiende todo lo que empieza con /libros/:
//
//	/libros/buscar        → GET
//	/libros/{id}          → GET, PUT, DELETE
//	/libros/{id}/avance   → PUT
//	/libros/{id}/terminado→ PUT
//
// Tema: strings y slices (Semanas 2 y 3). Se quita el prefijo y se parte el
// resto por "/": "7/avance" → ["7", "avance"]. len(partes) dice si hay subruta.
func (a *API) elemento(w http.ResponseWriter, r *http.Request) {
	resto := strings.TrimPrefix(r.URL.Path, "/libros/")
	partes := strings.Split(resto, "/")

	if len(partes) == 1 && partes[0] == "buscar" {
		if r.Method != http.MethodGet {
			metodoNoPermitido(w, "GET")
			return
		}
		a.buscar(w, r)
		return
	}

	id, err := leerID(partes[0])
	if err != nil {
		responderError(w, err)
		return
	}

	if len(partes) == 1 {
		switch r.Method {
		case http.MethodGet:
			a.ver(w, id)
		case http.MethodPut:
			a.editar(w, r, id)
		case http.MethodDelete:
			a.eliminar(w, id)
		default:
			metodoNoPermitido(w, "GET, PUT, DELETE")
		}
		return
	}

	if len(partes) == 2 {
		switch partes[1] {
		case "avance":
			if r.Method != http.MethodPut {
				metodoNoPermitido(w, "PUT")
				return
			}
			a.actualizarAvance(w, r, id)
			return
		case "terminado":
			if r.Method != http.MethodPut {
				metodoNoPermitido(w, "PUT")
				return
			}
			a.marcarTerminado(w, id)
			return
		}
	}
	responderError(w, ErrRutaInexistente)
}

// leerID convierte el texto de la ruta en un ID: "7" → 7.
// Tema: múltiples retornos (valor, error) (Semana 2) y %w (Semana 5).
func leerID(texto string) (int, error) {
	id, err := strconv.Atoi(texto)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("%w: %q", ErrIDInvalido, texto)
	}
	return id, nil
}

// metodoNoPermitido responde 405 e indica en la cabecera Allow qué métodos
// acepta la ruta.
func metodoNoPermitido(w http.ResponseWriter, permitidos string) {
	w.Header().Set("Allow", permitidos)
	responder(w, http.StatusMethodNotAllowed, ErrorJSON{Error: "método no permitido; usa " + permitidos})
}

// --- Los 9 servicios ---

// crear atiende POST /libros. Según el "tipo" crea un Libro o un Audiolibro;
// la Biblioteca solo recibe la interfaz Contenido (polimorfismo, Semana 6).
func (a *API) crear(w http.ResponseWriter, r *http.Request) {
	var datos nuevoLibroJSON
	if err := leerJSON(r, &datos); err != nil {
		responderError(w, err)
		return
	}

	var nuevo modelo.Contenido // valor cero de una interfaz: nil (Semana 1)
	var err error

	// Tema: switch con varios valores en un case (Semana 1).
	switch strings.ToLower(strings.TrimSpace(datos.Tipo)) {
	case "libro", "":
		nuevo, err = modelo.NewLibro(datos.Titulo, datos.Autor, datos.Total)
	case "audiolibro":
		nuevo, err = modelo.NewAudiolibro(datos.Titulo, datos.Autor, datos.Total, datos.Narrador)
	default:
		err = fmt.Errorf("%w: %q", ErrTipoInvalido, datos.Tipo)
	}
	if err != nil {
		responderError(w, err)
		return
	}

	ficha, err := a.biblio.Agregar(nuevo)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, libroJSON(ficha))
}

// buscar atiende GET /libros/buscar?titulo=texto.
func (a *API) buscar(w http.ResponseWriter, r *http.Request) {
	texto := strings.TrimSpace(r.URL.Query().Get("titulo"))
	if texto == "" {
		responderError(w, fmt.Errorf("%w: falta el parámetro ?titulo=", ErrJSONInvalido))
		return
	}
	responder(w, http.StatusOK, listaJSON(a.biblio.Buscar(texto)))
}

// ver atiende GET /libros/{id}.
func (a *API) ver(w http.ResponseWriter, id int) {
	ficha, err := a.biblio.Obtener(id)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, libroJSON(ficha))
}

// editar atiende PUT /libros/{id}.
func (a *API) editar(w http.ResponseWriter, r *http.Request, id int) {
	var datos edicionJSON
	if err := leerJSON(r, &datos); err != nil {
		responderError(w, err)
		return
	}
	ficha, err := a.biblio.Editar(id, biblioteca.Datos{
		Titulo:   datos.Titulo,
		Autor:    datos.Autor,
		Total:    datos.Total,
		Narrador: datos.Narrador,
	})
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, libroJSON(ficha))
}

// eliminar atiende DELETE /libros/{id}. Responde 204 sin cuerpo.
func (a *API) eliminar(w http.ResponseWriter, id int) {
	if err := a.biblio.Eliminar(id); err != nil {
		responderError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// actualizarAvance atiende PUT /libros/{id}/avance con {"actual": 120}.
func (a *API) actualizarAvance(w http.ResponseWriter, r *http.Request, id int) {
	var datos avanceJSON
	if err := leerJSON(r, &datos); err != nil {
		responderError(w, err)
		return
	}
	if datos.Actual == nil {
		responderError(w, fmt.Errorf("%w: falta el campo \"actual\"", ErrJSONInvalido))
		return
	}
	ficha, err := a.biblio.ActualizarAvance(id, *datos.Actual)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, libroJSON(ficha))
}

// marcarTerminado atiende PUT /libros/{id}/terminado (sin cuerpo).
func (a *API) marcarTerminado(w http.ResponseWriter, id int) {
	ficha, err := a.biblio.MarcarTerminado(id)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, libroJSON(ficha))
}

// reporte atiende GET /reporte.
func (a *API) reporte(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		metodoNoPermitido(w, "GET")
		return
	}
	e, err := a.biblio.Estadisticas()
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, reporteJSON(e))
}
