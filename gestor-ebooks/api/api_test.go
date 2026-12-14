package api

// Pruebas de SERVICIOS (httptest), escenarios de ACEPTACIÓN y pruebas de
// CONCURRENCIA. Ejecutar con: go test -race -v ./api
//
// Tema: httptest.NewRequest + httptest.NewRecorder (Semana 7). Simulan una
// solicitud HTTP real y capturan la respuesta SIN abrir un puerto de red: se
// llama directamente a rutas.ServeHTTP, que es lo que hace el servidor.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"gestor-ebooks/biblioteca"
)

// nuevo crea un servicio con una biblioteca vacía (cada prueba parte de cero).
func nuevo() *http.ServeMux {
	return NewAPI(biblioteca.NewBiblioteca()).Rutas()
}

// pedir envía una solicitud y devuelve la respuesta grabada.
func pedir(rutas http.Handler, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	rutas.ServeHTTP(rec, httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo)))
	return rec
}

const (
	ficciones = `{"tipo": "libro", "titulo": "Ficciones", "autor": "Jorge Luis Borges", "total": 200}`
	hobbit    = `{"tipo": "audiolibro", "titulo": "El hobbit", "autor": "J. R. R. Tolkien", "total": 660, "narrador": "Ana"}`
)

// TestServicios: una fila por solicitud, en orden, sobre la MISMA biblioteca.
// Cubre los 9 servicios y los códigos 200, 201, 204, 400, 404, 405 y 409.
func TestServicios(t *testing.T) {
	casos := []struct {
		metodo, ruta, cuerpo string
		codigo               int
	}{
		{"GET", "/libros", "", 200},                                                                 // lista vacía: []
		{"GET", "/reporte", "", 404},                                                                // sin contenidos
		{"POST", "/libros", ficciones, 201},                                                         // ID 1
		{"POST", "/libros", hobbit, 201},                                                            // ID 2
		{"POST", "/libros", ficciones, 409},                                                         // duplicado
		{"POST", "/libros", `{"titulo": "", "autor": "X", "total": 10}`, 400},                       // sin título
		{"POST", "/libros", `{"titulo": "A", "autor": "X", "total": 0}`, 400},                       // total 0
		{"POST", "/libros", `{"tipo": "revista", "titulo": "A", "autor": "X", "total": 5}`, 400},    // tipo inválido
		{"POST", "/libros", `{"tipo": "audiolibro", "titulo": "A", "autor": "X", "total": 5}`, 400}, // sin narrador
		{"POST", "/libros", `hola`, 400},                                                            // no es JSON
		{"GET", "/libros", "", 200},
		{"GET", "/libros/1", "", 200},
		{"GET", "/libros/99", "", 404},
		{"GET", "/libros/abc", "", 400},
		{"GET", "/libros/0", "", 400},
		{"GET", "/libros/buscar?titulo=hob", "", 200},
		{"GET", "/libros/buscar", "", 400}, // falta ?titulo=
		{"PUT", "/libros/1/avance", `{"actual": 100}`, 200},
		{"PUT", "/libros/1/avance", `{"actual": 201}`, 400}, // más que el total
		{"PUT", "/libros/1/avance", `{}`, 400},              // falta "actual"
		{"PUT", "/libros/99/avance", `{"actual": 1}`, 404},
		{"PUT", "/libros/1", `{"titulo": "Ficciones", "autor": "Borges", "total": 50}`, 409},                   // menor que lo leído
		{"PUT", "/libros/1", `{"titulo": "El hobbit", "autor": "J. R. R. Tolkien", "total": 300}`, 409},        // duplicaría al 2
		{"PUT", "/libros/1", `{"titulo": "Ficciones", "autor": "Borges", "total": 250, "narrador": "X"}`, 400}, // libro sin narrador
		{"PUT", "/libros/1", `{"titulo": "Ficciones", "autor": "Borges", "total": 250}`, 200},
		{"PUT", "/libros/2/terminado", "", 200},
		{"PUT", "/libros/2/terminado", "", 409}, // ya estaba terminado
		{"GET", "/reporte", "", 200},
		{"DELETE", "/libros/2", "", 204},
		{"DELETE", "/libros/2", "", 404}, // ya no existe
		{"PATCH", "/libros", "", 405},
		{"POST", "/libros/1", "", 405},
		{"GET", "/libros/1/avance", "", 405},
		{"GET", "/libros/1/otra", "", 404},
	}
	rutas := nuevo()
	for i := 0; i < len(casos); i++ {
		c := casos[i]
		rec := pedir(rutas, c.metodo, c.ruta, c.cuerpo)
		if rec.Code != c.codigo {
			t.Errorf("%s %s %s → %d; quiero %d. Cuerpo: %s", c.metodo, c.ruta, c.cuerpo, rec.Code, c.codigo, rec.Body)
		}
	}
}

