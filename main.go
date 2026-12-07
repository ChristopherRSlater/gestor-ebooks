// Sistema de Gestión de Libros Electrónicos (e-books)
// Autónomo 1 y 2 — Materia: Programación Orientada a Objetos en Go
//
// Programa de consola organizado con POO: structs con métodos, campos privados, errores explícitos e interfaces.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"gestor-ebooks/biblioteca"
	"gestor-ebooks/consola"
	"gestor-ebooks/modelo"
)

// App reúne lo que necesita el menú: la biblioteca y la consola.
// Tema: Struct con métodos (Semana 4). Las funciones sueltas del menú
// (opcionAgregar, opcionBuscar) pasan a ser métodos de App, así ya no hay que pasarles los datos como parámetros en cada llamada.
type App struct {
	biblio *biblioteca.Biblioteca
	con    *consola.Consola
}

// NewApp crea la aplicación y carga los contenidos de ejemplo.
func NewApp() (*App, error) {
	a := &App{biblio: biblioteca.NewBiblioteca(), con: consola.NewConsola()}
	if err := a.cargarEjemplos(); err != nil {
		return nil, err
	}
	return a, nil
}

// cargarEjemplos agrega 3 libros de ejemplo y un
// audiolibro, para poder probar el programa rápidamente.
func (a *App) cargarEjemplos() error {
	// Tema: Función anónima y closure (Tema visto en la Semana 2). Esta función recuerda "a" y
	// evita repetir tres veces el mismo bloque de crear, avanzar y agregar.
	agregarLibro := func(titulo, autor string, paginas, actual int) error {
		libro, err := modelo.NewLibro(titulo, autor, paginas)
		if err != nil {
			return err
		}
		if err := libro.SetActual(actual); err != nil {
			return err
		}
		return a.biblio.Agregar(libro)
	}

	if err := agregarLibro("Cien años de soledad", "Gabriel García Márquez", 471, 120); err != nil {
		return err
	}
	if err := agregarLibro("El principito", "Antoine de Saint-Exupéry", 96, 96); err != nil {
		return err
	}
	if err := agregarLibro("Don Quijote de la Mancha", "Miguel de Cervantes", 1072, 0); err != nil {
		return err
	}

	audio, err := modelo.NewAudiolibro("El hobbit", "J. R. R. Tolkien", 660, "Narrador de ejemplo")
	if err != nil {
		return err
	}
	if err := audio.SetActual(45); err != nil {
		return err
	}
	return a.biblio.Agregar(audio)
}

func main() {
	app, err := NewApp()
	if err != nil {
		imprimir("Error al iniciar el programa: " + err.Error())
		os.Exit(1)
	}

	if err := app.Ejecutar(); err != nil {
		// Tema: errors.Is (Semana 5). Se reconoce el error aunque venga envuelto.
		if errors.Is(err, consola.ErrEntradaCerrada) {
			imprimir("\nEntrada finalizada. Hasta pronto.")
			return
		}
		imprimir("Error: " + err.Error())
		os.Exit(1)
	}
}

// Ejecutar muestra el menú en bucle hasta que el usuario elige salir.
// Solo devuelve error si falla la lectura del teclado; los errores de datos
// (por ejemplo una página inválida) se avisan al usuario y el programa sigue.
func (a *App) Ejecutar() error {
	opcion := -1
	for opcion != 0 {
		a.mostrarMenu()

		var err error
		opcion, err = a.con.LeerEnteroEnRango("Elige una opción: ", 0, 7)
		if err != nil {
			return err
		}
		a.con.Mostrar()

		// Tema: switch visto en la (Semana 2).
		switch opcion {
		case 1:
			err = a.agregar()
		case 2:
			err = a.listar()
		case 3:
			err = a.buscar()
		case 4:
			err = a.eliminar()
		case 5:
			err = a.actualizarPagina()
		case 6:
			err = a.marcarTerminado()
		case 7:
			err = a.reporte()
		case 0:
			a.con.Mostrar("¡Gracias por usar el gestor de e-books! Hasta pronto.")
		}
		if err != nil {
			return err
		}
		// Los métodos Mostrar/Escribir no devuelven error en cada llamada;
		// aquí se revisa si alguna impresión de esta opción falló.
		if err := a.con.Error(); err != nil {
			return err
		}

		if opcion != 0 {
			if err := a.con.Pausar(); err != nil {
				return err
			}
		}
	}
	return nil
}

// imprimir escribe un mensaje en pantalla y revisa el error de escritura.
// Se usa solo en main(), donde puede no existir una Consola todavía; si
// escribir falla no hay otro lugar donde avisar, así que se termina con código.
func imprimir(texto string) {
	if _, err := fmt.Println(texto); err != nil {
		os.Exit(1)
	}
}

