package api

import (
	"math"

	"highlights/clientes"
	"highlights/devoluciones"
	"highlights/entregas"
	"highlights/inventario"
	"highlights/liquidacion"
	"highlights/proformas"
	"highlights/reportes"
	"highlights/usuarios"
)

// DTO = Data Transfer Object. encoding/json solo ve los campos EXPORTADOS
// de un struct, y las entidades del AA2 tienen todos sus campos privados
// (encapsulación). Por eso no se serializan directamente: se copian a estos
// structs "planos" con campos públicos y etiquetas json:"..." que fijan el
// nombre de cada campo en el JSON (en minúscula y con guion bajo).
//
// Así la encapsulación del dominio se mantiene intacta y el formato del
// JSON queda definido en un solo lugar.

// ------------------------------------------------------------ Respuestas

// ProductoJSON es un producto de bodega.
type ProductoJSON struct {
	Codigo      string  `json:"codigo"`
	Descripcion string  `json:"descripcion"`
	Precio      float64 `json:"precio"`
	Stock       int     `json:"stock"`
}

// ClienteJSON es un cliente.
type ClienteJSON struct {
	RUC         string `json:"ruc"`
	RazonSocial string `json:"razon_social"`
	Correo      string `json:"correo"`
}

// UsuarioJSON es un usuario del sistema.
type UsuarioJSON struct {
	Cedula string `json:"cedula"`
	Nombre string `json:"nombre"`
	Rol    string `json:"rol"`
	Activo bool   `json:"activo"`
}

// ItemJSON es una línea de la proforma.
type ItemJSON struct {
	Codigo         string  `json:"codigo"`
	Descripcion    string  `json:"descripcion"`
	Unidades       int     `json:"unidades"`
	PrecioUnitario float64 `json:"precio_unitario"`
	Subtotal       float64 `json:"subtotal"`
}

// TotalesJSON son subtotal, IVA y total.
type TotalesJSON struct {
	Subtotal float64 `json:"subtotal"`
	IVA      float64 `json:"iva"`
	Total    float64 `json:"total"`
}

// ProformaJSON es una cotización completa.
type ProformaJSON struct {
	Numero   string      `json:"numero"`
	Proyecto string      `json:"proyecto"`
	Cliente  ClienteJSON `json:"cliente"`
	Estado   string      `json:"estado"`
	Items    []ItemJSON  `json:"items"`
	Totales  TotalesJSON `json:"totales"`
}

// GuiaJSON es una guía de remisión (entrega a obra).
type GuiaJSON struct {
	Numero      string `json:"numero"`
	Proforma    string `json:"proforma"`
	Codigo      string `json:"codigo"`
	Unidades    int    `json:"unidades"`
	Responsable string `json:"responsable"`
}

// NotaJSON es una nota de devolución.
type NotaJSON struct {
	Numero         string `json:"numero"`
	Proforma       string `json:"proforma"`
	Codigo         string `json:"codigo"`
	Unidades       int    `json:"unidades"`
	Motivo         string `json:"motivo"`
	ReingresaStock bool   `json:"reingresa_stock"`
}

// LineaJSON es una línea de la liquidación.
type LineaJSON struct {
	Codigo    string `json:"codigo"`
	Cotizado  int    `json:"cotizado"`
	Entregado int    `json:"entregado"`
	Devuelto  int    `json:"devuelto"`
	Neto      int    `json:"neto"`
}

// LiquidacionJSON es el cierre del proyecto.
type LiquidacionJSON struct {
	Numero     string      `json:"numero"`
	Proforma   string      `json:"proforma"`
	Lineas     []LineaJSON `json:"lineas"`
	Cotizado   TotalesJSON `json:"cotizado"`
	AFacturar  TotalesJSON `json:"a_facturar"`
	Diferencia float64     `json:"diferencia"`
}

// DocumentoJSON es cualquier documento del historial (interfaz reportes.Documento).
type DocumentoJSON struct {
	Numero  string `json:"numero"`
	Detalle string `json:"detalle"`
}

// EstadoJSON es la respuesta del servicio de salud.
type EstadoJSON struct {
	Servicio    string `json:"servicio"`
	Estado      string `json:"estado"`
	Solicitudes int64  `json:"solicitudes_atendidas"`
}

// ErrorJSON es el cuerpo de toda respuesta con error.
// Faltante solo aparece (omitempty) cuando el error es de stock insuficiente.
type ErrorJSON struct {
	Error    string        `json:"error"`
	Faltante *FaltanteJSON `json:"faltante,omitempty"`
}

// FaltanteJSON lleva los datos de inventario.StockInsuficienteError.
type FaltanteJSON struct {
	Codigo     string `json:"codigo"`
	Disponible int    `json:"disponible"`
	Solicitado int    `json:"solicitado"`
	AComprar   int    `json:"a_comprar"`
}

// ------------------------------------------------------------- Solicitudes

// NuevoProducto es el cuerpo de POST /api/productos.
type NuevoProducto struct {
	Codigo      string  `json:"codigo"`
	Descripcion string  `json:"descripcion"`
	Precio      float64 `json:"precio"`
	Stock       int     `json:"stock"`
}

