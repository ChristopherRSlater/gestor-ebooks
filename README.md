# Sistema de Gestión de Libros Electrónicos (e-books) — versión POO

Proyecto del **Autónomo 1 y Autonomo 2** — Programación Orientada a Objetos en Go
Universidad Internacional del Ecudor 

## Descripción

Programa de consola escrito en Go que administra una biblioteca personal de libros electrónicos: registrar contenidos, buscarlos, controlar el avance de lectura y ver un reporte general.

Esta versión es la refactorización a **Programación Orientada a Objetos** de la versión funcional anterior (slices paralelos y funciones sueltas). Conserva todas sus funcionalidades. Como Go no tiene clases, se usan **structs con métodos**, **constructores `NewX`**, **campos privados** e **interfaces**.

**Alcance:** menú en consola, validación de datos, registro, búsqueda, eliminación, avance de lectura y reporte. Los datos viven en memoria mientras el programa está abierto (no hay base de datos ni archivos).

## Estructura del proyecto

```
gestor-ebooks/
├── go.mod
├── main.go                       # App: menú y flujo del programa
├── modelo/
│   ├── contenido.go              # interfaz Contenido y constantes
│   ├── libro.go                  # struct Libro
│   ├── audiolibro.go             # struct Audiolibro (incrusta Libro)
│   └── errores.go                # errores del dominio
├── biblioteca/
│   ├── biblioteca.go             # struct Biblioteca: agregar, buscar, eliminar
│   └── estadisticas.go           # struct Estadisticas: reporte general
└── consola/
    └── consola.go                # struct Consola: entrada de datos
```

## Funcionalidades (idénticas a la versión funcional)

1. Agregar libro · 2. Listar libros · 3. Buscar por título · 4. Eliminar libro (con confirmación) · 5. Actualizar página de lectura · 6. Marcar como terminado · 7. Reporte general · 0. Salir.

**Única ampliación:** al agregar, se pregunta si es *Libro* o *Audiolibro*. Se añadió el audiolibro para tener una segunda implementación de la interfaz `Contenido` (requisito de la rúbrica). El flujo de las demás opciones no cambia.

## Decisiones de diseño

### 1. ¿Por qué estas entidades?

| Entidad | Por qué existe |
|---|---|
| `Libro` | Reemplaza los cuatro slices paralelos (`titulos[i]`, `autores[i]`, `paginasTotales[i]`, `paginaActual[i]`). Antes un libro era "lo que coincide en la posición i" de cuatro listas; ahora es **un solo valor** que agrupa sus datos y sabe validarlos. |
| `Audiolibro` | Segunda forma de contenido: se mide en minutos y tiene narrador. Reutiliza `Libro` por incrustación en vez de copiar código. |
| `Contenido` (interfaz) | Lo que `Libro` y `Audiolibro` tienen en común. La biblioteca y el menú solo conocen esta interfaz. |
| `Biblioteca` | Reemplaza las funciones de `catalogo`. Es dueña de la lista y es la única que la modifica. |
| `Estadisticas` | Reemplaza al paquete `reportes`: agrupa los resultados del resumen en un solo valor. |
| `Consola` | Reemplaza las funciones de `utilidades` y la variable global `lector`; ahora el lector es un campo privado. |
| `App` (en `main.go`) | Reemplaza las funciones `opcionAgregar`, `opcionBuscar`, etc., que recibían los cuatro slices en cada llamada. |

No se crearon `Usuario` ni `Prestamo`: la versión original no los tenía y agregarlos sería inventar funcionalidades.

### 2. ¿Por qué receptor de valor o de puntero?

**Regla usada:** si el método solo *lee*, receptor de **valor**; si *modifica* el original, receptor de **puntero**.