// mostrarMenu imprime las opciones disponibles.
func (a *App) mostrarMenu() {
	a.con.Mostrar()
	a.con.Separador()
	a.con.Mostrar("   GESTOR DE LIBROS ELECTRÓNICOS")
	a.con.Separador()
	a.con.Mostrar("   1. Agregar libro")
	a.con.Mostrar("   2. Listar libros")
	a.con.Mostrar("   3. Buscar libro por título")
	a.con.Mostrar("   4. Eliminar libro")
	a.con.Mostrar("   5. Actualizar página de lectura")
	a.con.Mostrar("   6. Marcar libro como terminado")
	a.con.Mostrar("   7. Ver reporte general")
	a.con.Mostrar("   0. Salir")
	a.con.Separador()
}

// agregar pide los datos de un libro o audiolibro nuevo y lo guarda.
func (a *App) agregar() error {
	a.con.Mostrar("--- Agregar libro ---")
	tipo, err := a.con.LeerEnteroEnRango("Tipo (1 = Libro, 2 = Audiolibro): ", 1, 2)
	if err != nil {
		return err
	}
	titulo, err := a.con.LeerTexto("Título: ")
	if err != nil {
		return err
	}
	autor, err := a.con.LeerTexto("Autor: ")
	if err != nil {
		return err
	}

	// nuevo es la interfaz: puede guardar un Libro o un Audiolibro.
	var nuevo modelo.Contenido

	if tipo == 1 {
		paginas, err := a.con.LeerEnteroEnRango("Número de páginas (1-5000): ", 1, modelo.MaxTotal)
		if err != nil {
			return err
		}
		libro, errNuevo := modelo.NewLibro(titulo, autor, paginas)
		if errNuevo != nil {
			a.con.Mostrar("  [!]", errNuevo.Error())
			return nil
		}
		nuevo = libro
	} else {
		minutos, err := a.con.LeerEnteroEnRango("Duración en minutos (1-5000): ", 1, modelo.MaxTotal)
		if err != nil {
			return err
		}
		narrador, err := a.con.LeerTexto("Narrador: ")
		if err != nil {
			return err
		}
		audio, errNuevo := modelo.NewAudiolibro(titulo, autor, minutos, narrador)
		if errNuevo != nil {
			a.con.Mostrar("  [!]", errNuevo.Error())
			return nil
		}
		nuevo = audio
	}

	if errAgregar := a.biblio.Agregar(nuevo); errAgregar != nil {
		a.con.Mostrar("  [!]", errAgregar.Error())
		return nil
	}
	a.con.Mostrar("  ✔ Libro agregado correctamente.")
	return nil
}

// listar imprime todos los contenidos en forma de la tabla.
func (a *App) listar() error {
	if a.biblio.Cantidad() == 0 {
		a.con.Mostrar("  (No hay libros registrados todavía)")
		return nil
	}

	a.con.Mostrar(fmt.Sprintf("%-4s %-26s %-18s %-11s %-13s %-10s", "N°", "Título", "Autor", "Tipo", "Tamaño", "Progreso"))
	a.con.Mostrar("--------------------------------------------------------------------------------------")

	for i := 0; i < a.biblio.Cantidad(); i++ {
		c, err := a.biblio.Obtener(i)
		if err != nil {
			return err
		}
		// Polimorfismo: Progreso() y Terminado() funcionan igual para
		// cualquier Contenido, sin saber si es Libro o Audiolibro.
		estado := fmt.Sprintf("%.0f%%", c.Progreso())
		if c.Terminado() {
			estado = "Terminado"
		}
		tamano := fmt.Sprintf("%d %s", c.Total(), c.Unidad())
		// %-26.25s corta el texto para que quepa demtrp de la columna.
		a.con.Mostrar(fmt.Sprintf("%-4d %-26.25s %-18.17s %-11s %-13s %-10s",
			i+1, c.Titulo(), c.Autor(), c.Tipo(), tamano, estado))
	}
	return nil
}

// buscar pide un texto y muestra los contenidos que coinciden.
func (a *App) buscar() error {
	a.con.Mostrar("--- Buscar libro ---")
	texto, err := a.con.LeerTexto("Texto a buscar en el título: ")
	if err != nil {
		return err
	}

	posiciones := a.biblio.Buscar(texto)
	if len(posiciones) == 0 {
		a.con.Mostrar("  No se encontraron libros con ese texto.")
		return nil
	}
	for i := 0; i < len(posiciones); i++ {
		c, err := a.biblio.Obtener(posiciones[i])
		if err != nil {
			return err
		}
		a.con.Mostrar(fmt.Sprintf("  %d) %s", posiciones[i]+1, c.Detalle()))
	}
	return nil
}

