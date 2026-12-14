# Gestor de Libros Electrónicos (e-books) — Servicio web en Go

**Evaluación en Contacto con el Docente · Generación de Servicios Web del Sistema**
Programación Orientada a Objetos (Go) · Universidad Internacional del Ecuador

| Dato | Valor |
|---|---|
| Autor | Christopher Slater (GitHub: ChristopherRSlater) · sección 2-CIB-2B |
| Modalidad | Individual |
| Fecha de entrega | 13 de diciembre de 2026 |

## Objetivo

Exponer como **aplicación web** el mismo sistema de gestión de libros electrónicos del Aprendizaje Autónomo 1 (funciones) y del Autónomo 2 (POO): un lector registra sus libros y audiolibros, controla su avance de lectura y consulta un reporte, ahora mediante **9 servicios web que reciben y responden JSON**, seguros ante **varias solicitudes simultáneas** y respaldados por **pruebas automatizadas**.

## Qué hace (funcionalidades principales)

- **Registrar** un libro (se mide en páginas) o un audiolibro (en minutos, con narrador). Cada uno recibe un **ID numérico estable**.
- **Listar** todos, **consultar** uno por su ID y **buscar** por texto en el título.
- **Editar** título, autor, tamaño y narrador (todo o nada: si un dato es inválido no cambia nada).
- **Actualizar el avance** de lectura y **marcarlo como terminado**.
- **Eliminar** un contenido sin que los demás cambien de ID.
- **Reporte general**: total, terminados, en proceso, libros vs. audiolibros, promedio de páginas y libro más largo.

Son las 7 opciones del menú del Autónomo 2 (agregar, listar, buscar, eliminar, actualizar página, marcar terminado, reporte), más **consultar por ID** y **editar**, que la web necesita porque ya no hay una pantalla donde elegir “el número 3 de la lista”.

## Temas del curso aplicados

El proyecto usa **solo** los temas vistos en el curso (Semanas 1 a 7):

- Rutas con el `ServeMux` clásico de `net/http` y un `switch r.Method` dentro de cada handler, como en el ejemplo de la Semana 6.
- El ID se lee de la URL con `strings.TrimPrefix` + `strings.Split` (slice de partes) y `strconv.Atoi`. `strings` y `strconv` ya se usaban en el Autónomo 2 (`modelo`, `consola.LeerEntero`).
- Ciclos solo con `for` de tres componentes, condicional o infinito (Semana 1); no se usa `for range`.
- Pruebas de servicios con `httptest.NewRequest` + `httptest.NewRecorder`, y una de punta a punta con `httptest.NewServer`; concurrencia con goroutines, `sync.WaitGroup`, canales con búfer y `go test -race`.

## Cómo ejecutar

