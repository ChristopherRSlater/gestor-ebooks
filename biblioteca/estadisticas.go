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
	promedioPaginas float64        // solo cuenta contenidos medidos en páginas
	masLargo        *Ficha         // copia del de más páginas; nil si no hay ninguno en páginas
	porTipo         map[string]int // cuántos hay de cada tipo ("Libro", "Audiolibro")
}

// NewEstadisticas crea un resumen con los valores ya calculados.
func NewEstadisticas(total, terminados int, promedioPaginas float64,
	masLargo *Ficha, porTipo map[string]int) *Estadisticas {

	return &Estadisticas{
		total:           total,
		terminados:      terminados,
		promedioPaginas: promedioPaginas,
		masLargo:        masLargo,
		porTipo:         porTipo,
	}
}

// --- Getters con receptor de VALOR: solo leen un resultado ya calculado ---

// Total devuelve cuántos contenidos hay registrados.
func (e Estadisticas) Total() int { return e.total }

// Terminados devuelve cuántos contenidos se completaron.
func (e Estadisticas) Terminados() int { return e.terminados }

// EnProceso devuelve cuántos contenidos todavía no se terminan.
func (e Estadisticas) EnProceso() int { return e.total - e.terminados }

// PromedioPaginas devuelve el promedio de páginas de los libros (sin audiolibros).
func (e Estadisticas) PromedioPaginas() float64 { return e.promedioPaginas }

// MasLargo devuelve una copia del libro con más páginas, o nil si no hay
// ninguno medido en páginas.
//
// Tema: Puntero con valor cero nil (Semana 1). nil significa "no hay".
// Antes guardaba el modelo.Contenido original; en la versión web eso
// permitiría leer un libro fuera del candado, por eso ahora es una Ficha.
func (e Estadisticas) MasLargo() *Ficha { return e.masLargo }

// CantidadDeTipo devuelve cuántos contenidos hay de un tipo ("Libro",
// "Audiolibro"). El segundo valor es false si ese tipo no existe en la biblioteca.
//
// Tema: Map con "coma ok" (Semana 3) y múltiples retornos (Semana 2).
func (e Estadisticas) CantidadDeTipo(tipo string) (int, bool) {
	cantidad, ok := e.porTipo[tipo]
	return cantidad, ok
}

// Estadisticas calcula el resumen general. Devuelve ErrBibliotecaVacia si no
// hay contenidos.
//
// El promedio y el "más largo" solo comparan contenidos medidos en páginas:
// mezclar páginas con minutos daría números sin sentido. Todo se calcula con
// el candado tomado, así los números salen del mismo instante.
func (b *Biblioteca) Estadisticas() (*Estadisticas, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(b.orden) == 0 {
		return nil, ErrBibliotecaVacia
	}

	// Tema: Map (Semana 3) — se busca por clave (el nombre del tipo) y se
	// va sumando; un slice obligaría a recorrerlo para encontrar cada tipo.
	porTipo := make(map[string]int)

	terminados := 0
	sumaPaginas := 0
	conPaginas := 0
	var masLargo *Ficha // valor cero: nil (Semana 1)

	for i := 0; i < len(b.orden); i++ {
		id := b.orden[i]
		c := b.items[id]

		if c.Terminado() {
			terminados++
		}
		porTipo[c.Tipo()]++

		if c.Unidad() == modelo.UnidadPaginas {
			sumaPaginas += c.Total()
			conPaginas++
			if masLargo == nil || c.Total() > masLargo.Total {
				f := nuevaFicha(id, c)
				masLargo = &f // Tema: operador & (Semana 1)
			}
		}
	}

	promedio := 0.0
	if conPaginas > 0 {
		promedio = float64(sumaPaginas) / float64(conPaginas)
	}
	return NewEstadisticas(len(b.orden), terminados, promedio, masLargo, porTipo), nil
}