// eliminar muestra la lista, pide un número y elimina ese contenido.
func (a *App) eliminar() error {
	a.con.Mostrar("--- Eliminar libro ---")
	indice, err := a.elegir()
	if err != nil {
		return err
	}
	if indice < 0 {
		return nil
	}

	c, err := a.biblio.Obtener(indice)
	if err != nil {
		return err
	}
	ok, err := a.con.Confirmar("¿Seguro que quieres eliminar \"" + c.Titulo() + "\"?")
	if err != nil {
		return err
	}
	if !ok {
		a.con.Mostrar("  Operación cancelada.")
		return nil
	}

	if errEliminar := a.biblio.Eliminar(indice); errEliminar != nil {
		a.con.Mostrar("  [!]", errEliminar.Error())
		return nil
	}
	a.con.Mostrar("  ✔ Libro eliminado.")
	return nil
}

// actualizarPagina cambia el punto en el que va el lector.
func (a *App) actualizarPagina() error {
	a.con.Mostrar("--- Actualizar página de lectura ---")
	indice, err := a.elegir()
	if err != nil {
		return err
	}
	if indice < 0 {
		return nil
	}

	c, err := a.biblio.Obtener(indice)
	if err != nil {
		return err
	}
	nueva, err := a.con.LeerEntero(fmt.Sprintf("Avance en %s (0-%d): ", c.Unidad(), c.Total()))
	if err != nil {
		return err
	}

	// SetActual valida la regla de negocio; aquí solo se revisa su error.
	if errSet := c.SetActual(nueva); errSet != nil {
		if errors.Is(errSet, modelo.ErrAvanceInvalido) {
			a.con.Mostrar("  [!] Valor inválido:", errSet.Error())
		} else {
			a.con.Mostrar("  [!]", errSet.Error())
		}
		return nil
	}
	a.con.Mostrar(fmt.Sprintf("  ✔ Progreso actualizado: %.1f%%", c.Progreso()))
	return nil
}

// marcarTerminado marca un contenido como leído por completo.
func (a *App) marcarTerminado() error {
	a.con.Mostrar("--- Marcar libro como terminado ---")
	indice, err := a.elegir()
	if err != nil {
		return err
	}
	if indice < 0 {
		return nil
	}

	c, err := a.biblio.Obtener(indice)
	if err != nil {
		return err
	}
	c.MarcarTerminado()
	a.con.Mostrar("  ✔ ¡Libro terminado! Felicitaciones por la lectura.")
	return nil
}

// reporte imprime el resumen general de la biblioteca.
func (a *App) reporte() error {
	e, err := a.biblio.Estadisticas()
	if err != nil {
		if errors.Is(err, biblioteca.ErrBibliotecaVacia) {
			a.con.Mostrar("  (No hay libros para generar un reporte)")
			return nil
		}
		return err
	}

	a.con.Mostrar("  Total de libros       :", strconv.Itoa(e.Total()))
	a.con.Mostrar("  Libros terminados     :", strconv.Itoa(e.Terminados()))
	a.con.Mostrar("  Libros en proceso     :", strconv.Itoa(e.EnProceso()))

	// Tema: Map con "coma ok" (Semana 3). Si el tipo no existe en el map,
	// ok es false y no se muestra la línea.
	if n, ok := e.CantidadDeTipo(modelo.TipoLibro); ok {
		a.con.Mostrar("  Libros (texto)        :", strconv.Itoa(n))
	}
	if n, ok := e.CantidadDeTipo(modelo.TipoAudiolibro); ok {
		a.con.Mostrar("  Audiolibros           :", strconv.Itoa(n))
	}

	masLargo := e.MasLargo()
	if masLargo == nil {
		a.con.Mostrar("  Promedio de páginas   : -")
		a.con.Mostrar("  Libro más largo       : -")
		return nil
	}
	a.con.Mostrar(fmt.Sprintf("  Promedio de páginas   : %.1f", e.PromedioPaginas()))
	a.con.Mostrar(fmt.Sprintf("  Libro más largo       : %s (%d páginas)", masLargo.Titulo(), masLargo.Total()))
	return nil
}

// elegir lista los contenidos y pide al usuario el número de uno.
// Devuelve su posición (empezando en 0) o -1 si no hay nada registrado.
func (a *App) elegir() (int, error) {
	if a.biblio.Cantidad() == 0 {
		a.con.Mostrar("  (No hay libros registrados todavía)")
		return -1, nil
	}

	if err := a.listar(); err != nil {
		return -1, err
	}

	numero, err := a.con.LeerEnteroEnRango("\nNúmero del libro: ", 1, a.biblio.Cantidad())
	if err != nil {
		return -1, err
	}
	return numero - 1, nil
}
