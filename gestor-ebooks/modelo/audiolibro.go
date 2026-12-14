package modelo

import (
	"fmt"
	"strings"
)

// Audiolibro es un libro que se escucha: su avance se mide en minutos y
// además tiene un narrador.
//
// Tema: Composición por incrustación (Semana 4). Al incrustar Libro, el
// Audiolibro hereda sus campos y métodos (título, autor, progreso, setters...)
// sin copiar código. Aquí solo se escribe lo que es distinto.
type Audiolibro struct {
	Libro    // en un audiolibro, total y actual se miden en minutos
	narrador string
}

// NewAudiolibro crea un audiolibro nuevo que empieza en el minuto 0.
// Devuelve error si algún dato no es válido.
func NewAudiolibro(titulo, autor string, minutos int, narrador string) (*Audiolibro, error) {
	base, err := NewLibro(titulo, autor, minutos)
	if err != nil {
		return nil, err
	}
	a := &Audiolibro{Libro: *base}
	if err := a.SetNarrador(narrador); err != nil {
		return nil, err
	}
	return a, nil
}

// Narrador devuelve quien narra el audiolibro.
func (a Audiolibro) Narrador() string { return a.narrador }

// SetNarrador cambia el narrador. No acepta valores vacíos.
func (a *Audiolibro) SetNarrador(narrador string) error {
	narrador = strings.TrimSpace(narrador)
	if narrador == "" {
		return ErrNarradorVacio
	}
	a.narrador = narrador
	return nil
}

// Tipo devuelve el nombre del tipo de contenido (reemplaza el de Libro).
func (a Audiolibro) Tipo() string { return TipoAudiolibro }

// Unidad devuelve la unidad del avance: minutos (reemplaza la de Libro).
func (a Audiolibro) Unidad() string { return UnidadMinutos }

// Detalle devuelve una línea de texto con los datos principales.
//
// Se vuelve a escribir en lugar de heredarla porque la incrustación NO es
// herencia con polimorfismo: Libro.Detalle() llamaría a Libro.Unidad() y
// mostraría "páginas". Por eso Audiolibro necesita su propia versión.
func (a Audiolibro) Detalle() string {
	return fmt.Sprintf("%s — %s (%d/%d %s, narra %s)",
		a.titulo, a.autor, a.actual, a.total, a.Unidad(), a.narrador)
}
