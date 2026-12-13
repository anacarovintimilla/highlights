package api

import (
	"fmt"
	"net/http"
	"strconv"

	"highlights/clientes"
	"highlights/devoluciones"
	"highlights/inventario"
	"highlights/liquidacion"
	"highlights/proformas"
	"highlights/reportes"
	"highlights/usuarios"
)

// Todos los handlers siguen el mismo patrón:
//   1. Leer y validar la entrada (ruta, query o cuerpo JSON) SIN candado.
//   2. Tomar el candado: RLock para leer, Lock para escribir.
//   3. Llamar a los métodos del dominio (AA2) y convertir el resultado a DTO
//      mientras se tiene el candado (así nadie cambia el objeto a medio copiar).
//   4. Soltar el candado (defer) y responder JSON.

// ------------------------------------------------------------------ Estado

func (s *Sistema) estado(w http.ResponseWriter, r *http.Request) {
	responder(w, http.StatusOK, EstadoJSON{
		Servicio: "High Lights API", Estado: "ok", Solicitudes: s.solicitudes.Load(),
	})
}

// -------------------------------------------------------------- Inventario

// listarProductos atiende GET /api/productos.
func (s *Sistema) listarProductos(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	lista := make([]ProductoJSON, 0)
	for _, p := range s.bodega.Productos() {
		lista = append(lista, aProductoJSON(p))
	}
	responder(w, http.StatusOK, lista)
}

// obtenerProducto atiende GET /api/productos/{codigo}.
func (s *Sistema) obtenerProducto(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, err := s.bodega.Buscar(r.PathValue("codigo"))
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, aProductoJSON(p))
}

// crearProducto atiende POST /api/productos.
func (s *Sistema) crearProducto(w http.ResponseWriter, r *http.Request) {
	var in NuevoProducto
	if err := leerJSON(w, r, &in); err != nil {
		responderError(w, err)
		return
	}
	p, err := inventario.NewProducto(in.Codigo, in.Descripcion, in.Precio, in.Stock)
	if err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.bodega.Registrar(p); err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, aProductoJSON(p))
}

// actualizarProducto atiende PUT /api/productos/{codigo}: cambia descripción
// y/o precio, nunca el stock (igual que en el AA2, el stock no tiene setter).
func (s *Sistema) actualizarProducto(w http.ResponseWriter, r *http.Request) {
	var in CambioProducto
	if err := leerJSON(w, r, &in); err != nil {
		responderError(w, err)
		return
	}
	if in.Descripcion == nil && in.Precio == nil {
		responderError(w, fmt.Errorf("%w: envíe descripcion y/o precio", ErrJSONInvalido))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.bodega.Buscar(r.PathValue("codigo"))
	if err != nil {
		responderError(w, err)
		return
	}
	// Se valida TODO antes de cambiar algo: si el precio es inválido, tampoco
	// se cambia la descripción (la actualización es todo o nada).
	if in.Precio != nil && *in.Precio <= 0 {
		responderError(w, fmt.Errorf("%w: el precio debe ser > 0", inventario.ErrDatoInvalido))
		return
	}
	if in.Descripcion != nil {
		if err := p.SetDescripcion(*in.Descripcion); err != nil {
			responderError(w, err)
			return
		}
	}
	if in.Precio != nil {
		if err := p.SetPrecio(*in.Precio); err != nil {
			responderError(w, err)
			return
		}
	}
	responder(w, http.StatusOK, aProductoJSON(p))
}

// --------------------------------------------------------------- Clientes

// listarClientes atiende GET /api/clientes.
func (s *Sistema) listarClientes(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	lista := make([]ClienteJSON, 0)
	for _, c := range s.cartera.Listar() {
		lista = append(lista, aClienteJSON(c))
	}
	responder(w, http.StatusOK, lista)
}

// obtenerCliente atiende GET /api/clientes/{ruc}.
func (s *Sistema) obtenerCliente(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, err := s.cartera.Buscar(r.PathValue("ruc"))
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, aClienteJSON(c))
}

// crearCliente atiende POST /api/clientes.
func (s *Sistema) crearCliente(w http.ResponseWriter, r *http.Request) {
	var in NuevoCliente
	if err := leerJSON(w, r, &in); err != nil {
		responderError(w, err)
		return
	}
	c, err := clientes.NewCliente(in.RUC, in.RazonSocial, in.Correo)
	if err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.cartera.Registrar(c); err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, aClienteJSON(c))
}

// --------------------------------------------------------------- Usuarios