| Método | Receptor | Razón |
|---|---|---|
| `Libro.Titulo()`, `Total()`, `Progreso()`, `Terminado()`, `Detalle()` | valor `(l Libro)` | Solo leen; trabajar con una copia no cambia nada. |
| `Libro.SetTitulo()`, `SetActual()`, `MarcarTerminado()` | puntero `(l *Libro)` | Deben cambiar el libro guardado en la biblioteca. Con receptor de valor se modificaría una copia y el cambio se perdería. |
| `Biblioteca.Agregar()`, `Eliminar()` | puntero | Cambian el slice interno (su tamaño). |
| `Biblioteca.Cantidad()`, `Obtener()`, `Buscar()`, `Estadisticas()` | valor | Solo consultan. |
| `Estadisticas.Total()`, `Terminados()`, `MasLargo()`... | valor | Solo leen un resultado ya calculado; no hay nada que modificar. |
| `Consola.LeerTexto()`, etc. | puntero | El lector (`bufio.Reader`) tiene estado interno que avanza al leer; no debe copiarse. |
| Constructores `NewLibro`, `NewBiblioteca`... | devuelven puntero | Así todas las partes del programa comparten el **mismo** objeto. |

Ejemplo del código:

```go
func (l Libro) Progreso() float64 { ... }        // solo lee → valor
func (l *Libro) SetActual(actual int) error { ... } // modifica → puntero
```

> Nota: mezclar ambos receptores en un mismo tipo es válido en Go y es justo lo que pide el tema (Semana 4). El tipo que se guarda en la biblioteca es `*Libro`, cuyo conjunto de métodos incluye los de valor y los de puntero.

### 3. ¿Por qué slice o map?

| Estructura | Dónde | Razón |
|---|---|---|
| **Slice** `[]modelo.Contenido` | `Biblioteca.items` | **El orden importa**: el menú numera los contenidos (1, 2, 3...) y el usuario elige por ese número. También se recorre completo para listar y buscar. |
| **Slice** `[]int` | `Biblioteca.Buscar()` | Devuelve las posiciones encontradas, en orden. |
| **Map** `map[string]int` | `Estadisticas.PorTipo` | Se busca por **clave** (el nombre del tipo, `"Libro"` o `"Audiolibro"`) y se va sumando. Se lee con la forma «coma ok» (`n, ok := e.PorTipo[...]`). |

No se usó un map para la biblioteca porque la búsqueda del programa es por texto parcial dentro del título (no por clave exacta) y porque se perdería el orden numerado.

## Encapsulación

Todos los campos de datos están en minúscula (privados) en `Libro`, `Audiolibro`, `Biblioteca`, `Estadisticas`, `Consola` y `App`. Desde fuera del paquete solo se accede con métodos al estilo Go:

```go
libro.Titulo()                 // getter, sin prefijo "Get"
libro.SetActual(200)           // setter con receptor puntero; valida 0 <= actual <= total
```

**Única excepción, y por qué:** `Audiolibro` incrusta a `Libro` (composición, Semana 4), y en Go el campo incrustado se llama igual que su tipo, es decir `Libro`, con mayúscula. Ese campo no expone datos: título, autor, total y avance siguen privados dentro de `Libro`. Se acepta porque la incrustación es la forma de reutilizar los métodos de `Libro` sin copiar código.

`Estadisticas` no tiene setters a propósito: es un resultado ya calculado y solo se lee (`Total()`, `Terminados()`, `EnProceso()`, `PromedioPaginas()`, `MasLargo()`, `CantidadDeTipo()`).

Reglas de negocio validadas en los setters: título y autor no vacíos, total entre 1 y 5000 (y no menor que lo ya leído), avance entre 0 y el total, narrador no vacío.

## Errores

Toda función que puede fallar devuelve `error`, y quien la llama lo revisa con `if err != nil`.

- Errores propios con `errors.New` (`ErrTituloVacio`, `ErrAvanceInvalido`, `ErrBibliotecaVacia`...).
- Se envuelven con `fmt.Errorf("%w: ...")` para agregar detalle sin perder el error original.
- El menú los reconoce con `errors.Is`, por ejemplo para distinguir una biblioteca vacía de un fallo real.

**Errores de impresión:** `fmt.Println` también devuelve un `error`. Para no repetir `if err != nil` tras cada línea, `Consola.Mostrar(partes ...string)` (función variádica) imprime y **guarda el primer error** en un campo privado; el ciclo del menú lo revisa con `a.con.Error()` después de cada opción y las lecturas se detienen si ya hubo uno. Así no se ignora ningún error de `fmt`.

