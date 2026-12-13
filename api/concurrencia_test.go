package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Pruebas de CONCURRENCIA. Se ejecutan con el detector de carreras:
//
//	go test -race ./api
//
// Usan un servidor HTTP real (httptest.NewServer) para que cada solicitud
// llegue por la red y net/http la atienda en su propia goroutine, igual que
// en producción.

// 100 bodegueros intentan despachar 1 driver a la vez, pero solo hay 15.
// Exactamente 15 deben lograrlo, 85 deben recibir 422 y el stock debe quedar
// en 0 (nunca negativo). Sin el candado, varias goroutines leen "hay 1" al
// mismo tiempo y el stock termina negativo o se emiten guías de más.
func TestConcurrencia_EntregasSimultaneasNoSobregiranStock(t *testing.T) {
	s := NewSistemaDemo()
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()

	// Proforma con 100 drivers cotizados (en bodega solo hay 15).
	h := s.Handler()
	pedir(t, h, "POST", "/api/proformas", admin, `{"ruc":"1790012345001","proyecto":"Carga"}`, nil)
	pedir(t, h, "POST", "/api/proformas/PF-0001/items", admin, `{"codigo":"DR-60","unidades":100}`, nil)
	pedir(t, h, "POST", "/api/proformas/PF-0001/aprobar", admin, "", nil)

	const n = 100
	var wg sync.WaitGroup
	codigos := make(chan int, n) // canal con búfer: cada goroutine deja su resultado
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req, _ := http.NewRequest("POST", srv.URL+"/api/proformas/PF-0001/entregas",
				strings.NewReader(`{"codigo":"DR-60","unidades":1,"responsable":"Bodega"}`))
			req.Header.Set("X-Usuario", CedulaBodega)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			resp.Body.Close()
			codigos <- resp.StatusCode
		}()
	}
	wg.Wait()
	close(codigos)

	conteo := map[int]int{}
	for c := range codigos {
		conteo[c]++
	}
	if conteo[201] != 15 || conteo[422] != 85 {
		t.Fatalf("respuestas = %v, se esperaban 15×201 y 85×422", conteo)
	}
	var p ProductoJSON
	pedir(t, h, "GET", "/api/productos/DR-60", "", "", &p)
	var guias []GuiaJSON
	pedir(t, h, "GET", "/api/proformas/PF-0001/entregas", "", "", &guias)
	if p.Stock != 0 || len(guias) != 15 {
		t.Fatalf("stock final %d (esperado 0), guías %d (esperado 15)", p.Stock, len(guias))
	}
	// Los números de guía deben ser únicos y correlativos: GR-0001 … GR-0015.
	vistos := map[string]bool{}
	for _, g := range guias {
		vistos[g.Numero] = true
	}
	for i := 1; i <= 15; i++ {
		if !vistos[fmt.Sprintf("GR-%04d", i)] {
			t.Errorf("falta la guía GR-%04d (numeración con huecos o duplicada)", i)
		}
	}
}

// 50 vendedores crean proformas al mismo tiempo: no se deben repetir números.
func TestConcurrencia_NumeracionDeProformasSinDuplicados(t *testing.T) {
	s := NewSistemaDemo()
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()

	const n = 50
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cuerpo := fmt.Sprintf(`{"ruc":"1790012345001","proyecto":"Obra %d"}`, i)
			req, _ := http.NewRequest("POST", srv.URL+"/api/proformas", strings.NewReader(cuerpo))
			req.Header.Set("X-Usuario", admin)
			if resp, err := http.DefaultClient.Do(req); err == nil {
				resp.Body.Close()
			}
		}(i)
	}
	wg.Wait()

	var lista []ProformaJSON
	pedir(t, s.Handler(), "GET", "/api/proformas", "", "", &lista)
	if len(lista) != n {
		t.Fatalf("hay %d proformas, se esperaban %d", len(lista), n)
	}
	if lista[n-1].Numero != fmt.Sprintf("PF-%04d", n) {
		t.Errorf("última proforma %s, se esperaba PF-%04d", lista[n-1].Numero, n)
	}
}

// Lecturas y escrituras mezcladas: mientras unos cambian el precio, otros
// leen el producto y el listado. Con -race, cualquier acceso sin protección
// se reporta como DATA RACE y la prueba falla.
func TestConcurrencia_LecturasYEscriturasMezcladas(t *testing.T) {
	s := NewSistemaDemo()
	h := s.Handler()
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(3)
		go func(i int) {
			defer wg.Done()
			pedir(t, h, "PUT", "/api/productos/DL-12W", admin, fmt.Sprintf(`{"precio":%d}`, 10+i), nil)
		}(i)
		go func() {
			defer wg.Done()
			var p ProductoJSON
			pedir(t, h, "GET", "/api/productos/DL-12W", "", "", &p)
			if p.Precio < 10 || p.Precio > 50 && p.Precio != 18.5 {
				t.Errorf("precio leído a medias: %v", p.Precio)
			}
		}()
		go func() {
			defer wg.Done()
			pedir(t, h, "GET", "/api/productos", "", "", nil)
		}()
	}
	wg.Wait()
	if got := s.solicitudes.Load(); got != 120 {
		t.Errorf("contador atómico = %d, se esperaban 120 solicitudes", got)
	}
}
