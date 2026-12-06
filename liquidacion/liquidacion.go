// Package liquidacion cruza lo cotizado, lo entregado y lo devuelto para
// obtener el valor real del proyecto y dejarlo listo para facturación.
package liquidacion

import (
	"fmt"

	"highlights/devoluciones"
	"highlights/entregas"
	"highlights/proformas"
)

// Linea resume un producto del proyecto. Campos públicos a propósito: es un
// resultado de solo lectura que se entrega como copia (no tiene reglas que proteger).
type Linea struct {
	Codigo    string
	Cotizado  int
	Entregado int
	Devuelto  int
	Neto      int // lo realmente instalado = entregado - devuelto
}

// Liquidacion es el cierre de un proyecto: compara lo cotizado con lo instalado.
type Liquidacion struct {
	proforma  *proformas.Proforma
	lineas    []Linea
	cotizado  proformas.Totales
	liquidado proformas.Totales
}

// NewLiquidacion calcula la liquidación de una proforma aprobada y la marca como
// liquidada. Si la proforma no está aprobada (o ya se liquidó), devuelve error y
// no cambia nada.
func NewLiquidacion(pf *proformas.Proforma, d *entregas.Despacho, r *devoluciones.Recepcion) (*Liquidacion, error) {
	if pf == nil || d == nil || r == nil {
		return nil, fmt.Errorf("liquidacion: proforma, despacho y recepción son obligatorios")
	}
	if pf.Estado() != proformas.Aprobada {
		return nil, fmt.Errorf("liquidacion: %w: %s está %s", proformas.ErrEstadoInvalido, pf.Numero(), pf.Estado())
	}

	netas := make(map[string]int) // código → unidades instaladas, para valorar
	var lineas []Linea
	for _, it := range pf.Items() {
		entregado := d.Entregado(pf.Numero(), it.Codigo())
		devuelto := r.Devuelto(pf.Numero(), it.Codigo())
		l := Linea{
			Codigo:    it.Codigo(),
			Cotizado:  it.Unidades(),
			Entregado: entregado,
			Devuelto:  devuelto,
			Neto:      entregado - devuelto,
		}
		lineas = append(lineas, l)
		netas[l.Codigo] = l.Neto
	}

	// Primero se calcula todo y al final se cambia el estado: si algo fallara
	// antes, la proforma seguiría aprobada.
	if err := pf.MarcarLiquidada(); err != nil {
		return nil, err
	}
	return &Liquidacion{
		proforma:  pf,
		lineas:    lineas,
		cotizado:  pf.TotalCotizado(),
		liquidado: pf.Valorar(netas),
	}, nil
}

// Proforma devuelve la proforma liquidada.
func (l *Liquidacion) Proforma() *proformas.Proforma { return l.proforma }

// Lineas devuelve una copia del detalle por producto.
func (l *Liquidacion) Lineas() []Linea {
	copia := make([]Linea, len(l.lineas))
	copy(copia, l.lineas)
	return copia
}

// Cotizado devuelve los totales de la proforma original.
func (l *Liquidacion) Cotizado() proformas.Totales { return l.cotizado }

// Liquidado devuelve los totales de lo realmente instalado (lo que se factura).
func (l *Liquidacion) Liquidado() proformas.Totales { return l.liquidado }

// Diferencia devuelve cuánto menos (positivo) se factura frente a lo cotizado.
func (l *Liquidacion) Diferencia() float64 { return l.cotizado.Total - l.liquidado.Total }

// Numero cumple reportes.Documento.
func (l *Liquidacion) Numero() string { return "LQ-" + l.proforma.Numero() }

// Detalle cumple reportes.Documento.
func (l *Liquidacion) Detalle() string {
	return fmt.Sprintf("Liquid.  | a facturar $%.2f | diferencia $%.2f", l.liquidado.Total, l.Diferencia())
}
