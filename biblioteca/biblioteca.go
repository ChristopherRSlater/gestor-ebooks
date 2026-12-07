// Paquete biblioteca: guarda la colección de contenidos y ofrece las
// operaciones de agregar, consultar, buscar y eliminar.
package biblioteca

import (
	"errors"
	"fmt"
	"strings"

	"gestor-ebooks/modelo"
)

// Tema: Errores (Semana 5).
var (
	// ErrIndiceInvalido indica que se pidió una posición que no existe.
	ErrIndiceInvalido = errors.New("la posición indicada no existe")

	// ErrContenidoNulo indica que se intentó agregar un contenido vacío (nil).
	ErrContenidoNulo = errors.New("no se puede agregar un contenido vacío")

	// ErrBibliotecaVacia indica que no hay contenidos para la operación pedida.
	ErrBibliotecaVacia = errors.New("no hay contenidos registrados")
)

// Biblioteca es la colección de contenidos del usuario.
//
// Tema: Slice (Semana 3). Se usa un slice y no un map porque el orden
// importa: el menú numera los elementos (1, 2, 3...) y el usuario elige por
// ese número. Guarda la interfaz Contenido, no un tipo concreto (Semana 6),
// para que convivan Libros y Audiolibros en la misma lista.
type Biblioteca struct {
	items []modelo.Contenido
}

// NewBiblioteca crea una biblioteca vacía.
func NewBiblioteca() *Biblioteca {
	return &Biblioteca{items: make([]modelo.Contenido, 0)}
}

// Agregar añade un contenido al final de la lista.
// Receptor de puntero porque modifica el slice interno.
func (b *Biblioteca) Agregar(c modelo.Contenido) error {
	if c == nil {
		return ErrContenidoNulo
	}
	b.items = append(b.items, c)
	return nil
}

// Eliminar quita el contenido de la posición i (empezando en 0).
// Receptor de puntero porque cambia el tamaño del slice.
func (b *Biblioteca) Eliminar(i int) error {
	if i < 0 || i >= len(b.items) {
		return fmt.Errorf("%w: %d", ErrIndiceInvalido, i)
	}
	// Se corren los elementos una posición a la izquierda y se acorta el
	// slice. Se pone nil en la última posición antes de cortarla para que el
	// elemento eliminado no quede referenciado en la memoria del slice.
	copy(b.items[i:], b.items[i+1:])
	b.items[len(b.items)-1] = nil
	b.items = b.items[:len(b.items)-1]
	return nil
}

// Cantidad devuelve cuántos contenidos hay registrados.
// Receptor de valor: solo lee, no necesita modificar la biblioteca.
func (b Biblioteca) Cantidad() int { return len(b.items) }

// Obtener devuelve el contenido de la posición i (empezando en 0).
// Devuelve el contenido original (es un puntero dentro de la interfaz), así
// que quien lo reciba puede actualizar su avance directamente.
func (b Biblioteca) Obtener(i int) (modelo.Contenido, error) {
	if i < 0 || i >= len(b.items) {
		return nil, fmt.Errorf("%w: %d", ErrIndiceInvalido, i)
	}
	return b.items[i], nil
}

// Buscar devuelve las posiciones de los contenidos cuyo título contiene el
// texto (sin distinguir mayúsculas). Se devuelven posiciones y no copias para
// que el menú pueda mostrar el número real de cada resultado.
func (b Biblioteca) Buscar(texto string) []int {
	posiciones := make([]int, 0)
	buscado := strings.ToLower(texto)

	for i := 0; i < len(b.items); i++ {
		if strings.Contains(strings.ToLower(b.items[i].Titulo()), buscado) {
			posiciones = append(posiciones, i)
		}
	}
	return posiciones
}
