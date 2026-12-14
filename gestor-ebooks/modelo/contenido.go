// Paquete modelo: las entidades del sistema (Libro, Audiolibro) y el
// contrato común que comparten (la interfaz Contenido).
package modelo

// Tema: Constantes (Semana 1) — valores fijos que se usan en varios archivos.
const (
	// MaxTotal es el tamaño máximo permitido (páginas o minutos), igual que
	// el límite de 5000 que ya tenía la versión funcional.
	MaxTotal = 5000

	// TipoLibro y TipoAudiolibro son los nombres que cada entidad devuelve en Tipo().
	TipoLibro      = "Libro"
	TipoAudiolibro = "Audiolibro"

	// UnidadPaginas y UnidadMinutos son las unidades en las que se mide el avance.
	UnidadPaginas = "páginas"
	UnidadMinutos = "minutos"
)

// Contenido es el contrato que cumple todo lo que se puede leer o escuchar
// en la biblioteca.
//
// Tema: Interfaces y polimorfismo (Semana 6). La biblioteca y los servicios
// web solo conocen esta interfaz: así guardan Libros y Audiolibros en la
// misma colección y los tratan igual (Progreso, SetActual, MarcarTerminado),
// sin preguntar de qué tipo es cada uno.
type Contenido interface {
	Titulo() string
	Autor() string
	Total() int
	Actual() int
	Tipo() string
	Unidad() string
	Progreso() float64
	Terminado() bool
	Detalle() string
	SetActual(actual int) error
	MarcarTerminado()
}

// Tema: Implementación implícita (Semana 6). Go no tiene "implements"; estas
// dos líneas solo hacen que el compilador avise aquí mismo si a Libro o a
// Audiolibro se les olvida algún método de la interfaz.
var _ Contenido = (*Libro)(nil)
var _ Contenido = (*Audiolibro)(nil)