// CambioProducto es el cuerpo de PUT /api/productos/{codigo}. Los campos son
// punteros para distinguir "no lo envió" (nil) de "envió cero".
// El stock NO se puede cambiar aquí: solo cambia con entregas y devoluciones.
type CambioProducto struct {
	Descripcion *string  `json:"descripcion"`
	Precio      *float64 `json:"precio"`
}

// NuevoCliente es el cuerpo de POST /api/clientes.
type NuevoCliente struct {
	RUC         string `json:"ruc"`
	RazonSocial string `json:"razon_social"`
	Correo      string `json:"correo"`
}

// NuevoUsuario es el cuerpo de POST /api/usuarios.
type NuevoUsuario struct {
	Cedula string `json:"cedula"`
	Nombre string `json:"nombre"`
	Rol    string `json:"rol"`
}

// NuevaProforma es el cuerpo de POST /api/proformas.
type NuevaProforma struct {
	RUC      string `json:"ruc"`
	Proyecto string `json:"proyecto"`
}

// NuevoItem es el cuerpo de POST /api/proformas/{numero}/items.
type NuevoItem struct {
	Codigo   string `json:"codigo"`
	Unidades int    `json:"unidades"`
}

// NuevaEntrega es el cuerpo de POST /api/proformas/{numero}/entregas.
type NuevaEntrega struct {
	Codigo      string `json:"codigo"`
	Unidades    int    `json:"unidades"`
	Responsable string `json:"responsable"`
}

// NuevaDevolucion es el cuerpo de POST /api/proformas/{numero}/devoluciones.
type NuevaDevolucion struct {
	Codigo   string `json:"codigo"`
	Unidades int    `json:"unidades"`
	Motivo   string `json:"motivo"`
}

// ------------------------------------------------------- Conversores a DTO

func redondear(v float64) float64 { return math.Round(v*100) / 100 }

func aProductoJSON(p *inventario.Producto) ProductoJSON {
	return ProductoJSON{Codigo: p.Codigo(), Descripcion: p.Descripcion(), Precio: p.Precio(), Stock: p.Stock()}
}

func aClienteJSON(c *clientes.Cliente) ClienteJSON {
	return ClienteJSON{RUC: c.RUC(), RazonSocial: c.RazonSocial(), Correo: c.Correo()}
}

func aUsuarioJSON(u *usuarios.Usuario) UsuarioJSON {
	return UsuarioJSON{Cedula: u.Cedula(), Nombre: u.Nombre(), Rol: string(u.Rol()), Activo: u.Activo()}
}

func aTotalesJSON(t proformas.Totales) TotalesJSON {
	return TotalesJSON{Subtotal: redondear(t.Subtotal), IVA: redondear(t.IVA), Total: redondear(t.Total)}
}

func aProformaJSON(pf *proformas.Proforma) ProformaJSON {
	items := make([]ItemJSON, 0, len(pf.Items())) // slice vacío (no nil) → en JSON sale [] y no null
	for _, it := range pf.Items() {
		items = append(items, ItemJSON{
			Codigo: it.Codigo(), Descripcion: it.Descripcion(), Unidades: it.Unidades(),
			PrecioUnitario: it.PrecioUnitario(), Subtotal: redondear(it.Subtotal()),
		})
	}
	return ProformaJSON{
		Numero: pf.Numero(), Proyecto: pf.Proyecto(), Cliente: aClienteJSON(pf.Cliente()),
		Estado: pf.Estado().String(), Items: items, Totales: aTotalesJSON(pf.TotalCotizado()),
	}
}

func aGuiaJSON(g *entregas.GuiaRemision) GuiaJSON {
	return GuiaJSON{Numero: g.Numero(), Proforma: g.Proforma(), Codigo: g.CodigoProducto(),
		Unidades: g.Unidades(), Responsable: g.Responsable()}
}

func aNotaJSON(n *devoluciones.NotaDevolucion) NotaJSON {
	return NotaJSON{Numero: n.Numero(), Proforma: n.Proforma(), Codigo: n.CodigoProducto(),
		Unidades: n.Unidades(), Motivo: string(n.Motivo()), ReingresaStock: n.VariacionStock() > 0}
}

func aLiquidacionJSON(l *liquidacion.Liquidacion) LiquidacionJSON {
	lineas := make([]LineaJSON, 0, len(l.Lineas()))
	for _, ln := range l.Lineas() {
		lineas = append(lineas, LineaJSON(ln)) // mismos campos y tipos: conversión directa
	}
	return LiquidacionJSON{
		Numero: l.Numero(), Proforma: l.Proforma().Numero(), Lineas: lineas,
		Cotizado: aTotalesJSON(l.Cotizado()), AFacturar: aTotalesJSON(l.Liquidado()),
		Diferencia: redondear(l.Diferencia()),
	}
}

// aDocumentosJSON recibe la INTERFAZ reportes.Documento: funciona igual para
// proformas, guías, notas y liquidaciones (polimorfismo).
func aDocumentosJSON(docs []reportes.Documento) []DocumentoJSON {
	lista := make([]DocumentoJSON, 0, len(docs))
	for _, d := range docs {
		lista = append(lista, DocumentoJSON{Numero: d.Numero(), Detalle: d.Detalle()})
	}
	return lista
}
