// Programa principal del Sistema de Gestión de Proyectos High Lights.
// main solo crea los objetos y los conecta; la lógica vive en los paquetes.
//
// Evaluación final: en vez de imprimir una demostración, main crea el Sistema
// (los mismos contenedores del AA2) y lo expone como servidor web.
//
//	go run .                 → escucha en http://localhost:9090
//	go run . -puerto 9000    → otro puerto
//	go run . -vacio          → arranca sin datos de demostración
//
// La demostración por consola del AA2 sigue disponible con: go run ./cmd/demo
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"highlights/api"
)

func main() {
	puerto := flag.String("puerto", "9090", "puerto HTTP")
	vacio := flag.Bool("vacio", false, "arrancar sin datos de demostración")
	flag.Parse()

	sistema := api.NewSistemaDemo()
	if *vacio {
		sistema = api.NewSistema()
	}
	srv := api.Servidor(":"+*puerto, sistema)
	fmt.Println("Sistema de Gestión High Lights")

	// ListenAndServe bloquea, así que corre en su propia goroutine. main se queda
	// esperando Ctrl+C para apagar el servidor de forma ordenada.
	go func() {
		log.Printf("High Lights API escuchando en http://localhost:%s/api/estado", *puerto)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	parar := make(chan os.Signal, 1) // canal: recibe la señal del sistema operativo
	signal.Notify(parar, os.Interrupt)
	<-parar

	// Apagado ordenado: deja terminar las solicitudes en curso (máx. 5 s).
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	log.Println("apagando el servidor…")
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("apagado forzado: %v", err)
	}
}
