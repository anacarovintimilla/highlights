// Programa de carga para demostrar la concurrencia del servidor en el video.
//
// Con el servidor corriendo (go run .), en OTRA terminal:
//
//	go run ./cmd/carga            → 100 entregas + 100 consultas simultáneas
//	go run ./cmd/carga -n 300
//
// Crea una proforma con N drivers DR-60 (en bodega solo hay 15), la aprueba y
// lanza N goroutines que piden 1 driver cada una AL MISMO TIEMPO, mientras otras
// N consultan el inventario. Resultado correcto: exactamente 15 entregas
// aceptadas, el resto rechazadas con 422, stock final 0 y guías GR-0001…GR-0015
// sin duplicados.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

const admin = "1799999999"
const bodega = "1712345678"

var url = flag.String("url", "http://localhost:9090", "dirección del servidor")

func main() {
	n := flag.Int("n", 100, "número de solicitudes simultáneas de cada tipo")
	flag.Parse()

	// Windows rechaza conexiones nuevas cuando llegan cientos a la vez
	// ("actively refused"). Se limita el cliente a 64 conexiones, que se
	// reutilizan: las solicitudes siguen llegando al servidor en paralelo.
	t := http.DefaultTransport.(*http.Transport)
	t.MaxConnsPerHost = 64
	t.MaxIdleConnsPerHost = 64

	fmt.Println("Preparando proforma de prueba…")
	var pf struct {
		Numero string `json:"numero"`
	}
	enviar("POST", "/api/proformas", admin, `{"ruc":"1790012345001","proyecto":"Prueba de carga"}`, &pf)
	enviar("POST", "/api/proformas/"+pf.Numero+"/items", admin, fmt.Sprintf(`{"codigo":"DR-60","unidades":%d}`, *n), nil)
	enviar("POST", "/api/proformas/"+pf.Numero+"/aprobar", admin, "", nil)

	var antes struct {
		Stock int `json:"stock"`
	}
	enviar("GET", "/api/productos/DR-60", "", "", &antes)
	fmt.Printf("%s aprobada: %d drivers DR-60 cotizados, stock en bodega: %d\n\n", pf.Numero, *n, antes.Stock)

	fmt.Printf("Lanzando %d entregas y %d consultas AL MISMO TIEMPO…\n", *n, *n)
	type resultado struct {
		tipo   string
		codigo int
	}
	resultados := make(chan resultado, 2**n)
	var wg sync.WaitGroup
	salida := make(chan struct{}) // todas las goroutines esperan esta señal para arrancar juntas
	inicio := time.Now()

	for i := 0; i < *n; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-salida
			c := enviarSinDetener("POST", "/api/proformas/"+pf.Numero+"/entregas", bodega,
				`{"codigo":"DR-60","unidades":1,"responsable":"Bodega"}`)
			resultados <- resultado{"entrega", c}
		}()
		go func() {
			defer wg.Done()
			<-salida
			resultados <- resultado{"consulta", enviarSinDetener("GET", "/api/productos", "", "")}
		}()
	}
	close(salida) // ¡ya! cerrar el canal libera a todas las goroutines a la vez
	wg.Wait()
	close(resultados)
	duracion := time.Since(inicio)

	conteo := map[string]int{}
	for r := range resultados {
		if r.codigo == 0 {
			conteo[fmt.Sprintf("%-8s → sin conexión", r.tipo)]++
			continue
		}
		conteo[fmt.Sprintf("%-8s → %d %s", r.tipo, r.codigo, http.StatusText(r.codigo))]++
	}
	claves := make([]string, 0, len(conteo))
	for k := range conteo {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	for _, k := range claves {
		fmt.Printf("  %4d × %s\n", conteo[k], k)
	}

	var despues struct {
		Stock int `json:"stock"`
	}
	enviar("GET", "/api/productos/DR-60", "", "", &despues)
	var guias []struct {
		Numero string `json:"numero"`
	}
	enviar("GET", "/api/proformas/"+pf.Numero+"/entregas", "", "", &guias)
	unicas := map[string]bool{}
	for _, g := range guias {
		unicas[g.Numero] = true
	}

	fmt.Printf("\n%d solicitudes en %v\n", 2**n, duracion.Round(time.Millisecond))
	fmt.Printf("Stock final DR-60: %d (nunca negativo)\n", despues.Stock)
	fmt.Printf("Guías emitidas: %d, números únicos: %d\n", len(guias), len(unicas))
	if despues.Stock >= 0 && len(guias) == len(unicas) && len(guias) == antes.Stock-despues.Stock {
		fmt.Println("RESULTADO: datos consistentes, sin corrupción")
	} else {
		fmt.Println("RESULTADO: ¡DATOS INCONSISTENTES!")
	}
}

// enviar hace una solicitud y, si destino no es nil, decodifica la respuesta.
func enviar(metodo, ruta, usuario, cuerpo string, destino any) int {
	req, err := http.NewRequest(metodo, *url+ruta, strings.NewReader(cuerpo))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if usuario != "" {
		req.Header.Set("X-Usuario", usuario)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("¿está corriendo el servidor? %v", err)
	}
	defer resp.Body.Close()
	if destino != nil {
		if err := json.NewDecoder(resp.Body).Decode(destino); err != nil {
			log.Fatalf("%s %s: %v", metodo, ruta, err)
		}
	} else {
		_, _ = io.Copy(io.Discard, resp.Body)
	}
	return resp.StatusCode
}

// enviarSinDetener se usa durante la carga: si una conexión falla, devuelve 0
// y el programa sigue, para mostrar al final cuántas fallaron.
func enviarSinDetener(metodo, ruta, usuario, cuerpo string) int {
	req, err := http.NewRequest(metodo, *url+ruta, strings.NewReader(cuerpo))
	if err != nil {
		return 0
	}
	req.Header.Set("Content-Type", "application/json")
	if usuario != "" {
		req.Header.Set("X-Usuario", usuario)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}