// Las respuestas son JSON con las etiquetas esperadas (no {} vacío).
func TestRespuestaJSON(t *testing.T) {
	rutas := nuevo()
	rec := pedir(rutas, "POST", "/libros", hobbit)
	if tipo := rec.Header().Get("Content-Type"); tipo != "application/json" {
		t.Errorf("Content-Type %q; quiero application/json", tipo)
	}
	var l LibroJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &l); err != nil {
		t.Fatal(err)
	}
	if l.ID != 1 || l.Tipo != "Audiolibro" || l.Unidad != "minutos" || l.Narrador != "Ana" {
		t.Errorf("respuesta %+v; quiero id 1, Audiolibro, minutos, narrador Ana", l)
	}
	if !strings.Contains(rec.Body.String(), `"titulo":"El hobbit"`) {
		t.Errorf("el JSON no usa la etiqueta \"titulo\": %s", rec.Body)
	}
}

// Un error inesperado (que no es de datos ni de estado) responde 500.
func TestErrorInesperadoEs500(t *testing.T) {
	rec := httptest.NewRecorder()
	responderError(rec, errors.New("disco lleno"))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("error inesperado → %d; quiero 500", rec.Code)
	}
}

// Prueba de PUNTA A PUNTA con un servidor real y un cliente HTTP.
//
// Tema: httptest.NewServer (Semana 7). A diferencia de NewRecorder, aquí sí
// se abre un puerto de prueba y las solicitudes viajan por la red local con
// http.Post y http.Get, igual que las de curl en la demostración.
func TestServidorReal(t *testing.T) {
	srv := httptest.NewServer(nuevo())
	defer srv.Close() // apaga el servidor de prueba al terminar

	// 1. Crear un libro con POST.
	resp, err := http.Post(srv.URL+"/libros", "application/json", strings.NewReader(ficciones))
	if err != nil {
		t.Fatal(err)
	}
	var creado LibroJSON
	if err := json.NewDecoder(resp.Body).Decode(&creado); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || creado.ID != 1 {
		t.Fatalf("POST: %d, id %d; quiero 201 e id 1", resp.StatusCode, creado.ID)
	}

	// 2. Listar con GET y encontrar el libro creado.
	resp, err = http.Get(srv.URL + "/libros")
	if err != nil {
		t.Fatal(err)
	}
	var lista []LibroJSON
	if err := json.NewDecoder(resp.Body).Decode(&lista); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || len(lista) != 1 || lista[0].Titulo != "Ficciones" {
		t.Errorf("GET: %d y %+v; quiero 200 y solo Ficciones", resp.StatusCode, lista)
	}
}

// Escenario de ACEPTACIÓN 1, como lo haría un lector de principio a fin:
//  1. Registra "Ficciones" (200 páginas) y recibe el ID 1.
//  2. Lo consulta por su ID y ve 0 % de avance.
//  3. Lee hasta la página 100: progreso 50 %.
//  4. Lo marca como terminado: progreso 100 %.
//  5. El reporte muestra 1 total y 1 terminado.
func TestAceptacionLeerUnLibro(t *testing.T) {
	rutas := nuevo()
	var l LibroJSON

	rec := pedir(rutas, "POST", "/libros", ficciones)
	json.Unmarshal(rec.Body.Bytes(), &l)
	if rec.Code != 201 || l.ID != 1 {
		t.Fatalf("1. crear: %d, id %d; quiero 201 e id 1", rec.Code, l.ID)
	}

	rec = pedir(rutas, "GET", "/libros/1", "")
	json.Unmarshal(rec.Body.Bytes(), &l)
	if rec.Code != 200 || l.Titulo != "Ficciones" || l.Progreso != 0 {
		t.Fatalf("2. consultar: %d, %q, %.1f %%; quiero 200, Ficciones, 0 %%", rec.Code, l.Titulo, l.Progreso)
	}

	rec = pedir(rutas, "PUT", "/libros/1/avance", `{"actual": 100}`)
	json.Unmarshal(rec.Body.Bytes(), &l)
	if l.Progreso != 50 {
		t.Fatalf("3. avanzar: %.1f %%; quiero 50 %%", l.Progreso)
	}

	rec = pedir(rutas, "PUT", "/libros/1/terminado", "")
	json.Unmarshal(rec.Body.Bytes(), &l)
	if !l.Terminado || l.Progreso != 100 {
		t.Fatalf("4. terminar: terminado=%v, %.1f %%; quiero true y 100 %%", l.Terminado, l.Progreso)
	}

	var r ReporteJSON
	json.Unmarshal(pedir(rutas, "GET", "/reporte", "").Body.Bytes(), &r)
	if r.Total != 1 || r.Terminados != 1 || r.EnProceso != 0 {
		t.Fatalf("5. reporte: %+v; quiero 1 total y 1 terminado", r)
	}
}

