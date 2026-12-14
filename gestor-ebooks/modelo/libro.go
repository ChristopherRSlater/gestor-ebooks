package modelo

import (
	"fmt"
	"strings"
)

// Libro es un libro electrónico con su avance de lectura.
//
// Tema: Struct y encapsulación (Semanas 4 y 5). Todos los campos empiezan
// con minúscula, así que solo se pueden tocar desde este paquete. Desde
// fuera se usan los getters (Titulo) y los setters (SetTitulo), que validan.
type Libro struct {
	titulo string
	autor  string
	total  int // páginas totales
	actual int // página en la que va el lector
}

// NewLibro crea un libro nuevo que empieza en la página 0 (sin leer).
// Devuelve error si el título, el autor o las páginas no son válidos.
//
// Tema: Constructor NewX (Semana 4). Reutiliza los setters para que la regla
// de validación esté escrita una sola vez y no se pueda crear un libro
// inválido por esta vía.
func NewLibro(titulo, autor string, paginas int) (*Libro, error) {
	l := &Libro{}
	if err := l.SetTitulo(titulo); err != nil {
		return nil, err
	}
	if err := l.SetAutor(autor); err != nil {
		return nil, err
	}
	if err := l.SetTotal(paginas); err != nil {
		return nil, err
	}
	return l, nil
}

// --- Getters: receptor de VALOR (solo leen, no modifican el libro) ---

// Titulo devuelve el título del libro.
func (l Libro) Titulo() string { return l.titulo }

// Autor devuelve el autor del libro.
func (l Libro) Autor() string { return l.autor }

// Total devuelve el número de páginas del libro.
func (l Libro) Total() int { return l.total }

// Actual devuelve la página en la que va el lector.
func (l Libro) Actual() int { return l.actual }

// Tipo devuelve el nombre del tipo de contenido.
func (l Libro) Tipo() string { return TipoLibro }

// Unidad devuelve la unidad en la que se mide el avance.
func (l Libro) Unidad() string { return UnidadPaginas }

// Progreso devuelve el porcentaje leído (0 a 100).
// Se convierte a float64 antes de dividir para no perder los decimales.
func (l Libro) Progreso() float64 {
	if l.total == 0 {
		return 0
	}
	return float64(l.actual) / float64(l.total) * 100
}

// Terminado indica si ya se leyó todo el libro.
func (l Libro) Terminado() bool { return l.actual >= l.total }

// Detalle devuelve una línea de texto con los datos principales del libro.
func (l Libro) Detalle() string {
	return fmt.Sprintf("%s — %s (%d/%d %s)", l.titulo, l.autor, l.actual, l.total, l.Unidad())
}

// --- Setters: receptor de PUNTERO (modifican el libro original) ---

// SetTitulo cambia el título. No acepta títulos vacíos.
func (l *Libro) SetTitulo(titulo string) error {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return ErrTituloVacio
	}
	l.titulo = titulo
	return nil
}

// SetAutor cambia el autor. No acepta autores vacíos.
func (l *Libro) SetAutor(autor string) error {
	autor = strings.TrimSpace(autor)
	if autor == "" {
		return ErrAutorVacio
	}
	l.autor = autor
	return nil
}

// SetTotal cambia el tamaño total. Debe estar entre 1 y MaxTotal y no puede
// ser menor que lo ya leído (si no, el avance quedaría por encima del total).
func (l *Libro) SetTotal(total int) error {
	if total < 1 || total > MaxTotal {
		return fmt.Errorf("%w: %d (debe estar entre 1 y %d)", ErrTotalInvalido, total, MaxTotal)
	}
	if total < l.actual {
		// Tema: fmt.Errorf con %w (Semana 5): agrega el detalle sin perder el
		// error original, que la API reconoce con errors.Is para responder 409.
		return fmt.Errorf("%w: %d es menor que el avance actual (%d)", ErrTotalMenorQueAvance, total, l.actual)
	}
	l.total = total
	return nil
}

// SetActual cambia la página en la que va el lector. Debe estar entre 0 y el
// total; si no es válida, el libro queda sin cambios.
func (l *Libro) SetActual(actual int) error {
	if actual < 0 || actual > l.total {
		return fmt.Errorf("%w: %d no está entre 0 y %d", ErrAvanceInvalido, actual, l.total)
	}
	l.actual = actual
	return nil
}

// MarcarTerminado coloca el avance en la última página.
// No puede fallar (el total siempre es un avance válido), por eso no devuelve error.
func (l *Libro) MarcarTerminado() { l.actual = l.total }
