// Package proformas gestiona las cotizaciones de cada proyecto:
// ítems, precios, IVA y el ciclo de vida borrador → aprobada → liquidada.
package proformas

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"highlights/clientes"
	"highlights/inventario"
)

// IVA vigente en Ecuador.
const IVA = 0.15

// Errores centinela del paquete.
var (
	ErrDatoInvalido   = errors.New("proformas: dato inválido")
	ErrNoEncontrada   = errors.New("proformas: proforma no encontrada")
	ErrEstadoInvalido = errors.New("proformas: operación no permitida en este estado")
)

// ------------------------------------------------------------------ Estado

// Estado es el paso del ciclo de vida en que está una proforma.
// Se usa un entero con constantes (iota) en vez de strings sueltos.
type Estado int

// Estados posibles, en orden.
const (
	Borrador Estado = iota
	Aprobada
	Liquidada
)

// String implementa fmt.Stringer para imprimir el estado como texto.
func (e Estado) String() string {
	switch e {
	case Borrador:
		return "borrador"
	case Aprobada:
		return "aprobada"
	case Liquidada:
		return "liquidada"
	}
	return "desconocido"
}

// -------------------------------------------------------------------- Item

// Item es una línea de la proforma. Es un valor pequeño que no cambia después
// de crearse (salvo sumar unidades, que hace la propia Proforma), por eso sus
// métodos usan receptor de VALOR.
type Item struct {
	codigo         string
	descripcion    string
	unidades       int
	precioUnitario float64 // precio congelado al momento de cotizar
}

// Codigo devuelve el código del producto cotizado.
func (i Item) Codigo() string { return i.codigo }

// Descripcion devuelve la descripción del producto cotizado.
func (i Item) Descripcion() string { return i.descripcion }

// Unidades devuelve las unidades cotizadas.
func (i Item) Unidades() int { return i.unidades }

// PrecioUnitario devuelve el precio congelado sin IVA.
func (i Item) PrecioUnitario() float64 { return i.precioUnitario }

// Subtotal devuelve unidades × precio.
func (i Item) Subtotal() float64 { return float64(i.unidades) * i.precioUnitario }

// ----------------------------------------------------------------- Totales

// Totales agrupa los tres valores de una factura. Sus campos son públicos porque
// es solo un resultado de lectura que se entrega como copia (no hay nada que proteger).
type Totales struct {
	Subtotal float64
	IVA      float64
	Total    float64
}

func calcularTotales(subtotal float64) Totales {
	iva := subtotal * IVA
	return Totales{Subtotal: subtotal, IVA: iva, Total: subtotal + iva}
}

// ---------------------------------------------------------------- Proforma

// Proforma es la cotización de un proyecto para un cliente.
// Los ítems van en un slice porque importa el orden en que se cotizaron
// (así se imprimen igual que en el documento que ve el cliente).
type Proforma struct {
	numero   string
	cliente  *clientes.Cliente
	proyecto string
	estado   Estado
	items    []Item
}

// NewProforma crea una proforma en borrador. Normalmente se usa a través de
// Registro.Crear, que asigna el número correlativo.
func NewProforma(numero string, cliente *clientes.Cliente, proyecto string) (*Proforma, error) {
	proyecto = strings.TrimSpace(proyecto)
	if numero == "" || cliente == nil || proyecto == "" {
		return nil, fmt.Errorf("%w: número, cliente y nombre del proyecto son obligatorios", ErrDatoInvalido)
	}
	return &Proforma{numero: numero, cliente: cliente, proyecto: proyecto, estado: Borrador}, nil
}

// Numero devuelve el número de la proforma (PF-0001…).
func (pf *Proforma) Numero() string { return pf.numero }

// Cliente devuelve el cliente al que se cotizó.
func (pf *Proforma) Cliente() *clientes.Cliente { return pf.cliente }

// Proyecto devuelve el nombre del proyecto u obra.
func (pf *Proforma) Proyecto() string { return pf.proyecto }

// Estado devuelve el estado actual.
func (pf *Proforma) Estado() Estado { return pf.estado }

// Items devuelve una COPIA del slice de ítems: si quien llama la modifica,
// no altera la proforma (protege la encapsulación).
func (pf *Proforma) Items() []Item {
	copia := make([]Item, len(pf.items))
	copy(copia, pf.items)
	return copia
}

// Unidades devuelve las unidades cotizadas de un producto (0 si no está).
func (pf *Proforma) Unidades(codigo string) int {
	for _, it := range pf.items {
		if it.codigo == codigo {
			return it.unidades
		}
	}
	return 0
}