// Escenario de ACEPTACIÓN 2 (la decisión del ID estable):
//  1. Registra tres libros: IDs 1, 2 y 3.
//  2. Borra el libro 2.
//  3. Pide el libro 3 y recibe el MISMO libro de antes (no se corrió al 2).
//  4. Edita el 3 y se edita el correcto.
func TestAceptacionBorrarNoCambiaIDs(t *testing.T) {
	rutas := nuevo()
	for i := 1; i <= 3; i++ {
		cuerpo := fmt.Sprintf(`{"titulo": "Libro %d", "autor": "Ana", "total": 100}`, i)
		pedir(rutas, "POST", "/libros", cuerpo)
	}
	if rec := pedir(rutas, "DELETE", "/libros/2", ""); rec.Code != 204 {
		t.Fatalf("2. borrar: %d; quiero 204", rec.Code)
	}

	var l LibroJSON
	json.Unmarshal(pedir(rutas, "GET", "/libros/3", "").Body.Bytes(), &l)
	if l.Titulo != "Libro 3" {
		t.Fatalf("3. el ID 3 ahora es %q; quiero \"Libro 3\"", l.Titulo)
	}

	pedir(rutas, "PUT", "/libros/3", `{"titulo": "Libro 3 (2.ª ed.)", "autor": "Ana", "total": 120}`)
	var lista []LibroJSON
	json.Unmarshal(pedir(rutas, "GET", "/libros", "").Body.Bytes(), &lista)
	if len(lista) != 2 || lista[0].Titulo != "Libro 1" || lista[1].Titulo != "Libro 3 (2.ª ed.)" {
		t.Fatalf("4. lista %+v; quiero Libro 1 intacto y Libro 3 editado", lista)
	}
}

// Escenario de ACEPTACIÓN 3: un audiolibro se mide en minutos.
//  1. Registra "El hobbit" (660 minutos, narra Ana).
//  2. Lo busca por "hob" y lo encuentra.
//  3. Avanza al minuto 330: 50 %.
//  4. El reporte lo cuenta como audiolibro y no entra en el promedio de páginas.
func TestAceptacionAudiolibro(t *testing.T) {
	rutas := nuevo()
	pedir(rutas, "POST", "/libros", hobbit)
	pedir(rutas, "POST", "/libros", ficciones)

	var lista []LibroJSON
	json.Unmarshal(pedir(rutas, "GET", "/libros/buscar?titulo=HOB", "").Body.Bytes(), &lista)
	if len(lista) != 1 || lista[0].Narrador != "Ana" {
		t.Fatalf("2. buscar: %+v; quiero solo El hobbit, narrado por Ana", lista)
	}

	var l LibroJSON
	json.Unmarshal(pedir(rutas, "PUT", "/libros/1/avance", `{"actual": 330}`).Body.Bytes(), &l)
	if l.Progreso != 50 || l.Unidad != "minutos" {
		t.Fatalf("3. avance: %.1f %% en %s; quiero 50 %% en minutos", l.Progreso, l.Unidad)
	}

	var r ReporteJSON
	json.Unmarshal(pedir(rutas, "GET", "/reporte", "").Body.Bytes(), &r)
	if r.Audiolibros != 1 || r.Libros != 1 || r.PromedioPaginas != 200 {
		t.Fatalf("4. reporte: %+v; quiero 1 audiolibro, 1 libro, promedio 200", r)
	}
}