Requisito: [Go](https://go.dev/dl/) 1.21 o superior.

```bash
go run .                 # servidor en http://localhost:8080 (carga 4 ejemplos: IDs 1 a 4)
go test ./...            # todas las pruebas
go test -race ./...      # con el detector de carreras (en Windows necesita gcc; ver Limitaciones)
go test -v ./api         # servicios, aceptación y concurrencia, una por una
```

Desde otra terminal (Git Bash, o `curl.exe` en PowerShell):

```bash
curl localhost:8080/libros
curl -X POST localhost:8080/libros -d '{"tipo": "audiolibro", "titulo": "Rayuela", "autor": "Julio Cortázar", "total": 300, "narrador": "Ana"}'
curl "localhost:8080/libros/buscar?titulo=quijote"
curl -X PUT localhost:8080/libros/1/avance -d '{"actual": 200}'
curl -X PUT localhost:8080/libros/3/terminado
curl -X PUT localhost:8080/libros/1 -d '{"titulo": "Cien años de soledad", "autor": "Gabriel García Márquez", "total": 500}'
curl -X DELETE localhost:8080/libros/2
curl localhost:8080/libros/3
curl localhost:8080/reporte
```

## Servicios (9)

| Método y ruta | Qué hace | Entrada JSON | Éxito | Errores |
|---|---|---|---|---|
| `GET /libros` | Lista todos en orden de creación | — | 200 | — |
| `POST /libros` | Registra un libro o audiolibro | `{"tipo", "titulo", "autor", "total", "narrador"}` | 201 | 400 datos inválidos · 409 ya existe (mismo título y autor) |
| `GET /libros/buscar?titulo=` | Busca por texto en el título | — | 200 | 400 falta `titulo` |
| `GET /libros/{id}` | Un contenido | — | 200 | 400 ID inválido · 404 |
| `PUT /libros/{id}` | Edita título, autor, total y narrador | `{"titulo", "autor", "total", "narrador"}` | 200 | 400 · 404 · 409 total menor que lo leído o duplicado |
| `DELETE /libros/{id}` | Elimina | — | 204 | 400 · 404 |
| `PUT /libros/{id}/avance` | Actualiza la página o minuto | `{"actual": 120}` | 200 | 400 fuera de rango o falta `actual` · 404 |
| `PUT /libros/{id}/terminado` | Marca como terminado | — | 200 | 400 · 404 · 409 ya estaba terminado |
| `GET /reporte` | Resumen general | — | 200 | 404 si no hay contenidos |

Además: un método que la ruta no acepta responde **405** (con cabecera `Allow`), una ruta inexistente **404**, y un error inesperado del servidor **500**. Todos los errores llegan como `{"error": "mensaje"}`.

Respuesta real de `POST /libros` (verificada con `curl`):

```json
{"id":5,"tipo":"Audiolibro","titulo":"Rayuela","autor":"Julio Cortázar","total":300,"actual":0,"unidad":"minutos","progreso":0,"terminado":false,"narrador":"Ana"}
```

## Estructura del proyecto

```
gestor-ebooks/
├── go.mod                 module gestor-ebooks · go 1.21
├── main.go                arranca el servidor y carga 4 ejemplos (closure)
├── modelo/                entidades: interfaz Contenido, Libro, Audiolibro (incrusta Libro), errores
├── biblioteca/            Biblioteca (Mutex, map id→contenido, slice de orden), Ficha, Estadisticas
├── api/                   los 9 servicios, structs JSON, traducción de errores a códigos HTTP
└── docs/                  diagrama de clases (texto Mermaid .mmd e imagen .png)
```

El informe técnico (descripción, justificación, diagrama, pruebas y resultados) se entrega aparte, en la plataforma, junto con el enlace de este repositorio.

El paquete `consola` del Autónomo 2 se eliminó: el programa ahora es **solo un servidor web**, como el ejemplo de la pollería.

## Diagrama de clases

Imagen: [`docs/diagrama-clases.png`](docs/diagrama-clases.png) · texto: [`docs/diagrama-clases.mmd`](docs/diagrama-clases.mmd)

```mermaid
classDiagram
    direction LR
    class Contenido["modelo.Contenido"] {
        <<interface>>
        +Titulo() string
        +Autor() string
        +Total() int
        +Actual() int
        +Tipo() string
        +Unidad() string
        +Progreso() float64
        +Terminado() bool
        +Detalle() string
        +SetActual(actual int) error
        +MarcarTerminado()
    }
    class Libro["modelo.Libro"] {
        -titulo string
        -autor string
        -total int
        -actual int
        +NewLibro(titulo, autor string, paginas int) *Libro, error
        +Titulo() string
        +Autor() string
        +Total() int
        +Actual() int
        +Tipo() string
        +Unidad() string
        +Progreso() float64
        +Terminado() bool
        +Detalle() string
        +SetTitulo(titulo string) error
        +SetAutor(autor string) error
        +SetTotal(total int) error
        +SetActual(actual int) error
        +MarcarTerminado()
    }
    class Audiolibro["modelo.Audiolibro"] {
        +Libro
        -narrador string
        +NewAudiolibro(titulo, autor string, minutos int, narrador string) *Audiolibro, error
        +Narrador() string
        +SetNarrador(narrador string) error
        +Tipo() string
        +Unidad() string
        +Detalle() string
    }
    class Biblioteca["biblioteca.Biblioteca"] {
        -mu sync.Mutex
        -items map[int]Contenido
        -orden []int
        -siguiente int
        +NewBiblioteca() *Biblioteca
        +Agregar(c Contenido) Ficha, error
        +Obtener(id int) Ficha, error
        +Listar() []Ficha
        +Buscar(texto string) []Ficha
        +Editar(id int, d Datos) Ficha, error
        +ActualizarAvance(id int, actual int) Ficha, error
        +MarcarTerminado(id int) Ficha, error
        +Eliminar(id int) error
        +Cantidad() int
        +Estadisticas() *Estadisticas, error
        -buscar(id int) Contenido, error
        -hayDuplicado(titulo, autor string, excluirID int) bool
    }
    class Ficha["biblioteca.Ficha"] {
        +ID int
        +Tipo string
        +Titulo string
        +Autor string
        +Total int
        +Actual int
        +Unidad string
        +Progreso float64
        +Terminado bool
        +Narrador string
    }
    class Datos["biblioteca.Datos"] {
        +Titulo string
        +Autor string
        +Total int
        +Narrador string
    }
    class Estadisticas["biblioteca.Estadisticas"] {
        -total int
        -terminados int
        -promedioPaginas float64
        -masLargo *Ficha
        -porTipo map[string]int
        +NewEstadisticas(total, terminados int, promedioPaginas float64, masLargo *Ficha, porTipo map[string]int) *Estadisticas
        +Total() int
        +Terminados() int
        +EnProceso() int
        +PromedioPaginas() float64
        +MasLargo() *Ficha
        +CantidadDeTipo(tipo string) int, bool
    }
    class API["api.API"] {
        -biblio *Biblioteca
        +NewAPI(b *Biblioteca) *API
        +Rutas() *http.ServeMux
        -coleccion(w, r)
        -elemento(w, r)
        -crear(w, r)
        -buscar(w, r)
        -ver(w, id int)
        -editar(w, r, id int)
        -eliminar(w, id int)
        -actualizarAvance(w, r, id int)
        -marcarTerminado(w, id int)
        -reporte(w, r)
    }
    class LibroJSON["api.LibroJSON"] {
        +ID int
        +Tipo string
        +Titulo string
        +Autor string
        +Total int
        +Actual int
        +Unidad string
        +Progreso float64
        +Terminado bool
        +Narrador string
    }
    class ReporteJSON["api.ReporteJSON"] {
        +Total int
        +Terminados int
        +EnProceso int
        +Libros int
        +Audiolibros int
        +PromedioPaginas float64
        +MasLargo *LibroJSON
    }
    class ErrorJSON["api.ErrorJSON"] {
        +Error string
    }
    class nuevoLibroJSON["api.nuevoLibroJSON"] {
        +Tipo string
        +Titulo string
        +Autor string
        +Total int
        +Narrador string
    }
    class edicionJSON["api.edicionJSON"] {
        +Titulo string
        +Autor string
        +Total int
        +Narrador string
    }
    class avanceJSON["api.avanceJSON"] {
        +Actual *int
    }

    Libro ..|> Contenido
    Audiolibro ..|> Contenido
    Audiolibro *-- Libro : incrusta
    Biblioteca o-- "0..*" Contenido : items
    Biblioteca ..> Ficha : devuelve copias
    Biblioteca ..> Datos : recibe
    Biblioteca ..> Estadisticas : calcula
    Estadisticas --> "0..1" Ficha : masLargo
    API --> Biblioteca : biblio
    API ..> nuevoLibroJSON : lee
    API ..> edicionJSON : lee
    API ..> avanceJSON : lee
    API ..> LibroJSON : responde
    API ..> ReporteJSON : responde
    API ..> ErrorJSON : responde
    ReporteJSON --> "0..1" LibroJSON : masLargo
```

## Decisiones y por qué

- **ID numérico estable para cada libro.** Hoy los libros se identifican por su posición en la lista: si borras el libro 2, el 3 pasa a ser el 2, y en una web con varias solicitudes a la vez alguien podría editar o borrar el libro equivocado. Un ID numérico que se asigna al crear el libro y nunca cambia evita eso.
- **Map + slice en la Biblioteca.** `map[int]Contenido` encuentra un libro por ID con «coma ok» sin recorrer la lista (es lo que pide `GET /libros/7`); el `[]int orden` conserva el orden de creación, que el map no garantiza. El contador `siguiente` solo sube, así un ID borrado nunca se reutiliza.
- **Solo servidor web, sin menú de consola**, como el ejemplo de la pollería: una sola forma de usar el sistema, que es la que se evalúa.
- **Concurrencia en la Biblioteca, no en los handlers.** `net/http` atiende cada solicitud en su propia goroutine. La Biblioteca tiene un `sync.Mutex` y **todos** sus métodos lo toman con `defer Unlock`, también los que solo leen. Devuelve copias (`Ficha`), nunca el `*Libro` interno, para que nadie lo lea sin el candado. Por eso sus métodos pasaron a receptor de **puntero**: copiar un struct con Mutex copiaría el candado (`go vet` lo detecta).
- **Comprobar y guardar dentro del mismo candado.** “¿Ya existe este libro?” y “guárdalo” ocurren sin soltar el Mutex; si no, dos solicitudes simultáneas pasarían la comprobación a la vez (ver *Errores encontrados*).
- **Interfaz `Contenido` intacta.** La Biblioteca y la API solo conocen la interfaz; `SetActual`, `Progreso` y `MarcarTerminado` funcionan igual para Libro y Audiolibro. El narrador se lee con una **aserción de tipo** y la edición usa un **switch de tipo**.
- **Editar “todo o nada”.** Se copia el struct (`copia := *v`), se aplican los setters a la copia y solo si todos aceptan se escribe el original (`*v = copia`).
- **Structs de transporte para el JSON.** Las entidades tienen campos privados, así que `json.Marshal(libro)` daría `{}`. `LibroJSON`, `ReporteJSON` y los de entrada, con etiquetas `json:"..."`, definen qué viaja. `avanceJSON` usa `*int` para distinguir “página 0” de “no enviaste el dato”.
- **Errores con nombre → códigos HTTP.** Cada paquete define sus errores y `api.codigoDeError` los traduce con `errors.Is`: 404 lo que no existe, 409 lo que choca con el estado actual (duplicado, ya terminado, total menor que lo leído), 400 los datos mal enviados y 500 lo inesperado. Para eso se separó `ErrTotalMenorQueAvance` de `ErrTotalInvalido`.
- **Rutas con `switch r.Method`.** Es la forma vista en la Semana 6; obliga a responder 405 a mano, lo que también se prueba.

## Cómo se integran las cuatro unidades

| Unidad / semanas | Dónde se ve |
|---|---|
| 1 · Sintaxis, funciones y paquetes (S1–S2) | `const` (`MaxTotal`, `direccion`), `switch` con varios valores por `case` (`api.crear`), `for` de tres componentes, punteros (`*int` en `avanceJSON`, `&f`, `*f`), múltiples retornos `(Ficha, error)`, paquetes `modelo`/`biblioteca`/`api`, visibilidad por mayúscula, closure `agregarLibro` en `main.go` |
| 2 · Colecciones, structs y métodos (S3–S4) | `map[int]Contenido` con «coma ok» y `delete`; slice `orden` con `append`, `copy` y `s[:n-1]`; `make` con capacidad; array de tamaño fijo `[3]` con los libros de ejemplo en `main.go`; structs con constructores `NewX`; receptores de valor (getters) y de puntero (setters, Biblioteca); `Audiolibro` incrusta `Libro` |
| 3 · Encapsulación, errores e interfaces (S5–S6) | Campos privados con getters sin `Get` y setters `SetX` que validan; errores centinela, `%w` y `errors.Is`; interfaz `Contenido` con dos implementaciones; `any` en `responder`/`leerJSON`; aserción `c.(*modelo.Audiolibro)` y `switch v := c.(type)`; handlers `net/http` y `encoding/json` con etiquetas |
| 4 · Concurrencia, web y pruebas (S7) | `sync.Mutex` + `defer Unlock` en todos los métodos de `Biblioteca`; 9 servicios REST (GET/POST/PUT/DELETE) con 200/201/204/400/404/405/409/500; pruebas unitarias, `httptest.NewRequest`/`NewRecorder`, escenarios de aceptación y concurrencia con goroutines, `sync.WaitGroup` y canales; `go test -race` limpio |

Cada archivo tiene comentarios `// Tema: ... (Semana N)` junto al código que aplica ese tema.

## Pruebas y resultados

`go test -race -count=1 -cover ./...` pasa (Go 1.24.7, 13 de diciembre de 2026):

```
ok   gestor-ebooks/api         coverage: 92.3% of statements
ok   gestor-ebooks/biblioteca  coverage: 83.2% of statements
ok   gestor-ebooks/modelo      coverage: 83.9% of statements
```

| Tipo | Prueba | Qué comprueba |
|---|---|---|
| Unitaria | `modelo/TestNewLibroValida` | Tabla de 5 casos: título o autor vacío, total 0 o mayor que 5000 |
| Unitaria | `modelo/TestAvanceYProgreso` | 48 de 96 = 50 %; avance inválido no cambia el libro; terminado = 100 % |
| Unitaria | `modelo/TestTotalMenorQueAvance` | Bajar el total por debajo de lo leído da `ErrTotalMenorQueAvance` y no cambia nada |
| Unitaria | `modelo/TestPolimorfismoContenido` | Un `[]Contenido` con Libro y Audiolibro: cada uno con su unidad |
| Unitaria | `biblioteca/TestIDEstableAlEliminar` | Se borra el 2: el 3 sigue siendo el 3 y el siguiente nuevo es el 4 |
| Unitaria | `biblioteca/TestDuplicadoYTerminado` | Duplicado sin importar mayúsculas; terminar dos veces; agregar `nil` |
| Unitaria | `biblioteca/TestEditarTodoONada` | Edición inválida no cambia nada; un Libro no acepta narrador; edición de audiolibro |
| Unitaria | `biblioteca/TestEstadisticas` | Biblioteca vacía; promedio y más largo solo con libros en páginas |
| Servicios | `api/TestServicios` | 34 solicitudes en orden con su código esperado: 200, 201, 204, 400, 404, 405 y 409 |
| Servicios | `api/TestRespuestaJSON` | `Content-Type: application/json` y etiquetas (`"titulo"`) en la respuesta |
| Servicios | `api/TestErrorInesperadoEs500` | Un error no previsto responde 500 |
| Servicios | `api/TestServidorReal` | Punta a punta con `httptest.NewServer`: `http.Post` crea un libro (201) y `http.Get` lo lista (200) |
| Aceptación | `api/TestAceptacionLeerUnLibro` | Registrar, consultar, leer hasta la mitad, terminar y ver el reporte |
| Aceptación | `api/TestAceptacionBorrarNoCambiaIDs` | Registrar 3, borrar el 2, el 3 sigue siendo el mismo y se edita el correcto |
| Aceptación | `api/TestAceptacionAudiolibro` | Audiolibro en minutos: buscar, avanzar a 50 %, reporte lo separa de los libros |
| Concurrencia | `biblioteca/TestAgregarYListarConcurrente` | 100 goroutines agregan mientras 100 leen: 100 IDs distintos |
| Concurrencia | `api/TestCienLibrosSimultaneos` | 100 `POST` simultáneos: 100 respuestas 201 con IDs del 1 al 100, sin repetir |
| Concurrencia | `api/TestMismoLibroSimultaneo` | 50 `POST` del mismo libro a la vez: exactamente 1 → 201 y 49 → 409 |
| Concurrencia | `api/TestAvanceYLecturaSimultaneos` | 50 `PUT avance` y 50 `GET` a la vez sobre el mismo libro: ninguno falla |

### Errores encontrados y cómo se corrigieron

Todos se reprodujeron de verdad quitando o cambiando la corrección y volviendo a ejecutar las pruebas:

1. **Sin el Mutex en `Biblioteca.Agregar`**, `TestCienLibrosSimultaneos` detuvo el programa en 3 de 3 ejecuciones con `fatal error: concurrent map read and map write`; con `-race` aparecieron 13 avisos `WARNING: DATA RACE`. **Corrección:** `b.mu.Lock()` + `defer b.mu.Unlock()` en todos los métodos.
2. **Comprobar el duplicado con un candado y guardar con otro** (soltando el Mutex entre medio) parecía correcto, pero `TestMismoLibroSimultaneo` falló 1 vez en 200 ejecuciones con `2 creados y 48 conflictos; quiero 1 y 49`: dos solicitudes pasaron la comprobación al mismo tiempo. **Corrección:** comprobar y guardar dentro del mismo `Lock`.
3. **Receptor de valor con un Mutex dentro.** Los métodos de lectura del Autónomo 2 (`Cantidad`, `Obtener`…) eran de valor; con el Mutex, `go vet` avisó `Cantidad passes lock by value: ... contains sync.Mutex` (cada llamada copiaría el candado y no protegería nada). **Corrección:** todos los métodos de `Biblioteca` con receptor de puntero.
4. **La goroutine leía la variable del `for`.** Con `go 1.21`, la primera versión de la prueba usaba `i` dentro de `go func() { ... }()`: todas las goroutines compartían la misma `i`, se registraron solo 13 libros en vez de 100 (los demás chocaron como duplicados) y `-race` mostró `DATA RACE`. **Corrección:** pasar el número como parámetro, `go func(n int) { ... }(i)`, para que cada goroutine tenga su propia copia.
5. **`Estadisticas` guardaba el contenido original** (`masLargo modelo.Contenido`): quien leyera el reporte podía tocar el libro fuera del candado. **Corrección:** guarda una copia `*Ficha` (nil si no hay libros en páginas).
6. **Bajar el total de páginas** respondía igual que un dato mal escrito (400), aunque el problema era el estado del libro. **Corrección:** error propio `ErrTotalMenorQueAvance` → 409.

### Limitaciones

- Los datos viven en memoria: se pierden al cerrar el servidor (no hay base de datos ni archivos).
- Un solo Mutex para toda la biblioteca: suficiente para un lector o una clase, pero con mucho tráfico las lecturas esperarían a las escrituras (se podría separar lectura de escritura).
- No hay usuarios ni autenticación: cualquiera que llegue al puerto puede borrar libros.
- La búsqueda es por texto exacto dentro del título (sin tildes ni errores de escritura).
- El ID solo sube: después de muchos borrados quedan huecos (1, 3, 4…). Es a propósito, para que un ID nunca señale a otro libro.
- En Windows, `go test -race` necesita un compilador de C (gcc, por ejemplo con MSYS2). Las pruebas de concurrencia pasan también sin `-race`; el resultado limpio con `-race` de arriba se obtuvo en Linux.

## Para el video

El video se entrega en la plataforma junto con el informe. Tiene tres partes: presentación (introducción, por qué estas funcionalidades, decisiones técnicas, conclusión con pros y contras), demostración de los 9 servicios con `curl` incluidos errores 400/404/409, y concurrencia en vivo (10 `POST` iguales y 20 distintos en paralelo con `curl`, y `go test -race -v -run Simultaneo ./api`). Al final se comenta el `Lock` de `Biblioteca.Agregar`, se ejecuta otra vez `TestCienLibrosSimultaneos` y se muestra cómo Go detiene el programa con `fatal error: concurrent map writes`; luego se restaura el candado.
