package inventario

import (
	"errors"
	"testing"
)

// movimientoFalso permite probar Bodega.Aplicar sin depender de otros paquetes:
// cualquier tipo con estos dos métodos cumple la interfaz Movimiento.
type movimientoFalso struct {
	codigo    string
	variacion int
}

func (m movimientoFalso) CodigoProducto() string { return m.codigo }
func (m movimientoFalso) VariacionStock() int    { return m.variacion }

func TestNewProducto(t *testing.T) {
	casos := []struct {
		nombre      string
		codigo      string
		descripcion string
		precio      float64
		stock       int
		quiereError bool
	}{
		{"válido", "dl-12w", "Downlight", 18.5, 10, false},
		{"código vacío", "  ", "Downlight", 18.5, 10, true},
		{"descripción vacía", "DL", "", 18.5, 10, true},
		{"precio cero", "DL", "Downlight", 0, 10, true},
		{"precio negativo", "DL", "Downlight", -5, 10, true},
		{"stock negativo", "DL", "Downlight", 10, -1, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p, err := NewProducto(c.codigo, c.descripcion, c.precio, c.stock)
			if c.quiereError {
				if !errors.Is(err, ErrDatoInvalido) {
					t.Fatalf("se esperaba ErrDatoInvalido, llegó %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if p.Codigo() != "DL-12W" {
				t.Errorf("el código debe guardarse en mayúsculas, quedó %q", p.Codigo())
			}
		})
	}
}

func TestSetPrecioNoCambiaSiEsInvalido(t *testing.T) {
	p, _ := NewProducto("DL", "Downlight", 10, 1)
	if err := p.SetPrecio(-1); err == nil {
		t.Fatal("SetPrecio(-1) debía fallar")
	}
	if p.Precio() != 10 {
		t.Errorf("el precio cambió a %.2f pese al error", p.Precio())
	}
}

func TestBodegaRegistrarDuplicado(t *testing.T) {
	b := NewBodega()
	p, _ := NewProducto("DL", "Downlight", 10, 1)
	if err := b.Registrar(p); err != nil {
		t.Fatal(err)
	}
	if err := b.Registrar(p); !errors.Is(err, ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado, llegó %v", err)
	}
}

func TestBodegaBuscarNoEncontrado(t *testing.T) {
	if _, err := NewBodega().Buscar("NADA"); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado, llegó %v", err)
	}
}

func TestAplicarMovimiento(t *testing.T) {
	b := NewBodega()
	p, _ := NewProducto("DL", "Downlight", 10, 20)
	_ = b.Registrar(p)

	if err := b.Aplicar(movimientoFalso{"DL", -15}); err != nil {
		t.Fatal(err)
	}
	if p.Stock() != 5 {
		t.Fatalf("stock = %d, se esperaba 5", p.Stock())
	}

	// Stock insuficiente: error personalizado con datos, y el stock NO cambia.
	err := b.Aplicar(movimientoFalso{"DL", -8})
	var sinStock *StockInsuficienteError
	if !errors.As(err, &sinStock) {
		t.Fatalf("se esperaba *StockInsuficienteError, llegó %v", err)
	}
	if sinStock.Disponible != 5 || sinStock.Solicitado != 8 {
		t.Errorf("datos del error = %+v", sinStock)
	}
	if p.Stock() != 5 {
		t.Errorf("el stock cambió a %d pese al error", p.Stock())
	}
}

func TestStockBajoOrdenado(t *testing.T) {
	b := NewBodega()
	for _, d := range []struct {
		c string
		s int
	}{{"C", 1}, {"A", 2}, {"B", 100}} {
		p, _ := NewProducto(d.c, "x", 1, d.s)
		_ = b.Registrar(p)
	}
	bajos := b.StockBajo(10)
	if len(bajos) != 2 || bajos[0].Codigo() != "A" || bajos[1].Codigo() != "C" {
		t.Fatalf("StockBajo = %v", bajos)
	}
}
