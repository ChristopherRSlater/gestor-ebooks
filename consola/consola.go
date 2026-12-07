// Paquete consola: entrada y salida por consola, con validaciones reutilizables.
package consola

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// ErrEntradaCerrada indica que el teclado ya no entrega datos
// (el usuario presionó Ctrl+Z / Ctrl+D o se acabó la entrada).
var ErrEntradaCerrada = errors.New("la entrada se cerró")

// Consola lee del teclado y escribe en pantalla.
//
// Tema: Struct (Semana 4). Antes el lector era una variable global del
// paquete; ahora es un campo privado de este struct y las funciones sueltas
// pasaron a ser métodos.
type Consola struct {
	lector *bufio.Reader

	// errEscritura guarda el PRIMER error que ocurra al escribir en pantalla.
	// Se guarda en lugar de devolverlo en cada impresión para no llenar el
	// menú de "if err != nil" tras cada línea; aun así NO se ignora: el
	// menú lo consulta con Error() después de cada opción.
	errEscritura error
}

// NewConsola crea una consola que lee de la entrada estándar.
func NewConsola() *Consola {
	return &Consola{lector: bufio.NewReader(os.Stdin)}
}

// Mostrar imprime las partes separadas por un espacio y agrega un salto de
// línea (igual que fmt.Println, pero solo con textos).
//
// Tema: Función variádica (Semana 2). Si la escritura falla, guarda el error
// (ver Error). Una vez que hay un error, ya no intenta escribir más.
func (c *Consola) Mostrar(partes ...string) {
	if c.errEscritura != nil {
		return
	}
	_, err := fmt.Println(strings.Join(partes, " "))
	if err != nil {
		c.errEscritura = fmt.Errorf("no se pudo escribir en pantalla: %w", err)
	}
}

// Escribir imprime un texto SIN salto de línea (se usa para las preguntas).
func (c *Consola) Escribir(texto string) {
	if c.errEscritura != nil {
		return
	}
	_, err := fmt.Print(texto)
	if err != nil {
		c.errEscritura = fmt.Errorf("no se pudo escribir en pantalla: %w", err)
	}
}

// Error devuelve el primer error de escritura ocurrido, o nil si no hubo ninguno.
func (c *Consola) Error() error {
	return c.errEscritura
}

// leerLinea lee una línea completa y le quita espacios y saltos de línea.
func (c *Consola) leerLinea() (string, error) {
	// Si la pantalla ya falló, no tiene sentido seguir pidiendo datos
	// (los bucles de validación repetirían la pregunta sin que nadie la vea).
	if c.errEscritura != nil {
		return "", c.errEscritura
	}

	linea, err := c.lector.ReadString('\n')
	if err != nil && len(linea) == 0 {
		if errors.Is(err, io.EOF) {
			return "", ErrEntradaCerrada
		}
		return "", fmt.Errorf("no se pudo leer la entrada: %w", err)
	}
	// Si hubo error pero sí llegó texto (última línea sin salto de línea),
	// se usa ese texto; el error aparecerá en la lectura siguiente.
	return strings.TrimSpace(linea), nil
}

// LeerTexto muestra un mensaje y pide un texto que NO puede estar vacío.
func (c *Consola) LeerTexto(mensaje string) (string, error) {
	for {
		c.Escribir(mensaje)
		texto, err := c.leerLinea()
		if err != nil {
			return "", err
		}
		if texto != "" {
			return texto, nil
		}
		c.Mostrar("  [!] El texto no puede estar vacío. Intenta de nuevo.")
	}
}

// LeerEntero muestra un mensaje y pide un número entero; repite hasta que sea válido.
func (c *Consola) LeerEntero(mensaje string) (int, error) {
	for {
		c.Escribir(mensaje)
		texto, err := c.leerLinea()
		if err != nil {
			return 0, err
		}
		numero, errNum := strconv.Atoi(texto)
		if errNum != nil {
			c.Mostrar("  [!] Debes escribir un número entero. Intenta de nuevo.")
			continue
		}
		return numero, nil
	}
}

// LeerEnteroEnRango pide un entero y valida que esté entre minimo y maximo (inclusive).
func (c *Consola) LeerEnteroEnRango(mensaje string, minimo, maximo int) (int, error) {
	for {
		numero, err := c.LeerEntero(mensaje)
		if err != nil {
			return 0, err
		}
		if numero >= minimo && numero <= maximo {
			return numero, nil
		}
		c.Mostrar(fmt.Sprintf("  [!] El número debe estar entre %d y %d.", minimo, maximo))
	}
}

// Confirmar hace una pregunta de sí/no y devuelve true si la respuesta es "s" o "si".
func (c *Consola) Confirmar(mensaje string) (bool, error) {
	c.Escribir(mensaje + " (s/n): ")
	texto, err := c.leerLinea()
	if err != nil {
		return false, err
	}
	respuesta := strings.ToLower(texto)
	return respuesta == "s" || respuesta == "si" || respuesta == "sí", nil
}

// Pausar espera a que el usuario presione Enter.
func (c *Consola) Pausar() error {
	c.Escribir("\nPresiona Enter para continuar...")
	_, err := c.leerLinea()
	return err
}

// Separador imprime una línea decorativa para ordenar la salida en pantalla.
func (c *Consola) Separador() {
	c.Mostrar(strings.Repeat("=", 60))
}
