package proformas

import (
	"errors"
	"math"
	"testing"

	"highlights/clientes"
	"highlights/inventario"
)

func nuevaProforma(t *testing.T) (*Registro, *Proforma, *inventario.Producto) {
	t.Helper()
	c, err := clientes.NewCliente("1790012345001", "Andina", "a@andina.ec")
	if err != nil {
		t.Fatal(err)
	}
	p, err := inventario.NewProducto("DL", "Downlight", 10, 100)
	if err != nil {
		t.Fatal(err)
	}
	r := NewRegistro()
	pf, err := r.Crear(c, "Obra")
	if err != nil {
		t.Fatal(err)
	}
	return r, pf, p
}

func TestNumeracionCorrelativa(t *testing.T) {
	r, pf, _ := nuevaProforma(t)
	pf2, _ := r.Crear(pf.Cliente(), "Otra")
	if pf.Numero() != "PF-0001" || pf2.Numero() != "PF-0002" {
		t.Fatalf("números = %s, %s", pf.Numero(), pf2.Numero())
	}
	// Si falla la creación, el contador no avanza (no quedan huecos).
	if _, err := r.Crear(pf.Cliente(), ""); err == nil {
		t.Fatal("proyecto vacío debía fallar")
	}
	pf3, _ := r.Crear(pf.Cliente(), "Tercera")
	if pf3.Numero() != "PF-0003" {
		t.Errorf("después de un error el número debía ser PF-0003, fue %s", pf3.Numero())
	}
	if lista := r.Listar(); len(lista) != 3 || lista[0].Numero() != "PF-0001" {
		t.Errorf("Listar = %v", lista)
	}
}

func TestAgregarItemSumaUnidadesYCongelaPrecio(t *testing.T) {
	_, pf, p := nuevaProforma(t)
	_ = pf.AgregarItem(p, 10)
	_ = p.SetPrecio(99) // cambia el precio DESPUÉS de cotizar
	_ = pf.AgregarItem(p, 5)
	items := pf.Items()
	if len(items) != 1 || items[0].Unidades() != 15 {
		t.Fatalf("debía haber 1 ítem con 15 unidades: %+v", items)
	}
	if items[0].PrecioUnitario() != 10 {
		t.Errorf("el precio debía quedar congelado en 10, es %.2f", items[0].PrecioUnitario())
	}
}

func TestItemsDevuelveCopia(t *testing.T) {
	_, pf, p := nuevaProforma(t)
	_ = pf.AgregarItem(p, 10)
	copia := pf.Items()
	copia[0] = Item{} // se modifica la copia
	if pf.Unidades("DL") != 10 {
		t.Error("modificar la copia alteró la proforma: se rompió la encapsulación")
	}
}

func TestCicloDeVida(t *testing.T) {
	_, pf, p := nuevaProforma(t)
	if err := pf.Aprobar(); !errors.Is(err, ErrEstadoInvalido) {
		t.Errorf("aprobar sin ítems: se esperaba ErrEstadoInvalido, llegó %v", err)
	}
	if err := pf.MarcarLiquidada(); !errors.Is(err, ErrEstadoInvalido) {
		t.Errorf("liquidar en borrador: se esperaba ErrEstadoInvalido, llegó %v", err)
	}
	_ = pf.AgregarItem(p, 1)
	if err := pf.Aprobar(); err != nil {
		t.Fatal(err)
	}
	if err := pf.AgregarItem(p, 1); !errors.Is(err, ErrEstadoInvalido) {
		t.Errorf("agregar ítem a aprobada: se esperaba ErrEstadoInvalido, llegó %v", err)
	}
	if err := pf.MarcarLiquidada(); err != nil || pf.Estado() != Liquidada {
		t.Errorf("no quedó liquidada: %v", err)
	}
}

func TestTotalesConIVA(t *testing.T) {
	_, pf, p := nuevaProforma(t)
	_ = pf.AgregarItem(p, 10) // 10 × $10 = $100
	tot := pf.TotalCotizado()
	if tot.Subtotal != 100 || math.Abs(tot.IVA-15) > 1e-9 || math.Abs(tot.Total-115) > 1e-9 {
		t.Errorf("totales = %+v, se esperaba 100 / 15 / 115", tot)
	}
	if v := pf.Valorar(map[string]int{"DL": 4}); math.Abs(v.Total-46) > 1e-9 {
		t.Errorf("Valorar(4) total = %.2f, se esperaba 46", v.Total)
	}
}