// AgregarItem añade un producto en borrador y congela su precio actual.
// Si el producto ya estaba, suma las unidades en la misma línea.
func (pf *Proforma) AgregarItem(p *inventario.Producto, unidades int) error {
	if pf.estado != Borrador {
		return fmt.Errorf("%w: %s está %s", ErrEstadoInvalido, pf.numero, pf.estado)
	}
	if p == nil || unidades <= 0 {
		return fmt.Errorf("%w: producto obligatorio y unidades > 0", ErrDatoInvalido)
	}
	// Se recorre con índice para modificar el elemento real del slice,
	// no una copia (range por valor daría una copia).
	for i := range pf.items {
		if pf.items[i].codigo == p.Codigo() {
			pf.items[i].unidades += unidades
			return nil
		}
	}
	pf.items = append(pf.items, Item{
		codigo:         p.Codigo(),
		descripcion:    p.Descripcion(),
		unidades:       unidades,
		precioUnitario: p.Precio(),
	})
	return nil
}

// Aprobar pasa la proforma de borrador a aprobada. Solo así puede despacharse.
func (pf *Proforma) Aprobar() error {
	if pf.estado != Borrador {
		return fmt.Errorf("%w: %s ya está %s", ErrEstadoInvalido, pf.numero, pf.estado)
	}
	if len(pf.items) == 0 {
		return fmt.Errorf("%w: %s no tiene ítems", ErrEstadoInvalido, pf.numero)
	}
	pf.estado = Aprobada
	return nil
}

// MarcarLiquidada cierra la proforma. Solo se puede liquidar una aprobada.
func (pf *Proforma) MarcarLiquidada() error {
	if pf.estado != Aprobada {
		return fmt.Errorf("%w: %s está %s, solo se liquida una proforma aprobada", ErrEstadoInvalido, pf.numero, pf.estado)
	}
	pf.estado = Liquidada
	return nil
}

// TotalCotizado valora la proforma con las unidades cotizadas.
func (pf *Proforma) TotalCotizado() Totales {
	subtotal := 0.0
	for _, it := range pf.items {
		subtotal += it.Subtotal()
	}
	return calcularTotales(subtotal)
}

// Valorar calcula los totales con OTRAS cantidades (código → unidades), usando
// los precios congelados. Lo usa liquidacion para valorar lo realmente instalado.
func (pf *Proforma) Valorar(unidades map[string]int) Totales {
	subtotal := 0.0
	for _, it := range pf.items {
		subtotal += float64(unidades[it.codigo]) * it.precioUnitario
	}
	return calcularTotales(subtotal)
}

// Detalle describe la proforma en una línea (cumple reportes.Documento).
func (pf *Proforma) Detalle() string {
	return fmt.Sprintf("Proforma | %s | %d ítems | total $%.2f | %s",
		pf.proyecto, len(pf.items), pf.TotalCotizado().Total, pf.estado)
}

// ---------------------------------------------------------------- Registro

// Registro guarda las proformas en un map por número y lleva el contador
// para generar números correlativos.
type Registro struct {
	contador  int
	proformas map[string]*Proforma
}

// NewRegistro crea un registro vacío.
func NewRegistro() *Registro {
	return &Registro{proformas: make(map[string]*Proforma)}
}

// Crear abre una proforma nueva con el siguiente número correlativo.
func (r *Registro) Crear(cliente *clientes.Cliente, proyecto string) (*Proforma, error) {
	numero := fmt.Sprintf("PF-%04d", r.contador+1)
	pf, err := NewProforma(numero, cliente, proyecto)
	if err != nil {
		return nil, err // el contador no avanza si falló: no quedan huecos en la numeración
	}
	r.contador++
	r.proformas[numero] = pf
	return pf, nil
}

// Buscar devuelve la proforma con ese número o ErrNoEncontrada.
func (r *Registro) Buscar(numero string) (*Proforma, error) {
	pf, ok := r.proformas[strings.ToUpper(numero)]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNoEncontrada, numero)
	}
	return pf, nil
}

// Listar devuelve todas las proformas ordenadas por número (PF-0001, PF-0002…).
// Se agregó en la evaluación final para el servicio GET /api/proformas.
func (r *Registro) Listar() []*Proforma {
	lista := make([]*Proforma, 0, len(r.proformas))
	for _, pf := range r.proformas {
		lista = append(lista, pf)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].numero < lista[j].numero })
	return lista
}
