package modelo
// utilizo este pakete para manejar algunos de los errores que se encuentren vacios 
//cuando el usuario no ingrese caracteres
import "errors"

// Tema: Errores (Semana 5) — errores "centinela" creados con errors.New.
//
// Se declaran como variables del paquete para que quien llame pueda
// reconocerlos con errors.Is, incluso cuando vienen envueltos con %w.
var (
	// ErrTituloVacio indica que se intentó guardar un título en blanco.
	ErrTituloVacio = errors.New("el título no puede estar vacío")

	// ErrAutorVacio indica que se intentó guardar un autor en blanco.
	ErrAutorVacio = errors.New("el autor no puede estar vacío")

	// ErrNarradorVacio indica que se intentó guardar un narrador en blanco.
	ErrNarradorVacio = errors.New("el narrador no puede estar vacío")

	// ErrTotalInvalido indica un tamaño total (páginas o minutos) fuera de regla.
	ErrTotalInvalido = errors.New("tamaño total inválido")

	// ErrAvanceInvalido indica un avance de lectura fuera del rango permitido.
	ErrAvanceInvalido = errors.New("avance inválido")
)
