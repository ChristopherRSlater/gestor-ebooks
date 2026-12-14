// Sistema de Gestión de Libros Electrónicos (e-books) como servicio web.
// Evaluación en Contacto con el Docente — Programación Orientada a Objetos en Go.
//
// El mismo sistema del Autónomo 1 (funciones) y del Autónomo 2 (POO), ahora
// expuesto como 9 servicios web que reciben y responden JSON.
//
// Ejecutar:  go run .      →  http://localhost:8080/libros
// Probar:    go test -race ./...
package main

import (
	"fmt"
	"net/http"
	"os"

	"gestor-ebooks/api"
	"gestor-ebooks/biblioteca"
	"gestor-ebooks/modelo"
)

// direccion es el puerto donde escucha el servidor.
// Tema: Constante (Semana 1).
const direccion = ":8080"

func main() {
	biblio := biblioteca.NewBiblioteca()
	if err := cargarEjemplos(biblio); err != nil {
		fmt.Println("Error al cargar los ejemplos:", err)
		os.Exit(1)
	}

	servicio := api.NewAPI(biblio)
	fmt.Println("Gestor de e-books en http://localhost" + direccion + " (prueba GET /libros)")

	// ListenAndServe solo regresa si el servidor no pudo arrancar o se cayó
	// (por ejemplo, el puerto ya está ocupado). Cada solicitud que llega se
	// atiende en su propia goroutine (Semana 7).
	if err := http.ListenAndServe(direccion, servicio.Rutas()); err != nil {
		fmt.Println("El servidor se detuvo:", err)
		os.Exit(1)
	}
}

// cargarEjemplos agrega 3 libros y 1 audiolibro para poder probar el
// servicio apenas arranca (los mismos ejemplos del Autónomo 2). Reciben los
// IDs 1, 2, 3 y 4.
func cargarEjemplos(b *biblioteca.Biblioteca) error {
	// Tema: Función anónima y closure (Semana 2). Esta función recuerda "b"
	// y se usa en el ciclo de abajo para crear, avanzar y agregar cada libro.
	agregarLibro := func(titulo, autor string, paginas, actual int) error {
		libro, err := modelo.NewLibro(titulo, autor, paginas)
		if err != nil {
			return err
		}
		if err := libro.SetActual(actual); err != nil {
			return err
		}
		_, err = b.Agregar(libro)
		return err
	}

	// Tema: Array de tamaño fijo (Semana 3). Los libros de ejemplo son
	// siempre exactamente 3, así que el tamaño [3] es parte del tipo y nunca
	// cambia; no hace falta un slice, que sirve cuando la cantidad varía.
	ejemplos := [3]struct {
		titulo, autor   string
		paginas, actual int
	}{
		{"Cien años de soledad", "Gabriel García Márquez", 471, 120},
		{"El principito", "Antoine de Saint-Exupéry", 96, 96},
		{"Don Quijote de la Mancha", "Miguel de Cervantes", 1072, 0},
	}
	for i := 0; i < len(ejemplos); i++ {
		e := ejemplos[i]
		if err := agregarLibro(e.titulo, e.autor, e.paginas, e.actual); err != nil {
			return err
		}
	}

	audio, err := modelo.NewAudiolibro("El hobbit", "J. R. R. Tolkien", 660, "Narrador de ejemplo")
	if err != nil {
		return err
	}
	if err := audio.SetActual(45); err != nil {
		return err
	}
	_, err = b.Agregar(audio)
	return err
}
