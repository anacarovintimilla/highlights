// Package reportes arma la información de consulta para gerencia y
// contabilidad. Solo lee datos de los demás paquetes; no modifica nada.
package reportes

import (
	"fmt"
	"strings"

	"highlights/inventario"
	"highlights/liquidacion"
)

// Documento es cualquier papel del proyecto que tiene número y se puede describir.
// Lo implementan cuatro tipos de paquetes distintos, sin declararlo:
// *proformas.Proforma, *entregas.GuiaRemision, *devoluciones.NotaDevolucion
// y *liquidacion.Liquidacion.
type Documento interface {
	Numero() string
	Detalle() string
}

// Historial imprime, en orden, todos los documentos de un proyecto.
// Es polimórfico: cada documento se describe con su propio método Detalle().
func Historial(docs []Documento) string {
	var b strings.Builder
	for _, d := range docs {
		fmt.Fprintf(&b, "  %-12s %s\n", d.Numero(), d.Detalle())
	}
	return b.String()
}

// EstadoProyecto muestra por producto lo cotizado, entregado, devuelto y neto.
func EstadoProyecto(l *liquidacion.Liquidacion) string {
	pf := l.Proforma()
	var b strings.Builder
	fmt.Fprintf(&b, "%s - %s (cliente %s) - estado: %s\n",
		pf.Numero(), pf.Proyecto(), pf.Cliente().RazonSocial(), pf.Estado())
	fmt.Fprintf(&b, "  %-8s %8s %8s %8s %8s\n", "Código", "Cotiz.", "Entreg.", "Devuel.", "Neto")
	for _, ln := range l.Lineas() {
		fmt.Fprintf(&b, "  %-8s %8d %8d %8d %8d\n", ln.Codigo, ln.Cotizado, ln.Entregado, ln.Devuelto, ln.Neto)
	}
	return b.String()
}

// ResumenFacturacion compara lo cotizado con lo liquidado y da el valor a facturar.
func ResumenFacturacion(l *liquidacion.Liquidacion) string {
	c, f := l.Cotizado(), l.Liquidado()
	return fmt.Sprintf("  Cotizado:  $%9.2f\n  Subtotal:  $%9.2f\n  IVA 15%%:   $%9.2f\n  A FACTURAR $%9.2f\n  Diferencia $%9.2f\n",
		c.Total, f.Subtotal, f.IVA, f.Total, l.Diferencia())
}

// StockBajo lista los productos de la bodega con stock menor al mínimo.
func StockBajo(b *inventario.Bodega, minimo int) string {
	var sb strings.Builder
	for _, p := range b.StockBajo(minimo) {
		fmt.Fprintf(&sb, "  %s\n", p) // usa Producto.String()
	}
	if sb.Len() == 0 {
		return "  (ninguno)\n"
	}
	return sb.String()
}
