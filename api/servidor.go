package api

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"highlights/usuarios"
)

// Handler arma el enrutador con todos los servicios web del sistema.
// Usa los patrones de http.ServeMux de Go 1.22+: "MÉTODO /ruta/{parametro}".
//
// Las operaciones que CAMBIAN datos pasan por conPermiso(modulo, …), que exige
// la cabecera X-Usuario (cédula) y revisa los permisos del rol con el
// Directorio del AA2. Las consultas (GET) son libres.
func (s *Sistema) Handler() http.Handler {
	mux := http.NewServeMux()

	// Salud del servicio
	mux.HandleFunc("GET /api/estado", s.estado)

	// 1. Inventario
	mux.HandleFunc("GET /api/productos", s.listarProductos)
	mux.HandleFunc("GET /api/productos/{codigo}", s.obtenerProducto)
	mux.Handle("POST /api/productos", s.conPermiso("inventario", s.crearProducto))
	mux.Handle("PUT /api/productos/{codigo}", s.conPermiso("inventario", s.actualizarProducto))

	// 2. Clientes
	mux.HandleFunc("GET /api/clientes", s.listarClientes)
	mux.HandleFunc("GET /api/clientes/{ruc}", s.obtenerCliente)
	mux.Handle("POST /api/clientes", s.conPermiso("clientes", s.crearCliente))

	// 3. Usuarios
	mux.HandleFunc("GET /api/usuarios", s.listarUsuarios)
	mux.Handle("POST /api/usuarios", s.conPermiso("usuarios", s.crearUsuario))
	mux.Handle("DELETE /api/usuarios/{cedula}", s.conPermiso("usuarios", s.desactivarUsuario))

	// 4. Proformas
	mux.HandleFunc("GET /api/proformas", s.listarProformas)
	mux.HandleFunc("GET /api/proformas/{numero}", s.obtenerProforma)
	mux.Handle("POST /api/proformas", s.conPermiso("proformas", s.crearProforma))
	mux.Handle("POST /api/proformas/{numero}/items", s.conPermiso("proformas", s.agregarItem))
	mux.Handle("POST /api/proformas/{numero}/aprobar", s.conPermiso("proformas", s.aprobarProforma))

	// 5. Entregas a obra
	mux.HandleFunc("GET /api/proformas/{numero}/entregas", s.listarEntregas)
	mux.Handle("POST /api/proformas/{numero}/entregas", s.conPermiso("entregas", s.registrarEntrega))

	// 6. Devoluciones
	mux.HandleFunc("GET /api/proformas/{numero}/devoluciones", s.listarDevoluciones)
	mux.Handle("POST /api/proformas/{numero}/devoluciones", s.conPermiso("devoluciones", s.registrarDevolucion))

	// 7. Liquidación
	mux.HandleFunc("GET /api/proformas/{numero}/liquidacion", s.obtenerLiquidacion)
	mux.Handle("POST /api/proformas/{numero}/liquidacion", s.conPermiso("liquidacion", s.liquidar))

	// 8. Reportes
	mux.HandleFunc("GET /api/proformas/{numero}/historial", s.historial)
	mux.HandleFunc("GET /api/reportes/stock-bajo", s.stockBajo)

	return s.conRegistro(mux)
}

// conRegistro es un middleware: envuelve a TODOS los servicios para contar
// las solicitudes (con sync/atomic) y escribir una línea de log por cada una.
func (s *Sistema) conRegistro(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		s.solicitudes.Add(1)
		grabador := &grabadorEstado{ResponseWriter: w, codigo: http.StatusOK}
		siguiente.ServeHTTP(grabador, r)
		log.Printf("%-6s %-42s %d  %v", r.Method, r.URL.RequestURI(), grabador.codigo, time.Since(inicio).Round(time.Microsecond))
	})
}

// grabadorEstado recuerda el código HTTP que escribió el handler, para el log.
// Incrusta (embedding) http.ResponseWriter, así hereda todos sus métodos y
// solo redefine WriteHeader.
type grabadorEstado struct {
	http.ResponseWriter
	codigo int
}

func (g *grabadorEstado) WriteHeader(codigo int) {
	g.codigo = codigo
	g.ResponseWriter.WriteHeader(codigo)
}

// conPermiso es un middleware de autorización: lee la cédula de la cabecera
// X-Usuario y usa Directorio.Autorizar (AA2) para ver si su rol puede usar
// el módulo. Si no, responde 401/403 y el handler nunca se ejecuta.
func (s *Sistema) conPermiso(modulo string, siguiente http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cedula := r.Header.Get("X-Usuario")
		if cedula == "" {
			responderError(w, ErrSinUsuario)
			return
		}
		s.mu.RLock()
		err := s.directorio.Autorizar(cedula, modulo)
		s.mu.RUnlock()
		if errors.Is(err, usuarios.ErrNoEncontrado) {
			// Un usuario que no existe tampoco tiene permiso: 403, no 404.
			err = fmt.Errorf("%w: la cédula %s no está registrada", usuarios.ErrSinPermiso, cedula)
		}
		if err != nil {
			responderError(w, err)
			return
		}
		siguiente(w, r)
	})
}

// Servidor crea un *http.Server con tiempos límite razonables, para que un
// cliente lento no deje goroutines colgadas para siempre.
func Servidor(direccion string, s *Sistema) *http.Server {
	return &http.Server{
		Addr:              direccion,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
