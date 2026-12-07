package biblioteca

import "gestor-ebooks/modelo"

// Estadisticas es el resumen general de la biblioteca.
//
// Tema: Encapsulación (Semana 5). Todos los campos son privados: el resumen
// se calcula una sola vez en Biblioteca.Estadisticas y desde fuera solo se
// puede LEER con los métodos de abajo (nadie puede alterar los números).
type Estadisticas struct {
	total           int
	terminados      int
	promedioPaginas float64          // solo cuenta contenidos medidos en páginas
	masLargo        modelo.Contenido // el de más páginas; nil si no hay ninguno en páginas
	porTipo         map[string]int   // cuántos hay de cada tipo ("Libro", "Audiolibro")
}

// NewEstadisticas crea un resumen con los valores ya calculados.
func NewEstadisticas(total, terminados int, promedioPaginas float64,
	masLargo modelo.Contenido, porTipo map[string]int) *Estadisticas {

	return &Estadisticas{
		total:           total,
		terminados:      terminados,
		promedioPaginas: promedioPaginas,
		masLargo:        masLargo,
		porTipo:         porTipo,
	}
}

// Total devuelve cuántos contenidos hay registrados.
func (e Estadisticas) Total() int { return e.total }

// Terminados devuelve cuántos contenidos se completaron.
func (e Estadisticas) Terminados() int { return e.terminados }

// EnProceso devuelve cuántos contenidos todavía no se terminan.
func (e Estadisticas) EnProceso() int { return e.total - e.terminados }

// PromedioPaginas devuelve el promedio de páginas de los libros (sin audiolibros).
func (e Estadisticas) PromedioPaginas() float64 { return e.promedioPaginas }

// MasLargo devuelve el libro con más páginas, o nil si no hay ninguno en páginas.
func (e Estadisticas) MasLargo() modelo.Contenido { return e.masLargo }

// CantidadDeTipo devuelve cuántos contenidos hay de un tipo ("Libro",
// "Audiolibro"). El segundo valor es false si ese tipo no existe en la biblioteca.
//
// Tema: Map con "coma ok" (Semana 3).
func (e Estadisticas) CantidadDeTipo(tipo string) (int, bool) {
	cantidad, ok := e.porTipo[tipo]
	return cantidad, ok
}

// Estadisticas calcula el resumen general. Devuelve ErrBibliotecaVacia si no
// hay contenidos.
//
// El promedio y el "más largo" solo comparan contenidos medidos en páginas:
// mezclar páginas con minutos daría números sin sentido.
func (b Biblioteca) Estadisticas() (*Estadisticas, error) {
	if len(b.items) == 0 {
		return nil, ErrBibliotecaVacia
	}

	// Tema: Map (Semana 3) — se busca por clave (el nombre del tipo) y se
	// va sumando; un slice obligaría a recorrerlo para encontrar cada tipo.
	porTipo := make(map[string]int)

	terminados := 0
	sumaPaginas := 0
	conPaginas := 0
	var masLargo modelo.Contenido

	for i := 0; i < len(b.items); i++ {
		c := b.items[i]

		if c.Terminado() {
			terminados++
		}
		porTipo[c.Tipo()]++

		if c.Unidad() == modelo.UnidadPaginas {
			sumaPaginas += c.Total()
			conPaginas++
			if masLargo == nil || c.Total() > masLargo.Total() {
				masLargo = c
			}
		}
	}

	promedio := 0.0
	if conPaginas > 0 {
		promedio = float64(sumaPaginas) / float64(conPaginas)
	}
	return NewEstadisticas(len(b.items), terminados, promedio, masLargo, porTipo), nil
}
