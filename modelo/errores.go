package modelo

import "errors"

// Tema: Errores (Semana 5) — errores "centinela" creados con errors.New.
//
// Se declaran como variables del paquete para que quien llame pueda
// reconocerlos con errors.Is, incluso cuando vienen envueltos con %w.
// La capa web (paquete api) usa justamente errors.Is para traducir cada uno
// a un código HTTP: los de datos inválidos a 400 y el de conflicto a 409.
var (
	// ErrTituloVacio indica que se intentó guardar un título en blanco.
	ErrTituloVacio = errors.New("el título no puede estar vacío")

	// ErrAutorVacio indica que se intentó guardar un autor en blanco.
	ErrAutorVacio = errors.New("el autor no puede estar vacío")

	// ErrNarradorVacio indica que se intentó guardar un narrador en blanco.
	ErrNarradorVacio = errors.New("el narrador no puede estar vacío")

	// ErrTotalInvalido indica un tamaño total (páginas o minutos) fuera de 1..MaxTotal.
	ErrTotalInvalido = errors.New("tamaño total inválido")

	// ErrTotalMenorQueAvance indica que se quiso bajar el total por debajo de
	// lo ya leído. NUEVO en la versión web: antes compartía ErrTotalInvalido,
	// pero no es un dato mal escrito sino un choque con el estado actual del
	// libro, así que el servicio web lo responde con 409 (conflicto) y no 400.
	ErrTotalMenorQueAvance = errors.New("el total no puede ser menor que el avance actual")

	// ErrAvanceInvalido indica un avance de lectura fuera del rango permitido.
	ErrAvanceInvalido = errors.New("avance inválido")
)
