package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"gestor-ebooks/biblioteca"
	"gestor-ebooks/modelo"
)

// Errores propios de la capa web (Semana 5): todos son de datos mal enviados.
var (
	// ErrJSONInvalido: el cuerpo no es JSON o le falta un campo obligatorio (400).
	ErrJSONInvalido = errors.New("JSON inválido")

	// ErrIDInvalido: el ID de la ruta no es un número entero positivo (400).
	ErrIDInvalido = errors.New("el ID debe ser un número entero positivo")

	// ErrTipoInvalido: el tipo no es "libro" ni "audiolibro" (400).
	ErrTipoInvalido = errors.New(`el tipo debe ser "libro" o "audiolibro"`)

	// ErrRutaInexistente: la ruta no corresponde a ningún servicio (404).
	ErrRutaInexistente = errors.New("la ruta no existe")
)

// --- Structs de transporte (Semana 6: encoding/json con etiquetas) ---
//
// Las entidades (Libro, Audiolibro) tienen sus campos en minúscula
// (encapsulación, Semana 5), y encoding/json NO ve los campos no exportados:
// json.Marshal(libro) daría {}. Estos structs, con campos exportados y
// etiquetas json:"...", definen exactamente qué viaja en cada solicitud.

// LibroJSON es la respuesta con los datos de un contenido.
type LibroJSON struct {
	ID        int     `json:"id"`
	Tipo      string  `json:"tipo"`
	Titulo    string  `json:"titulo"`
	Autor     string  `json:"autor"`
	Total     int     `json:"total"`
	Actual    int     `json:"actual"`
	Unidad    string  `json:"unidad"`
	Progreso  float64 `json:"progreso"`
	Terminado bool    `json:"terminado"`
	Narrador  string  `json:"narrador,omitempty"` // omitempty: no aparece en los Libros
}

// ReporteJSON es la respuesta de GET /reporte.
type ReporteJSON struct {
	Total           int        `json:"total"`
	Terminados      int        `json:"terminados"`
	EnProceso       int        `json:"enProceso"`
	Libros          int        `json:"libros"`
	Audiolibros     int        `json:"audiolibros"`
	PromedioPaginas float64    `json:"promedioPaginas"`
	MasLargo        *LibroJSON `json:"masLargo"` // null si no hay libros en páginas
}

// ErrorJSON es el cuerpo de toda respuesta de error.
type ErrorJSON struct {
	Error string `json:"error"`
}

// nuevoLibroJSON es lo que llega en POST /libros.
type nuevoLibroJSON struct {
	Tipo     string `json:"tipo"` // "libro" o "audiolibro"
	Titulo   string `json:"titulo"`
	Autor    string `json:"autor"`
	Total    int    `json:"total"`    // páginas o minutos
	Narrador string `json:"narrador"` // solo audiolibros
}

// edicionJSON es lo que llega en PUT /libros/{id}.
type edicionJSON struct {
	Titulo   string `json:"titulo"`
	Autor    string `json:"autor"`
	Total    int    `json:"total"`
	Narrador string `json:"narrador"`
}

// avanceJSON es lo que llega en PUT /libros/{id}/avance.
//
// Tema: Puntero y valor cero (Semana 1). Si Actual fuera int, un JSON sin
// el campo daría 0 y no se sabría si el usuario quiso "página 0" o se olvidó
// del dato. Con *int, si falta el campo queda nil y se responde 400.
type avanceJSON struct {
	Actual *int `json:"actual"`
}

// libroJSON convierte una ficha de la biblioteca en su forma JSON.
func libroJSON(f biblioteca.Ficha) LibroJSON {
	return LibroJSON{
		ID:        f.ID,
		Tipo:      f.Tipo,
		Titulo:    f.Titulo,
		Autor:     f.Autor,
		Total:     f.Total,
		Actual:    f.Actual,
		Unidad:    f.Unidad,
		Progreso:  redondear(f.Progreso),
		Terminado: f.Terminado,
		Narrador:  f.Narrador,
	}
}

