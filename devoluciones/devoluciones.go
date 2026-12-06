// Package devoluciones registra la mercadería que regresa de la obra
// (sobrantes, cambios o producto defectuoso).
package devoluciones

import (
	"errors"
	"fmt"

	"highlights/entregas"
	"highlights/inventario"
	"highlights/proformas"
)

// Errores centinela del paquete.
var (
	ErrDatoInvalido = errors.New("devoluciones: dato inválido")
	ErrExcedeObra   = errors.New("devoluciones: excede lo que está en obra")
)

// Motivo es la razón por la que vuelve la mercadería.
type Motivo string

// Motivos válidos de devolución.
const (
	MotivoSobrante   Motivo = "sobrante"
	MotivoCambio     Motivo = "cambio"
	MotivoDefectuoso Motivo = "defectuoso"
)

// Valido indica si el motivo es uno de los permitidos.
func (m Motivo) Valido() bool {
	return m == MotivoSobrante || m == MotivoCambio || m == MotivoDefectuoso
}

// ---------------------------------------------------------- NotaDevolucion

// NotaDevolucion es el documento de la mercadería que regresa de obra.
// Igual que GuiaRemision, implementa inventario.Movimiento y reportes.Documento,
// pero con su propia regla: lo defectuoso NO vuelve al stock vendible.
type NotaDevolucion struct {
	numero   string
	proforma string
	codigo   string
	unidades int
	motivo   Motivo
}

// NewNotaDevolucion crea una nota validando sus datos.
func NewNotaDevolucion(numero, proforma, codigo string, unidades int, motivo Motivo) (*NotaDevolucion, error) {
	if numero == "" || proforma == "" || codigo == "" {
		return nil, fmt.Errorf("%w: número, proforma y código son obligatorios", ErrDatoInvalido)
	}
	if unidades <= 0 {
		return nil, fmt.Errorf("%w: las unidades deben ser > 0", ErrDatoInvalido)
	}
	if !motivo.Valido() {
		return nil, fmt.Errorf("%w: motivo %q", ErrDatoInvalido, motivo)
	}
	return &NotaDevolucion{numero: numero, proforma: proforma, codigo: codigo,
		unidades: unidades, motivo: motivo}, nil
}

// Numero devuelve el número de nota (DV-0001…).
func (n *NotaDevolucion) Numero() string { return n.numero }

// Proforma devuelve el número de proforma a la que pertenece.
func (n *NotaDevolucion) Proforma() string { return n.proforma }

// Unidades devuelve las unidades devueltas.
func (n *NotaDevolucion) Unidades() int { return n.unidades }

// Motivo devuelve la razón de la devolución.
func (n *NotaDevolucion) Motivo() Motivo { return n.motivo }

// CodigoProducto cumple inventario.Movimiento.
func (n *NotaDevolucion) CodigoProducto() string { return n.codigo }

// VariacionStock cumple inventario.Movimiento: lo que vuelve SUMA a bodega,
// excepto lo defectuoso, que se registra pero no vuelve a la venta (0).
func (n *NotaDevolucion) VariacionStock() int {
	if n.motivo == MotivoDefectuoso {
		return 0
	}
	return n.unidades
}

// Detalle cumple reportes.Documento.
func (n *NotaDevolucion) Detalle() string {
	return fmt.Sprintf("Devol.   | %s x%d | motivo: %s", n.codigo, n.unidades, n.motivo)
}

// --------------------------------------------------------------- Recepcion

// Recepcion recibe la mercadería que vuelve de obra. Necesita el Despacho
// para saber cuánto se entregó (no se puede devolver más de lo entregado).
type Recepcion struct {
	bodega   *inventario.Bodega
	despacho *entregas.Despacho
	notas    []*NotaDevolucion
	contador int
}

// NewRecepcion crea la recepción ligada a una bodega y a un despacho.
func NewRecepcion(bodega *inventario.Bodega, despacho *entregas.Despacho) *Recepcion {
	return &Recepcion{bodega: bodega, despacho: despacho}
}

// Recibir registra una devolución desde obra y actualiza el stock según el motivo.
func (r *Recepcion) Recibir(pf *proformas.Proforma, codigo string, unidades int, motivo Motivo) (*NotaDevolucion, error) {
	enObra := r.despacho.Entregado(pf.Numero(), codigo) - r.Devuelto(pf.Numero(), codigo)
	if unidades > enObra {
		return nil, fmt.Errorf("%w: %d de %s, en obra hay %d", ErrExcedeObra, unidades, codigo, enObra)
	}
	nota, err := NewNotaDevolucion(fmt.Sprintf("DV-%04d", r.contador+1), pf.Numero(), codigo, unidades, motivo)
	if err != nil {
		return nil, err
	}
	if err := r.bodega.Aplicar(nota); err != nil {
		return nil, fmt.Errorf("devoluciones: %w", err)
	}
	r.contador++
	r.notas = append(r.notas, nota)
	return nota, nil
}

// Devuelto suma las unidades devueltas de un producto para una proforma.
func (r *Recepcion) Devuelto(numeroProforma, codigo string) int {
	total := 0
	for _, n := range r.notas {
		if n.proforma == numeroProforma && n.codigo == codigo {
			total += n.unidades
		}
	}
	return total
}

// Notas devuelve las notas de devolución de una proforma, en orden.
func (r *Recepcion) Notas(numeroProforma string) []*NotaDevolucion {
	var lista []*NotaDevolucion
	for _, n := range r.notas {
		if n.proforma == numeroProforma {
			lista = append(lista, n)
		}
	}
	return lista
}
