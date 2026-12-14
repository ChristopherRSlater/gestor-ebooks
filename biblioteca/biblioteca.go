// Paquete biblioteca: guarda la colección de contenidos y ofrece las
// operaciones del sistema (agregar, consultar, buscar, editar, avanzar,
// terminar, eliminar y el reporte).
//
// Tema: Concurrencia con sync.Mutex (Semana 7). En la versión web cada
// solicitud HTTP corre en su propia goroutine, así que varias pueden llegar
// aquí al mismo tiempo. Por eso TODOS los métodos públicos toman el candado
// (también los que solo leen) y devuelven copias (Ficha), nunca el contenido
// interno: así nadie puede leer o cambiar un libro sin pasar por el candado.
package biblioteca

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"gestor-ebooks/modelo"
)

// Tema: Errores centinela (Semana 5). La capa web los reconoce con errors.Is.
var (
	// ErrNoEncontrado indica que no existe un contenido con ese ID (HTTP 404).
	// Reemplaza a ErrIndiceInvalido: ya no se trabaja con posiciones.
	ErrNoEncontrado = errors.New("no existe un contenido con ese ID")

	// ErrContenidoNulo indica que se intentó agregar un contenido vacío (nil).
	ErrContenidoNulo = errors.New("no se puede agregar un contenido vacío")

	// ErrBibliotecaVacia indica que no hay contenidos para la operación pedida.
	ErrBibliotecaVacia = errors.New("no hay contenidos registrados")

	// ErrDuplicado indica que ya existe un contenido con el mismo título y
	// autor (HTTP 409). Es una regla nueva de la versión web: evita que dos
	// solicitudes simultáneas registren dos veces el mismo libro.
	ErrDuplicado = errors.New("ya existe un contenido con ese título y autor")

	// ErrYaTerminado indica que el contenido ya estaba terminado (HTTP 409).
	ErrYaTerminado = errors.New("el contenido ya está terminado")

	// ErrNoEsAudiolibro indica que se envió un narrador para un Libro (HTTP 400).
	ErrNoEsAudiolibro = errors.New("solo los audiolibros tienen narrador")
)

// Ficha es una COPIA de los datos de un contenido en un instante dado.
//
// Tema: Struct (Semana 4) y concurrencia (Semana 7). Los métodos de la
// biblioteca devuelven Fichas en lugar del *Libro interno: una copia se puede
// leer fuera del candado sin riesgo, porque nadie más la modifica. Sus campos
// son públicos a propósito: no es una entidad con reglas, es solo un resultado.
type Ficha struct {
	ID        int
	Tipo      string
	Titulo    string
	Autor     string
	Total     int
	Actual    int
	Unidad    string
	Progreso  float64
	Terminado bool
	Narrador  string // vacío si es un Libro
}

// Datos son los valores que se pueden editar de un contenido.
type Datos struct {
	Titulo   string
	Autor    string
	Total    int
	Narrador string // solo para audiolibros
}

// Biblioteca es la colección de contenidos del usuario.
//
// Tema: Map + Slice (Semana 3).
//   - items (map id → contenido): buscar por ID con «coma ok» es directo, sin
//     recorrer toda la lista. Es lo que hace un servicio web: GET /libros/7.
//   - orden (slice de IDs): el map no guarda orden, y la lista debe salir
//     siempre igual (orden de creación). El slice conserva ese orden.
//   - siguiente: el próximo ID. Solo aumenta, así que un ID nunca se reutiliza.
//
// Guarda la interfaz modelo.Contenido (Semana 6) para que Libros y
// Audiolibros convivan en la misma colección.
type Biblioteca struct {
	mu        sync.Mutex
	items     map[int]modelo.Contenido
	orden     []int
	siguiente int
}

// NewBiblioteca crea una biblioteca vacía. El primer ID que entrega es 1.
//
// Tema: Constructor NewX (Semana 4) y make para map y slice (Semana 3): un
// map sin make es nil y escribir en él provoca un panic.
func NewBiblioteca() *Biblioteca {
	return &Biblioteca{
		items:     make(map[int]modelo.Contenido),
		orden:     make([]int, 0),
		siguiente: 1,
	}
}