// CONCURRENCIA 1: 100 lectores registran un libro distinto al mismo tiempo,
// cada uno en su goroutine (como en el servidor real). Todos deben recibir
// 201 y un ID distinto, del 1 al 100, sin repetir ni perder ninguno.
func TestCienLibrosSimultaneos(t *testing.T) {
	rutas := nuevo()
	var wg sync.WaitGroup
	// Tema: canal con búfer (Semana 7). Cada goroutine envía su ID; el búfer
	// de 100 permite enviar sin esperar a que alguien reciba.
	ids := make(chan int, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			cuerpo := fmt.Sprintf(`{"titulo": "Libro %d", "autor": "Lector %d", "total": 100}`, n, n)
			rec := pedir(rutas, "POST", "/libros", cuerpo)
			var l LibroJSON
			json.Unmarshal(rec.Body.Bytes(), &l)
			if rec.Code != http.StatusCreated {
				l.ID = -1 // marca de error; se revisa abajo
			}
			ids <- l.ID
		}(i)
	}
	wg.Wait()
	close(ids)

	vistos := make(map[int]int)
	for {
		id, abierto := <-ids // «coma ok» también sirve para saber si el canal se cerró
		if !abierto {
			break
		}
		vistos[id]++
	}
	for id := 1; id <= 100; id++ {
		if vistos[id] != 1 {
			t.Errorf("el ID %d se entregó %d veces; quiero 1", id, vistos[id])
		}
	}
	var lista []LibroJSON
	json.Unmarshal(pedir(rutas, "GET", "/libros", "").Body.Bytes(), &lista)
	if len(vistos) != 100 || len(lista) != 100 {
		t.Errorf("%d IDs distintos y %d libros guardados; quiero 100 y 100", len(vistos), len(lista))
	}
}

// CONCURRENCIA 2: 50 solicitudes intentan registrar EL MISMO libro a la vez.
// Solo una debe ganar (201) y las otras 49 deben recibir 409. Si el Mutex no
// protegiera "buscar duplicado + guardar" juntos, varias pasarían a la vez.
func TestMismoLibroSimultaneo(t *testing.T) {
	rutas := nuevo()
	var wg sync.WaitGroup
	codigos := make(chan int, 50)

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codigos <- pedir(rutas, "POST", "/libros", ficciones).Code
		}()
	}
	wg.Wait()
	close(codigos)

	creados, conflictos := 0, 0
	for {
		c, abierto := <-codigos
		if !abierto {
			break
		}
		switch c {
		case http.StatusCreated:
			creados++
		case http.StatusConflict:
			conflictos++
		}
	}
	if creados != 1 || conflictos != 49 {
		t.Errorf("%d creados y %d conflictos; quiero 1 y 49", creados, conflictos)
	}
}

// CONCURRENCIA 3: mientras 50 goroutines actualizan el avance del mismo
// libro, otras 50 lo leen. Ninguna respuesta debe fallar y el avance final
// debe ser uno de los valores enviados (nunca un dato mezclado).
func TestAvanceYLecturaSimultaneos(t *testing.T) {
	rutas := nuevo()
	pedir(rutas, "POST", "/libros", ficciones)
	var wg sync.WaitGroup
	errores := make(chan string, 100)

	for i := 1; i <= 50; i++ {
		wg.Add(2)
		go func(pagina int) {
			defer wg.Done()
			rec := pedir(rutas, "PUT", "/libros/1/avance", fmt.Sprintf(`{"actual": %d}`, pagina))
			if rec.Code != 200 {
				errores <- fmt.Sprintf("PUT avance %d → %d", pagina, rec.Code)
			}
		}(i)
		go func() {
			defer wg.Done()
			if rec := pedir(rutas, "GET", "/libros/1", ""); rec.Code != 200 {
				errores <- fmt.Sprintf("GET → %d", rec.Code)
			}
		}()
	}
	wg.Wait()
	close(errores)

	for {
		e, abierto := <-errores
		if !abierto {
			break
		}
		t.Error(e)
	}
	var l LibroJSON
	json.Unmarshal(pedir(rutas, "GET", "/libros/1", "").Body.Bytes(), &l)
	if l.Actual < 1 || l.Actual > 50 {
		t.Errorf("avance final %d; quiero uno de los enviados (1 a 50)", l.Actual)
	}
}