La lectura del teclado también devuelve `error`: así se eliminó el `os.Exit` que estaba escondido dentro de `utilidades`; ahora solo `main` decide cuándo terminar el programa.

## Interfaces y polimorfismo

```go
type Contenido interface {
    Titulo() string
    Progreso() float64
    Terminado() bool
    SetActual(actual int) error
    // ...
}
```

`*Libro` y `*Audiolibro` la cumplen **de forma implícita** (sin `implements`). La biblioteca guarda `[]Contenido` y el menú (`listar`, `actualizarPagina`, `reporte`) trabaja con la interfaz sin saber de qué tipo es cada elemento: `c.Progreso()` y `c.SetActual(n)` funcionan igual para ambos.

### Dónde se previó la interfaz (desde el Autónomo 1)

En la versión funcional del Autónomo 1 ya había un punto de unión claro: todo contenido necesita **título, autor, tamaño total y avance**, y las mismas operaciones (calcular progreso, saber si terminó, cambiar el avance). Ahí se previó que una segunda forma de contenido (el audiolibro) compartiría esas operaciones. Por eso `Contenido` agrupa solo lo que `Libro` y `Audiolibro` tienen en común, y la `Biblioteca` guarda `[]Contenido` en vez de `[]Libro`. Si mañana se agrega una revista o un podcast, solo hay que crear el struct nuevo con esos métodos; la biblioteca y el menú no cambian.

## Cumplimiento de la rúbrica

| Criterio | Dónde se cumple |
|---|---|
| Structs y estructuras de datos | `modelo/libro.go`, `modelo/audiolibro.go`, `biblioteca/biblioteca.go` (constructores `NewX` y métodos; slice para el orden, map `porTipo` para contar por clave) |
| Decisiones de diseño | Este README: entidades, receptor de valor o de puntero, slice o map, con ejemplos |
| Avance funcional | `go build ./...` compila; las 7 opciones del menú funcionan (se muestran en el video) |
| Encapsulación | Campos en minúscula; `Titulo()` / `SetTitulo()`; setters con receptor puntero que validan (`modelo/libro.go`) |
| Errores e interfaces | `if err != nil` en todos los llamadores; `errors.New`, `%w`, `errors.Is`; interfaz `Contenido` con `Libro` y `Audiolibro` usada en `Biblioteca.Agregar` y en el menú |
| Comentarios | Cada elemento exportado está documentado; comentarios `// Tema: ... (Semana N)` y del porqué en las partes complejas |

## Temas de las Semanas 1 a 6 aplicados

| Semana | Dónde se usa |
|---|---|
| 1 | `var`, `const` (`MaxTotal`), `:=`, `if/else`, `switch` del menú, `for` como único ciclo, punteros |
| 2 | Múltiples retornos `(valor, error)`, paquetes locales, visibilidad por mayúscula, closure `agregarLibro` en `cargarEjemplos` |
| 3 | Slices (`append`, `copy`, `s[i:j]`, `make`), map con «coma ok» |
| 4 | `struct`, métodos con receptor de valor y puntero, constructores `NewX`, incrustación (`Audiolibro` incrusta `Libro`) |
| 5 | Campos privados, getters/setters con validación, `errors.New`, `fmt.Errorf` con `%w`, `errors.Is` |
| 6 | Interfaz `Contenido`, implementación implícita, polimorfismo |

Librería estándar usada: `fmt`, `bufio`, `os`, `io`, `strings`, `strconv`, `errors`. Sin paquetes de terceros.

## Cómo ejecutar

Requisito: [Go](https://go.dev/dl/) 1.21 o superior.

```bash
git clone https://github.com/ChristopherRSlater/gestor-ebooks.git
cd gestor-ebooks
go run .
```

Compilar: `go build ./...` — Ejecutable: `go build -o gestor-ebooks.exe .`

## Autor

Christopher — Universidad Internacional del Ecuador, sección 2-CIB-2B.