// nuevaFicha copia los datos de un contenido. Se llama con el candado tomado.
func nuevaFicha(id int, c modelo.Contenido) Ficha {
	f := Ficha{
		ID:        id,
		Tipo:      c.Tipo(),
		Titulo:    c.Titulo(),
		Autor:     c.Autor(),
		Total:     c.Total(),
		Actual:    c.Actual(),
		Unidad:    c.Unidad(),
		Progreso:  c.Progreso(),
		Terminado: c.Terminado(),
	}
	// Tema: Aserción de tipo segura v, ok := x.(T) (Semana 6). La interfaz
	// Contenido no tiene Narrador(); solo si el valor concreto es un
	// *Audiolibro se puede leer ese dato extra.
	if audio, ok := c.(*modelo.Audiolibro); ok {
		f.Narrador = audio.Narrador()
	}
	return f
}

// buscar devuelve el contenido de un ID. Se llama con el candado tomado.
//
// Tema: Map con «coma ok» (Semana 3) y fmt.Errorf con %w (Semana 5).
func (b *Biblioteca) buscar(id int) (modelo.Contenido, error) {
	c, ok := b.items[id]
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrNoEncontrado, id)
	}
	return c, nil
}

// hayDuplicado indica si otro contenido (distinto de excluirID) ya tiene el
// mismo título y autor, sin distinguir mayúsculas. Se llama con el candado tomado.
func (b *Biblioteca) hayDuplicado(titulo, autor string, excluirID int) bool {
	titulo = strings.ToLower(strings.TrimSpace(titulo))
	autor = strings.ToLower(strings.TrimSpace(autor))
	// Tema: for de tres componentes (Semana 1) recorriendo un slice (Semana 3).
	for i := 0; i < len(b.orden); i++ {
		id := b.orden[i]
		if id == excluirID {
			continue
		}
		c := b.items[id]
		if strings.ToLower(c.Titulo()) == titulo && strings.ToLower(c.Autor()) == autor {
			return true
		}
	}
	return false
}

// Agregar registra un contenido nuevo, le asigna el siguiente ID y devuelve
// su ficha. Devuelve ErrDuplicado si ya existe uno con el mismo título y autor.
//
// Comprobar el duplicado y guardar ocurren dentro del MISMO candado: si 50
// solicitudes intentan crear el mismo libro a la vez, solo la primera lo logra
// (ver TestMismoLibroSimultaneo).
func (b *Biblioteca) Agregar(c modelo.Contenido) (Ficha, error) {
	if c == nil {
		return Ficha{}, ErrContenidoNulo
	}

	// Tema: sync.Mutex con defer Unlock (Semana 7). defer garantiza que el
	// candado se libere en cualquier return, también en los de error.
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.hayDuplicado(c.Titulo(), c.Autor(), 0) {
		return Ficha{}, fmt.Errorf("%w: %q de %s", ErrDuplicado, c.Titulo(), c.Autor())
	}
	id := b.siguiente
	b.siguiente++
	b.items[id] = c
	b.orden = append(b.orden, id) // Tema: append se reasigna (Semana 3)
	return nuevaFicha(id, c), nil
}

// Obtener devuelve la ficha del contenido con ese ID.
func (b *Biblioteca) Obtener(id int) (Ficha, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	c, err := b.buscar(id)
	if err != nil {
		return Ficha{}, err
	}
	return nuevaFicha(id, c), nil
}

// Listar devuelve las fichas de todos los contenidos en orden de creación.
func (b *Biblioteca) Listar() []Ficha {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Tema: make con longitud 0 y capacidad conocida (Semana 3): append no
	// tendrá que reservar memoria nueva en cada vuelta.
	lista := make([]Ficha, 0, len(b.orden))
	for i := 0; i < len(b.orden); i++ {
		id := b.orden[i]
		lista = append(lista, nuevaFicha(id, b.items[id]))
	}
	return lista
}

