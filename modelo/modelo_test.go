package modelo

// Pruebas UNITARIAS del paquete modelo: las reglas de Libro y Audiolibro,
// sin servidor ni biblioteca.
//
// Tema: Testing (Semana 7). Archivo terminado en _test.go y funciones
// TestXxx(t *testing.T); se ejecutan con "go test ./...".

import (
	"errors"
	"testing"
)

// TestNewLibroValida usa una TABLA de casos: un slice de structs anónimos
// (Semanas 3 y 4) que se recorre con un for. Cada fila es un caso.
func TestNewLibroValida(t *testing.T) {
	casos := []struct {
		nombre  string
		titulo  string
		autor   string
		paginas int
		quiero  error // nil si debe funcionar
	}{
		{"datos correctos", "Ficciones", "Borges", 200, nil},
		{"título vacío", "   ", "Borges", 200, ErrTituloVacio},
		{"autor vacío", "Ficciones", "", 200, ErrAutorVacio},
		{"cero páginas", "Ficciones", "Borges", 0, ErrTotalInvalido},
		{"más del máximo", "Ficciones", "Borges", MaxTotal + 1, ErrTotalInvalido},
	}
	for i := 0; i < len(casos); i++ {
		c := casos[i]
		_, err := NewLibro(c.titulo, c.autor, c.paginas)
		if !errors.Is(err, c.quiero) {
			t.Errorf("%s: error %v; quiero %v", c.nombre, err, c.quiero)
		}
	}
}

func TestAvanceYProgreso(t *testing.T) {
	l, err := NewLibro("El principito", "Saint-Exupéry", 96)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.SetActual(48); err != nil {
		t.Fatal(err)
	}
	if l.Progreso() != 50 {
		t.Errorf("progreso %.1f; quiero 50", l.Progreso())
	}
	// Un avance fuera de rango devuelve error y NO cambia el libro.
	if err := l.SetActual(97); !errors.Is(err, ErrAvanceInvalido) {
		t.Errorf("avance 97 de 96: error %v; quiero ErrAvanceInvalido", err)
	}
	if l.Actual() != 48 {
		t.Errorf("después del error el avance es %d; quiero que siga en 48", l.Actual())
	}
	l.MarcarTerminado()
	if !l.Terminado() || l.Actual() != 96 {
		t.Errorf("terminado=%v actual=%d; quiero true y 96", l.Terminado(), l.Actual())
	}
}

// El total no puede bajar de lo ya leído: es un conflicto (409 en la API),
// no un dato mal escrito, por eso tiene su propio error.
func TestTotalMenorQueAvance(t *testing.T) {
	l, _ := NewLibro("Rayuela", "Cortázar", 300)
	l.SetActual(150)
	err := l.SetTotal(100)
	if !errors.Is(err, ErrTotalMenorQueAvance) {
		t.Errorf("total 100 con avance 150: error %v; quiero ErrTotalMenorQueAvance", err)
	}
	if l.Total() != 300 {
		t.Errorf("el total cambió a %d; quiero que siga en 300", l.Total())
	}
}

// Polimorfismo (Semana 6): un slice de la interfaz guarda los dos tipos y
// cada uno responde con su propia unidad.
func TestPolimorfismoContenido(t *testing.T) {
	libro, _ := NewLibro("Ficciones", "Borges", 200)
	audio, err := NewAudiolibro("El hobbit", "Tolkien", 660, "Ana")
	if err != nil {
		t.Fatal(err)
	}
	contenidos := []Contenido{libro, audio}
	quiero := []string{UnidadPaginas, UnidadMinutos}
	for i := 0; i < len(contenidos); i++ {
		if contenidos[i].Unidad() != quiero[i] {
			t.Errorf("%s: unidad %q; quiero %q", contenidos[i].Tipo(), contenidos[i].Unidad(), quiero[i])
		}
	}
	if _, err := NewAudiolibro("El hobbit", "Tolkien", 660, " "); !errors.Is(err, ErrNarradorVacio) {
		t.Errorf("narrador vacío: error %v; quiero ErrNarradorVacio", err)
	}
}
