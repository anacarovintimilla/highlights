// Package entregas registra la salida de mercadería desde bodega hacia la obra,
// mediante guías de remisión ligadas a una proforma aprobada.
package entregas

import (
	"errors"
	"fmt"
	"strings"

	"highlights/inventario"
	"highlights/proformas"
)

// Errores centinela del paquete.
var (
	ErrDatoInvalido    = errors.New("entregas: dato inválido")
	ErrExcedePendiente = errors.New("entregas: excede lo pendiente de entregar")
)

// ------------------------------------------------------------ GuiaRemision

// GuiaRemision es el documento que acompaña la mercadería que sale a obra.
// Implementa dos interfaces:
//   - inventario.Movimiento (CodigoProducto, VariacionStock): resta stock.
//   - reportes.Documento   (Numero, Detalle): aparece en el historial.
type GuiaRemision struct {
	numero      string
	proforma    string
	codigo      string
	unidades    int
	responsable string
}

// NewGuiaRemision crea una guía validando sus datos.
func NewGuiaRemision(numero, proforma, codigo string, unidades int, responsable string) (*GuiaRemision, error) {
	responsable = strings.TrimSpace(responsable)
	if numero == "" || proforma == "" || codigo == "" {
		return nil, fmt.Errorf("%w: número, proforma y código son obligatorios", ErrDatoInvalido)
	}
	if unidades <= 0 {
		return nil, fmt.Errorf("%w: las unidades deben ser > 0", ErrDatoInvalido)
	}
	if responsable == "" {
		return nil, fmt.Errorf("%w: indique quién recibe en obra", ErrDatoInvalido)
	}
	return &GuiaRemision{numero: numero, proforma: proforma, codigo: codigo,
		unidades: unidades, responsable: responsable}, nil
}

// Numero devuelve el número de guía (GR-0001…).
func (g *GuiaRemision) Numero() string { return g.numero }

// Proforma devuelve el número de proforma a la que pertenece.
func (g *GuiaRemision) Proforma() string { return g.proforma }

// Unidades devuelve las unidades despachadas.
func (g *GuiaRemision) Unidades() int { return g.unidades }

// Responsable devuelve quién recibió en obra.
func (g *GuiaRemision) Responsable() string { return g.responsable }

// CodigoProducto cumple inventario.Movimiento.
func (g *GuiaRemision) CodigoProducto() string { return g.codigo }

// VariacionStock cumple inventario.Movimiento: una entrega SACA de bodega (negativo).
func (g *GuiaRemision) VariacionStock() int { return -g.unidades }

// Detalle cumple reportes.Documento.
func (g *GuiaRemision) Detalle() string {
	return fmt.Sprintf("Guía     | %s x%d | recibe: %s", g.codigo, g.unidades, g.responsable)
}

// ---------------------------------------------------------------- Despacho

// Despacho emite las guías. Las guarda en un slice porque importa el orden
// cronológico de las salidas.
type Despacho struct {
	bodega   *inventario.Bodega
	guias    []*GuiaRemision
	contador int
}

// NewDespacho crea el despacho que trabajará sobre una bodega.
func NewDespacho(bodega *inventario.Bodega) *Despacho {
	return &Despacho{bodega: bodega}
}

// Entregar despacha unidades a obra: valida la proforma y lo pendiente,
// descuenta stock y devuelve la guía. Si algo falla, no queda registrada
// ninguna guía ni se mueve el stock.
func (d *Despacho) Entregar(pf *proformas.Proforma, codigo string, unidades int, responsable string) (*GuiaRemision, error) {
	if pf.Estado() != proformas.Aprobada {
		return nil, fmt.Errorf("%w: %s está %s", proformas.ErrEstadoInvalido, pf.Numero(), pf.Estado())
	}
	pendiente := pf.Unidades(codigo) - d.Entregado(pf.Numero(), codigo)
	if unidades > pendiente {
		return nil, fmt.Errorf("%w: %d de %s, pendiente %d", ErrExcedePendiente, unidades, codigo, pendiente)
	}
	guia, err := NewGuiaRemision(fmt.Sprintf("GR-%04d", d.contador+1), pf.Numero(), codigo, unidades, responsable)
	if err != nil {
		return nil, err
	}
	// La bodega decide si hay stock; si no hay, devuelve *StockInsuficienteError
	// y aquí solo lo envolvemos con contexto, sin perder el tipo original.
	if err := d.bodega.Aplicar(guia); err != nil {
		return nil, fmt.Errorf("entregas: no se emitió la guía para %s: %w", pf.Numero(), err)
	}
	d.contador++
	d.guias = append(d.guias, guia)
	return guia, nil
}

// Entregado suma las unidades entregadas de un producto para una proforma.
func (d *Despacho) Entregado(numeroProforma, codigo string) int {
	total := 0
	for _, g := range d.guias {
		if g.proforma == numeroProforma && g.codigo == codigo {
			total += g.unidades
		}
	}
	return total
}

// Guias devuelve las guías emitidas para una proforma, en orden.
func (d *Despacho) Guias(numeroProforma string) []*GuiaRemision {
	var lista []*GuiaRemision
	for _, g := range d.guias {
		if g.proforma == numeroProforma {
			lista = append(lista, g)
		}
	}
	return lista
}