// Buscar devuelve las fichas cuyo título contiene el texto (sin distinguir
// mayúsculas). Antes devolvía posiciones; ahora cada ficha trae su ID estable.
func (b *Biblioteca) Buscar(texto string) []Ficha {
	b.mu.Lock()
	defer b.mu.Unlock()

	buscado := strings.ToLower(strings.TrimSpace(texto))
	encontrados := make([]Ficha, 0)
	for i := 0; i < len(b.orden); i++ {
		id := b.orden[i]
		c := b.items[id]
		if strings.Contains(strings.ToLower(c.Titulo()), buscado) {
			encontrados = append(encontrados, nuevaFicha(id, c))
		}
	}
	return encontrados
}

// Editar reemplaza título, autor, total y (si es audiolibro) narrador.
//
// La edición es "todo o nada": se valida sobre una COPIA del struct y solo si
// todos los setters aceptan los datos se reemplaza el original. Si no, el
// libro guardado queda exactamente como estaba.
//
// Tema: Switch de tipo (Semana 6) para saber qué struct concreto hay detrás
// de la interfaz, y receptor de valor vs. puntero (Semana 4): "copia := *v"
// copia el struct completo; "*v = copia" escribe sobre el original.
func (b *Biblioteca) Editar(id int, d Datos) (Ficha, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	c, err := b.buscar(id)
	if err != nil {
		return Ficha{}, err
	}
	if b.hayDuplicado(d.Titulo, d.Autor, id) {
		return Ficha{}, fmt.Errorf("%w: %q de %s", ErrDuplicado, d.Titulo, d.Autor)
	}

	switch v := c.(type) {
	case *modelo.Audiolibro:
		copia := *v
		if err := aplicarDatos(&copia.Libro, d); err != nil {
			return Ficha{}, err
		}
		if err := copia.SetNarrador(d.Narrador); err != nil {
			return Ficha{}, err
		}
		*v = copia
	case *modelo.Libro:
		if strings.TrimSpace(d.Narrador) != "" {
			return Ficha{}, ErrNoEsAudiolibro
		}
		copia := *v
		if err := aplicarDatos(&copia, d); err != nil {
			return Ficha{}, err
		}
		*v = copia
	}
	return nuevaFicha(id, c), nil
}

// aplicarDatos usa los setters (que validan) sobre el libro recibido.
// Tema: parámetro puntero (Semana 1): modifica la copia de quien llama.
func aplicarDatos(l *modelo.Libro, d Datos) error {
	if err := l.SetTitulo(d.Titulo); err != nil {
		return err
	}
	if err := l.SetAutor(d.Autor); err != nil {
		return err
	}
	return l.SetTotal(d.Total)
}

// ActualizarAvance cambia la página (o minuto) en la que va el lector.
// Polimorfismo: SetActual funciona igual para Libro y Audiolibro.
func (b *Biblioteca) ActualizarAvance(id, actual int) (Ficha, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	c, err := b.buscar(id)
	if err != nil {
		return Ficha{}, err
	}
	if err := c.SetActual(actual); err != nil {
		return Ficha{}, err
	}
	return nuevaFicha(id, c), nil
}

// MarcarTerminado coloca el avance al final. Si ya estaba terminado devuelve
// ErrYaTerminado, para que quien llama sepa que no cambió nada.
func (b *Biblioteca) MarcarTerminado(id int) (Ficha, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	c, err := b.buscar(id)
	if err != nil {
		return Ficha{}, err
	}
	if c.Terminado() {
		return Ficha{}, fmt.Errorf("%w: %d", ErrYaTerminado, id)
	}
	c.MarcarTerminado()
	return nuevaFicha(id, c), nil
}

// Eliminar quita el contenido con ese ID. Los demás conservan su ID: si se
// borra el 2, el 3 sigue siendo el 3.
func (b *Biblioteca) Eliminar(id int) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, err := b.buscar(id); err != nil {
		return err
	}
	delete(b.items, id) // Tema: delete en un map (Semana 3)

	// Se quita el ID del slice de orden: se corren los elementos una
	// posición a la izquierda con copy y se acorta con s[:n-1] (Semana 3).
	for i := 0; i < len(b.orden); i++ {
		if b.orden[i] == id {
			copy(b.orden[i:], b.orden[i+1:])
			b.orden = b.orden[:len(b.orden)-1]
			break
		}
	}
	return nil
}

// Cantidad devuelve cuántos contenidos hay registrados.
func (b *Biblioteca) Cantidad() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.orden)
}
