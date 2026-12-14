package biblioteca

// Pruebas UNITARIAS de la Biblioteca (sin servidor) y una prueba de
// concurrencia directa sobre sus métodos.

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"gestor-ebooks/modelo"
)

// nuevoLibro es una ayuda para las pruebas: crea un libro o detiene la prueba.
func nuevoLibro(t *testing.T, titulo string, paginas int) *modelo.Libro {
	t.Helper()
	l, err := modelo.NewLibro(titulo, "Autor de prueba", paginas)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// La decisión principal del proyecto: el ID se asigna al crear y NUNCA
// cambia. Si se borra el 2, el 3 sigue siendo el 3 y el siguiente nuevo es
// el 4 (no se reutiliza el 2).
func TestIDEstableAlEliminar(t *testing.T) {
	b := NewBiblioteca()
	for i := 1; i <= 3; i++ {
		f, err := b.Agregar(nuevoLibro(t, fmt.Sprintf("Libro %d", i), 100))
		if err != nil || f.ID != i {
			t.Fatalf("agregar libro %d: id %d, error %v", i, f.ID, err)
		}
	}
	if err := b.Eliminar(2); err != nil {
		t.Fatal(err)
	}
	f, err := b.Obtener(3)
	if err != nil || f.Titulo != "Libro 3" {
		t.Errorf("después de borrar el 2, el ID 3 es %q (error %v); quiero \"Libro 3\"", f.Titulo, err)
	}
	if _, err := b.Obtener(2); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("ID 2 borrado: error %v; quiero ErrNoEncontrado", err)
	}
	nuevo, _ := b.Agregar(nuevoLibro(t, "Libro 4", 100))
	if nuevo.ID != 4 {
		t.Errorf("el siguiente libro recibió el ID %d; quiero 4 (el 2 no se reutiliza)", nuevo.ID)
	}
	lista := b.Listar()
	if len(lista) != 3 || lista[0].ID != 1 || lista[1].ID != 3 || lista[2].ID != 4 {
		t.Errorf("lista %v; quiero los IDs 1, 3, 4 en ese orden", lista)
	}
}

func TestDuplicadoYTerminado(t *testing.T) {
	b := NewBiblioteca()
	b.Agregar(nuevoLibro(t, "Ficciones", 200))
	// Mismo título con otras mayúsculas y espacios: también es duplicado.
	if _, err := b.Agregar(nuevoLibro(t, "  FICCIONES ", 50)); !errors.Is(err, ErrDuplicado) {
		t.Errorf("duplicado: error %v; quiero ErrDuplicado", err)
	}
	if _, err := b.MarcarTerminado(1); err != nil {
		t.Fatal(err)
	}
	if _, err := b.MarcarTerminado(1); !errors.Is(err, ErrYaTerminado) {
		t.Errorf("terminar dos veces: error %v; quiero ErrYaTerminado", err)
	}
	if _, err := b.Agregar(nil); !errors.Is(err, ErrContenidoNulo) {
		t.Errorf("agregar nil: error %v; quiero ErrContenidoNulo", err)
	}
}

