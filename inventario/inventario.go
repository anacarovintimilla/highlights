// Package inventario gestiona los productos de bodega de High Lights:
// luminarias y accesorios, con su precio y existencias (stock).
//
// El stock de un Producto no tiene setter público: solo cambia a través de
// Bodega.Aplicar, que recibe cualquier Movimiento (una guía de entrega o una
// nota de devolución). Así nadie puede "inventar" unidades sin un documento.
package inventario

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Errores centinela del paquete. Quien llama puede compararlos con errors.Is.
var (
	ErrDatoInvalido = errors.New("inventario: dato inválido")
	ErrDuplicado    = errors.New("inventario: el producto ya existe")
	ErrNoEncontrado = errors.New("inventario: producto no encontrado")
)

// StockInsuficienteError es un error personalizado: además del mensaje,
// lleva los datos del problema para que quien llama pueda leerlos con errors.As.
type StockInsuficienteError struct {
	Codigo     string
	Disponible int
	Solicitado int
}

// Error implementa la interfaz error.
func (e *StockInsuficienteError) Error() string {
	return fmt.Sprintf("inventario: stock insuficiente de %s (disponible %d, solicitado %d)",
		e.Codigo, e.Disponible, e.Solicitado)
}

// Movimiento es cualquier documento que hace entrar o salir mercadería.
// Lo implementan entregas.GuiaRemision (resta) y devoluciones.NotaDevolucion (suma).
// La interfaz se define aquí, en el paquete que la USA, como se acostumbra en Go.
type Movimiento interface {
	CodigoProducto() string
	VariacionStock() int // negativa = sale de bodega, positiva = entra
}

// ---------------------------------------------------------------- Producto

// Producto es una luminaria o accesorio de bodega.
// Los campos son privados: se leen con getters y se cambian con setters que validan.
type Producto struct {
	codigo      string
	descripcion string
	precio      float64 // precio unitario sin IVA
	stock       int
}

// NewProducto crea un producto validando todos sus datos.
func NewProducto(codigo, descripcion string, precio float64, stock int) (*Producto, error) {
	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	if codigo == "" {
		return nil, fmt.Errorf("%w: el código es obligatorio", ErrDatoInvalido)
	}
	if stock < 0 {
		return nil, fmt.Errorf("%w: el stock inicial no puede ser negativo", ErrDatoInvalido)
	}
	p := &Producto{codigo: codigo, stock: stock}
	// Reutilizamos los setters para no repetir las validaciones.
	if err := p.SetDescripcion(descripcion); err != nil {
		return nil, err
	}
	if err := p.SetPrecio(precio); err != nil {
		return nil, err
	}
	return p, nil
}

// Codigo devuelve el código del producto (no cambia nunca).
func (p *Producto) Codigo() string { return p.codigo }

// Descripcion devuelve la descripción comercial.
func (p *Producto) Descripcion() string { return p.descripcion }

// Precio devuelve el precio unitario sin IVA.
func (p *Producto) Precio() float64 { return p.precio }

// Stock devuelve las unidades disponibles en bodega.
func (p *Producto) Stock() int { return p.stock }

// SetDescripcion cambia la descripción; no acepta texto vacío.
func (p *Producto) SetDescripcion(descripcion string) error {
	descripcion = strings.TrimSpace(descripcion)
	if descripcion == "" {
		return fmt.Errorf("%w: la descripción es obligatoria", ErrDatoInvalido)
	}
	p.descripcion = descripcion
	return nil
}

// SetPrecio cambia el precio; debe ser mayor que cero.
func (p *Producto) SetPrecio(precio float64) error {
	if precio <= 0 {
		return fmt.Errorf("%w: el precio de %s debe ser > 0 (recibido %.2f)", ErrDatoInvalido, p.codigo, precio)
	}
	p.precio = precio
	return nil
}

// String permite imprimir el producto con fmt (implementa fmt.Stringer).
func (p *Producto) String() string {
	return fmt.Sprintf("%-7s | %-26s | $%7.2f | stock: %d", p.codigo, p.descripcion, p.precio, p.stock)
}

// ------------------------------------------------------------------ Bodega

// Bodega guarda los productos en un map por código, porque casi siempre
// se busca un producto por su código (búsqueda directa, sin recorrer).
type Bodega struct {
	productos map[string]*Producto
}

// NewBodega crea una bodega vacía con su map ya inicializado.
func NewBodega() *Bodega {
	return &Bodega{productos: make(map[string]*Producto)}
}

// Registrar agrega un producto nuevo. Falla si el código ya existe.
func (b *Bodega) Registrar(p *Producto) error {
	if p == nil {
		return fmt.Errorf("%w: producto nulo", ErrDatoInvalido)
	}
	if _, existe := b.productos[p.codigo]; existe {
		return fmt.Errorf("%w: %s", ErrDuplicado, p.codigo)
	}
	b.productos[p.codigo] = p
	return nil
}

// Buscar devuelve el producto con ese código o ErrNoEncontrado.
func (b *Bodega) Buscar(codigo string) (*Producto, error) {
	p, ok := b.productos[strings.ToUpper(codigo)]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNoEncontrado, codigo)
	}
	return p, nil
}

// Aplicar actualiza el stock según un Movimiento. Es polimórfico: no le importa
// si recibe una guía de remisión o una nota de devolución, solo usa los
// métodos de la interfaz. Si el stock quedaría negativo, no cambia nada y
// devuelve un *StockInsuficienteError.
func (b *Bodega) Aplicar(m Movimiento) error {
	p, err := b.Buscar(m.CodigoProducto())
	if err != nil {
		return err
	}
	variacion := m.VariacionStock()
	if p.stock+variacion < 0 {
		return &StockInsuficienteError{Codigo: p.codigo, Disponible: p.stock, Solicitado: -variacion}
	}
	p.stock += variacion
	return nil
}

// Productos devuelve todos los productos ordenados por código.
// Se arma un slice porque aquí sí importa el orden (para listar).
func (b *Bodega) Productos() []*Producto {
	lista := make([]*Producto, 0, len(b.productos))
	for _, p := range b.productos {
		lista = append(lista, p)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].codigo < lista[j].codigo })
	return lista
}

// StockBajo devuelve los productos con stock menor al mínimo indicado.
func (b *Bodega) StockBajo(minimo int) []*Producto {
	var bajos []*Producto
	for _, p := range b.Productos() {
		if p.stock < minimo {
			bajos = append(bajos, p)
		}
	}
	return bajos
}
