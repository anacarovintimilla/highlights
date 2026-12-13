// Package api expone el Sistema de Gestión High Lights como servicios web
// que reciben y responden JSON (net/http + encoding/json).
//
// La lógica de negocio NO está aquí: sigue en los paquetes del AA2
// (inventario, clientes, proformas, entregas, devoluciones, liquidacion…).
// Este paquete solo traduce HTTP/JSON ⇄ objetos y protege el estado
// compartido para que varias solicitudes simultáneas no corrompan los datos.
package api

import (
	"log"
	"sync"
	"sync/atomic"

	"highlights/clientes"
	"highlights/devoluciones"
	"highlights/entregas"
	"highlights/inventario"
	"highlights/liquidacion"
	"highlights/proformas"
	"highlights/usuarios"
)

// Sistema reúne todos los contenedores del negocio en un solo objeto.
//
// Concurrencia: net/http atiende cada solicitud en su propia goroutine, y
// todas comparten estos maps y slices. Los paquetes del AA2 no son seguros
// para uso concurrente, así que el Sistema los protege con UN sync.RWMutex:
//
//   - Las consultas (GET) toman mu.RLock(): muchas pueden leer a la vez.
//   - Las operaciones que cambian datos toman mu.Lock(): solo una a la vez.
//
// Se eligió un solo candado (y no uno por contenedor) porque varias
// operaciones tocan varios contenedores juntos: una entrega lee la proforma,
// revisa lo ya despachado y descuenta stock de la bodega. Con un solo candado
// esa operación completa es atómica y no hay riesgo de interbloqueo (deadlock)
// por tomar candados en distinto orden.
type Sistema struct {
	mu sync.RWMutex

	directorio    *usuarios.Directorio
	bodega        *inventario.Bodega
	cartera       *clientes.Cartera
	registro      *proformas.Registro
	despacho      *entregas.Despacho
	recepcion     *devoluciones.Recepcion
	liquidaciones map[string]*liquidacion.Liquidacion // número de proforma → liquidación

	// solicitudes cuenta las peticiones atendidas. Usa sync/atomic porque se
	// incrementa desde muchas goroutines sin tomar el candado.
	solicitudes atomic.Int64
}

// NewSistema crea un sistema vacío. Despacho y Recepción comparten la misma
// bodega, igual que en el AA2.
func NewSistema() *Sistema {
	bodega := inventario.NewBodega()
	despacho := entregas.NewDespacho(bodega)
	return &Sistema{
		directorio:    usuarios.NewDirectorio(),
		bodega:        bodega,
		cartera:       clientes.NewCartera(),
		registro:      proformas.NewRegistro(),
		despacho:      despacho,
		recepcion:     devoluciones.NewRecepcion(bodega, despacho),
		liquidaciones: make(map[string]*liquidacion.Liquidacion),
	}
}

// NewSistemaDemo crea un sistema con los MISMOS datos base de la demostración
// del AA2 (cmd/demo): Ana (operaciones) y Rommel (bodega), los tres productos
// y Constructora Andina. Se agrega un administrador, porque en el AA2 nadie
// tenía permiso para crear usuarios, clientes ni proformas: main lo hacía
// directamente, y en la web toda operación pasa por Directorio.Autorizar.
func NewSistemaDemo() *Sistema {
	s := NewSistema()

	admin := debe(usuarios.NewUsuario(CedulaAdmin, "Administrador", usuarios.RolAdministrador))
	ana := debe(usuarios.NewUsuario(CedulaOperaciones, "Ana Caro", usuarios.RolOperaciones))
	rommel := debe(usuarios.NewUsuario(CedulaBodega, "Rommel", usuarios.RolBodega))
	revisar(s.directorio.Registrar(admin))
	revisar(s.directorio.Registrar(ana))
	revisar(s.directorio.Registrar(rommel))

	revisar(s.bodega.Registrar(debe(inventario.NewProducto("DL-12W", "Downlight LED 12W 3000K", 18.50, 200))))
	revisar(s.bodega.Registrar(debe(inventario.NewProducto("TL-40W", "Lineal LED 40W 4000K", 42.00, 80))))
	revisar(s.bodega.Registrar(debe(inventario.NewProducto("DR-60", "Driver 0-10V 60W", 35.00, 15))))

	andina := debe(clientes.NewCliente("1790012345001", "Constructora Andina S.A.", "facturas@andina.ec"))
	revisar(s.cartera.Registrar(andina))
	return s
}

// Cédulas de los usuarios de la demostración (se envían en la cabecera X-Usuario).
const (
	CedulaAdmin       = "1799999999" // administrador: todos los módulos
	CedulaOperaciones = "0102030405" // Ana Caro: entregas, devoluciones, liquidación, reportes
	CedulaBodega      = "1712345678" // Rommel: inventario, entregas, devoluciones
)

// debe es la misma función genérica de main en el AA2: si hubo error detiene
// el programa, si no, devuelve el valor. Solo se usa con los datos de la demo,
// que siempre deben ser válidos.
func debe[T any](valor T, err error) T {
	revisar(err)
	return valor
}

// revisar detiene el programa si una operación que debía funcionar falló.
func revisar(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