// Editar es "todo o nada": si un dato es inválido, no cambia nada.
func TestEditarTodoONada(t *testing.T) {
	b := NewBiblioteca()
	b.Agregar(nuevoLibro(t, "Ficciones", 200))
	b.ActualizarAvance(1, 150)

	// Título nuevo válido, pero total menor que lo leído: debe fallar entero.
	_, err := b.Editar(1, Datos{Titulo: "Otro título", Autor: "Borges", Total: 100})
	if !errors.Is(err, modelo.ErrTotalMenorQueAvance) {
		t.Fatalf("error %v; quiero ErrTotalMenorQueAvance", err)
	}
	f, _ := b.Obtener(1)
	if f.Titulo != "Ficciones" || f.Total != 200 {
		t.Errorf("tras el error quedó %q con %d páginas; quiero Ficciones con 200", f.Titulo, f.Total)
	}

	// Un Libro no tiene narrador.
	if _, err := b.Editar(1, Datos{Titulo: "Ficciones", Autor: "Borges", Total: 200, Narrador: "Ana"}); !errors.Is(err, ErrNoEsAudiolibro) {
		t.Errorf("narrador en un libro: error %v; quiero ErrNoEsAudiolibro", err)
	}

	// Edición válida de un audiolibro (switch de tipo).
	audio, _ := modelo.NewAudiolibro("El hobbit", "Tolkien", 660, "Ana")
	fa, _ := b.Agregar(audio)
	fa, err = b.Editar(fa.ID, Datos{Titulo: "El hobbit", Autor: "J. R. R. Tolkien", Total: 700, Narrador: "Luis"})
	if err != nil || fa.Narrador != "Luis" || fa.Total != 700 || fa.Unidad != modelo.UnidadMinutos {
		t.Errorf("editar audiolibro: %+v, error %v", fa, err)
	}
}

func TestEstadisticas(t *testing.T) {
	b := NewBiblioteca()
	if _, err := b.Estadisticas(); !errors.Is(err, ErrBibliotecaVacia) {
		t.Errorf("vacía: error %v; quiero ErrBibliotecaVacia", err)
	}
	b.Agregar(nuevoLibro(t, "Corto", 100))
	b.Agregar(nuevoLibro(t, "Largo", 300))
	audio, _ := modelo.NewAudiolibro("Audio", "Ana", 5000, "Luis") // no cuenta para páginas
	b.Agregar(audio)
	b.MarcarTerminado(1)

	e, err := b.Estadisticas()
	if err != nil {
		t.Fatal(err)
	}
	if e.Total() != 3 || e.Terminados() != 1 || e.EnProceso() != 2 || e.PromedioPaginas() != 200 {
		t.Errorf("total %d, terminados %d, en proceso %d, promedio %.1f; quiero 3, 1, 2, 200",
			e.Total(), e.Terminados(), e.EnProceso(), e.PromedioPaginas())
	}
	if e.MasLargo() == nil || e.MasLargo().Titulo != "Largo" {
		t.Errorf("más largo %v; quiero \"Largo\" (el audiolibro no cuenta)", e.MasLargo())
	}
	if n, ok := e.CantidadDeTipo(modelo.TipoAudiolibro); !ok || n != 1 {
		t.Errorf("audiolibros %d, ok %v; quiero 1, true", n, ok)
	}
}

// Concurrencia directa: 100 goroutines agregan y, a la vez, otras 100 leen.
// Con "go test -race" el detector de carreras revisa cada acceso a memoria.
func TestAgregarYListarConcurrente(t *testing.T) {
	b := NewBiblioteca()
	// Los libros se crean ANTES de lanzar las goroutines: t.Fatal (dentro de
	// nuevoLibro) solo debe llamarse desde la goroutine de la prueba.
	libros := make([]*modelo.Libro, 100)
	for i := 0; i < 100; i++ {
		libros[i] = nuevoLibro(t, fmt.Sprintf("Libro %d", i), 100)
	}
	var wg sync.WaitGroup // Tema: sync.WaitGroup (Semana 7)

	for i := 0; i < 100; i++ {
		wg.Add(2)
		// Se pasa i como parámetro de la función anónima: cada goroutine
		// recibe SU propia copia del número (Semana 2).
		go func(n int) {
			defer wg.Done()
			b.Agregar(libros[n])
		}(i)
		go func() {
			defer wg.Done()
			b.Listar()
		}()
	}
	wg.Wait()

	lista := b.Listar()
	vistos := make(map[int]bool)
	for i := 0; i < len(lista); i++ {
		vistos[lista[i].ID] = true
	}
	if len(lista) != 100 || len(vistos) != 100 {
		t.Errorf("%d libros y %d IDs distintos; quiero 100 y 100", len(lista), len(vistos))
	}
}