// redondear deja un decimal (25.4777 → 25.5) para que el JSON sea legible.
// Se usa en el progreso y en el promedio de páginas del reporte.
// Tema: conversión de tipos float64 ↔ int (Semana 1); int() corta los
// decimales, por eso se suma 0.5 antes.
func redondear(x float64) float64 {
	return float64(int(x*10+0.5)) / 10
}

// listaJSON convierte varias fichas. Empieza con make(..., 0) para que una
// lista vacía salga como [] y no como null en el JSON (Semana 3).
func listaJSON(fichas []biblioteca.Ficha) []LibroJSON {
	lista := make([]LibroJSON, 0, len(fichas))
	for i := 0; i < len(fichas); i++ {
		lista = append(lista, libroJSON(fichas[i]))
	}
	return lista
}

// reporteJSON convierte las estadísticas usando solo sus getters.
func reporteJSON(e *biblioteca.Estadisticas) ReporteJSON {
	r := ReporteJSON{
		Total:           e.Total(),
		Terminados:      e.Terminados(),
		EnProceso:       e.EnProceso(),
		PromedioPaginas: redondear(e.PromedioPaginas()),
	}
	// Map con «coma ok» (Semana 3): si no hay de ese tipo, queda en 0.
	if n, ok := e.CantidadDeTipo(modelo.TipoLibro); ok {
		r.Libros = n
	}
	if n, ok := e.CantidadDeTipo(modelo.TipoAudiolibro); ok {
		r.Audiolibros = n
	}
	if f := e.MasLargo(); f != nil {
		mas := libroJSON(*f) // Tema: desreferenciar con * (Semana 1)
		r.MasLargo = &mas
	}
	return r
}

// leerJSON decodifica el cuerpo de la solicitud en v.
//
// Tema: any / interface{} (Semana 6). v puede ser un puntero a cualquier
// struct de entrada; encoding/json llena sus campos según las etiquetas.
func leerJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return fmt.Errorf("%w: %v", ErrJSONInvalido, err)
	}
	return nil
}

// responder escribe la cabecera, el código de estado y el cuerpo JSON, en
// ese orden (después de WriteHeader ya no se pueden cambiar las cabeceras).
func responder(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	// Si escribir falla, el cliente ya se desconectó y el código de estado ya
	// salió: no hay a quién avisar. Por eso el error solo se reporta en consola.
	if err := json.NewEncoder(w).Encode(v); err != nil {
		fmt.Println("no se pudo escribir la respuesta:", err)
	}
}

// codigoDeError traduce cada error del sistema a un código HTTP.
//
// Tema: errors.Is (Semana 5) dentro de un switch sin condición (Semana 1),
// con varios valores por case. errors.Is reconoce el error aunque venga
// envuelto con %w (por ejemplo "no existe un contenido con ese ID: 7").
func codigoDeError(err error) int {
	switch {
	case errors.Is(err, biblioteca.ErrNoEncontrado),
		errors.Is(err, biblioteca.ErrBibliotecaVacia),
		errors.Is(err, ErrRutaInexistente):
		return http.StatusNotFound // 404: lo pedido no existe

	case errors.Is(err, biblioteca.ErrDuplicado),
		errors.Is(err, biblioteca.ErrYaTerminado),
		errors.Is(err, modelo.ErrTotalMenorQueAvance):
		return http.StatusConflict // 409: choca con el estado actual

	case errors.Is(err, modelo.ErrTituloVacio),
		errors.Is(err, modelo.ErrAutorVacio),
		errors.Is(err, modelo.ErrNarradorVacio),
		errors.Is(err, modelo.ErrTotalInvalido),
		errors.Is(err, modelo.ErrAvanceInvalido),
		errors.Is(err, biblioteca.ErrNoEsAudiolibro),
		errors.Is(err, ErrJSONInvalido),
		errors.Is(err, ErrIDInvalido),
		errors.Is(err, ErrTipoInvalido):
		return http.StatusBadRequest // 400: datos mal enviados
	}
	// 500: un error que no esperábamos es culpa del servidor, no del cliente.
	return http.StatusInternalServerError
}

// responderError responde {"error": "..."} con el código que le corresponde.
func responderError(w http.ResponseWriter, err error) {
	responder(w, codigoDeError(err), ErrorJSON{Error: err.Error()})
}