// listarUsuarios atiende GET /api/usuarios.
func (s *Sistema) listarUsuarios(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	lista := make([]UsuarioJSON, 0)
	for _, u := range s.directorio.Listar() {
		lista = append(lista, aUsuarioJSON(u))
	}
	responder(w, http.StatusOK, lista)
}

// crearUsuario atiende POST /api/usuarios.
func (s *Sistema) crearUsuario(w http.ResponseWriter, r *http.Request) {
	var in NuevoUsuario
	if err := leerJSON(w, r, &in); err != nil {
		responderError(w, err)
		return
	}
	u, err := usuarios.NewUsuario(in.Cedula, in.Nombre, usuarios.Rol(in.Rol))
	if err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.directorio.Registrar(u); err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, aUsuarioJSON(u))
}

// desactivarUsuario atiende DELETE /api/usuarios/{cedula}: baja lógica con
// usuario.Desactivar() del AA2. El usuario no se borra (sus
// documentos siguen existiendo), solo se desactiva y pierde todos los permisos.
func (s *Sistema) desactivarUsuario(w http.ResponseWriter, r *http.Request) {
	cedula := r.PathValue("cedula")
	if cedula == r.Header.Get("X-Usuario") {
		responderError(w, fmt.Errorf("%w: un usuario no puede desactivarse a sí mismo", ErrParametro))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.directorio.Buscar(cedula)
	if err != nil {
		responderError(w, err)
		return
	}
	u.Desactivar()
	responder(w, http.StatusOK, aUsuarioJSON(u))
}

// -------------------------------------------------------------- Proformas

// listarProformas atiende GET /api/proformas.
func (s *Sistema) listarProformas(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	lista := make([]ProformaJSON, 0)
	for _, pf := range s.registro.Listar() {
		lista = append(lista, aProformaJSON(pf))
	}
	responder(w, http.StatusOK, lista)
}

// obtenerProforma atiende GET /api/proformas/{numero}.
func (s *Sistema) obtenerProforma(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pf, err := s.registro.Buscar(r.PathValue("numero"))
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, aProformaJSON(pf))
}

// crearProforma atiende POST /api/proformas.
func (s *Sistema) crearProforma(w http.ResponseWriter, r *http.Request) {
	var in NuevaProforma
	if err := leerJSON(w, r, &in); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.cartera.Buscar(in.RUC)
	if err != nil {
		responderError(w, err)
		return
	}
	pf, err := s.registro.Crear(c, in.Proyecto)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, aProformaJSON(pf))
}

// agregarItem atiende POST /api/proformas/{numero}/items.
func (s *Sistema) agregarItem(w http.ResponseWriter, r *http.Request) {
	var in NuevoItem
	if err := leerJSON(w, r, &in); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	pf, err := s.registro.Buscar(r.PathValue("numero"))
	if err != nil {
		responderError(w, err)
		return
	}
	p, err := s.bodega.Buscar(in.Codigo)
	if err != nil {
		responderError(w, err)
		return
	}
	if err := pf.AgregarItem(p, in.Unidades); err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, aProformaJSON(pf))
}

// aprobarProforma atiende POST /api/proformas/{numero}/aprobar.
func (s *Sistema) aprobarProforma(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pf, err := s.registro.Buscar(r.PathValue("numero"))
	if err != nil {
		responderError(w, err)
		return
	}
	if err := pf.Aprobar(); err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, aProformaJSON(pf))
}

// --------------------------------------------------------------- Entregas

// listarEntregas atiende GET /api/proformas/{numero}/entregas.
func (s *Sistema) listarEntregas(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pf, err := s.registro.Buscar(r.PathValue("numero"))
	if err != nil {
		responderError(w, err)
		return
	}
	lista := make([]GuiaJSON, 0)
	for _, g := range s.despacho.Guias(pf.Numero()) {
		lista = append(lista, aGuiaJSON(g))
	}
	responder(w, http.StatusOK, lista)
}

// registrarEntrega atiende POST /api/proformas/{numero}/entregas.
// Es la operación más delicada en concurrencia: revisa lo pendiente, revisa el
// stock y lo descuenta. Con el candado de escritura las tres cosas ocurren
// juntas; sin él, dos entregas simultáneas podrían ver el mismo stock y
// dejarlo negativo.
func (s *Sistema) registrarEntrega(w http.ResponseWriter, r *http.Request) {
	var in NuevaEntrega
	if err := leerJSON(w, r, &in); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	pf, err := s.registro.Buscar(r.PathValue("numero"))
	if err != nil {
		responderError(w, err)
		return
	}
	g, err := s.despacho.Entregar(pf, in.Codigo, in.Unidades, in.Responsable)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, aGuiaJSON(g))
}

// ----------------------------------------------------------- Devoluciones

// listarDevoluciones atiende GET /api/proformas/{numero}/devoluciones.
func (s *Sistema) listarDevoluciones(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pf, err := s.registro.Buscar(r.PathValue("numero"))
	if err != nil {
		responderError(w, err)
		return
	}
	lista := make([]NotaJSON, 0)
	for _, n := range s.recepcion.Notas(pf.Numero()) {
		lista = append(lista, aNotaJSON(n))
	}
	responder(w, http.StatusOK, lista)
}

// registrarDevolucion atiende POST /api/proformas/{numero}/devoluciones.
func (s *Sistema) registrarDevolucion(w http.ResponseWriter, r *http.Request) {
	var in NuevaDevolucion
	if err := leerJSON(w, r, &in); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	pf, err := s.registro.Buscar(r.PathValue("numero"))
	if err != nil {
		responderError(w, err)
		return
	}
	n, err := s.recepcion.Recibir(pf, in.Codigo, in.Unidades, devoluciones.Motivo(in.Motivo))
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, aNotaJSON(n))
}

// ------------------------------------------------------------- Liquidación

// liquidar atiende POST /api/proformas/{numero}/liquidacion.
func (s *Sistema) liquidar(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pf, err := s.registro.Buscar(r.PathValue("numero"))
	if err != nil {
		responderError(w, err)
		return
	}
	if _, existe := s.liquidaciones[pf.Numero()]; existe {
		responderError(w, fmt.Errorf("%w: %s", ErrYaLiquidada, pf.Numero()))
		return
	}
	liq, err := liquidacion.NewLiquidacion(pf, s.despacho, s.recepcion)
	if err != nil {
		responderError(w, err)
		return
	}
	s.liquidaciones[pf.Numero()] = liq
	responder(w, http.StatusCreated, aLiquidacionJSON(liq))
}

// obtenerLiquidacion atiende GET /api/proformas/{numero}/liquidacion.
func (s *Sistema) obtenerLiquidacion(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pf, err := s.registro.Buscar(r.PathValue("numero"))
	if err != nil {
		responderError(w, err)
		return
	}
	liq, existe := s.liquidaciones[pf.Numero()]
	if !existe {
		responderError(w, fmt.Errorf("%w: %s", ErrSinLiquidar, pf.Numero()))
		return
	}
	responder(w, http.StatusOK, aLiquidacionJSON(liq))
}

// ---------------------------------------------------------------- Reportes

// historial atiende GET /api/proformas/{numero}/historial.
// Junta en UN slice de la interfaz reportes.Documento cuatro tipos distintos:
// proforma, guías, notas y liquidación (polimorfismo del AA2).
func (s *Sistema) historial(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pf, err := s.registro.Buscar(r.PathValue("numero"))
	if err != nil {
		responderError(w, err)
		return
	}
	docs := []reportes.Documento{pf}
	for _, g := range s.despacho.Guias(pf.Numero()) {
		docs = append(docs, g)
	}
	for _, n := range s.recepcion.Notas(pf.Numero()) {
		docs = append(docs, n)
	}
	if liq, ok := s.liquidaciones[pf.Numero()]; ok {
		docs = append(docs, liq)
	}
	responder(w, http.StatusOK, aDocumentosJSON(docs))
}

// stockBajo atiende GET /api/reportes/stock-bajo?minimo=60.
func (s *Sistema) stockBajo(w http.ResponseWriter, r *http.Request) {
	minimo := 50 // valor por defecto
	if q := r.URL.Query().Get("minimo"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 0 {
			responderError(w, fmt.Errorf("%w: minimo=%q debe ser un entero >= 0", ErrParametro, q))
			return
		}
		minimo = n
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	lista := make([]ProductoJSON, 0)
	for _, p := range s.bodega.StockBajo(minimo) {
		lista = append(lista, aProductoJSON(p))
	}
	responder(w, http.StatusOK, lista)
}

// Comprobación en tiempo de compilación: si algún tipo deja de cumplir la
// interfaz Documento, el programa no compila (no se descubre en ejecución).
var (
	_ reportes.Documento = (*proformas.Proforma)(nil)
	_ reportes.Documento = (*liquidacion.Liquidacion)(nil)
)
