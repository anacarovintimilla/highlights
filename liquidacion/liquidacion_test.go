package liquidacion

import (
	"errors"
	"math"
	"testing"

	"highlights/clientes"
	"highlights/devoluciones"
	"highlights/entregas"
	"highlights/inventario"
	"highlights/proformas"
)

// Prueba de integración del dominio: cotizar → entregar → devolver → liquidar,
// con los mismos datos de la demostración del AA2.
func TestFlujoCompletoYReglasDeObra(t *testing.T) {
	bodega := inventario.NewBodega()
	dl, _ := inventario.NewProducto("DL-12W", "Downlight", 18.50, 200)
	tl, _ := inventario.NewProducto("TL-40W", "Lineal", 42.00, 80)
	_ = bodega.Registrar(dl)
	_ = bodega.Registrar(tl)
	despacho := entregas.NewDespacho(bodega)
	recepcion := devoluciones.NewRecepcion(bodega, despacho)
	c, _ := clientes.NewCliente("1790012345001", "Andina", "a@andina.ec")
	pf, _ := proformas.NewRegistro().Crear(c, "Torre Norte")
	_ = pf.AgregarItem(dl, 120)
	_ = pf.AgregarItem(tl, 30)

	// Entregar en borrador debe fallar.
	if _, err := despacho.Entregar(pf, "DL-12W", 1, "R"); !errors.Is(err, proformas.ErrEstadoInvalido) {
		t.Fatalf("entregar en borrador: %v", err)
	}
	_ = pf.Aprobar()

	if _, err := despacho.Entregar(pf, "DL-12W", 121, "R"); !errors.Is(err, entregas.ErrExcedePendiente) {
		t.Fatalf("entregar más de lo cotizado: %v", err)
	}
	if _, err := despacho.Entregar(pf, "DL-12W", 120, "R"); err != nil {
		t.Fatal(err)
	}
	if _, err := despacho.Entregar(pf, "TL-40W", 30, "R"); err != nil {
		t.Fatal(err)
	}
	if dl.Stock() != 80 || tl.Stock() != 50 {
		t.Fatalf("stock tras entregas: DL=%d TL=%d", dl.Stock(), tl.Stock())
	}

	if _, err := recepcion.Recibir(pf, "TL-40W", 31, devoluciones.MotivoSobrante); !errors.Is(err, devoluciones.ErrExcedeObra) {
		t.Fatalf("devolver más de lo entregado: %v", err)
	}
	_, _ = recepcion.Recibir(pf, "DL-12W", 10, devoluciones.MotivoSobrante)  // vuelve al stock
	_, _ = recepcion.Recibir(pf, "TL-40W", 2, devoluciones.MotivoDefectuoso) // NO vuelve
	if dl.Stock() != 90 || tl.Stock() != 50 {
		t.Fatalf("stock tras devoluciones: DL=%d (esperado 90) TL=%d (esperado 50)", dl.Stock(), tl.Stock())
	}

	liq, err := NewLiquidacion(pf, despacho, recepcion)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(liq.Liquidado().Total-3692.65) > 0.005 || math.Abs(liq.Diferencia()-309.35) > 0.005 {
		t.Errorf("a facturar %.2f (esperado 3692.65), diferencia %.2f (esperado 309.35)",
			liq.Liquidado().Total, liq.Diferencia())
	}
	if _, err := NewLiquidacion(pf, despacho, recepcion); !errors.Is(err, proformas.ErrEstadoInvalido) {
		t.Errorf("liquidar dos veces: %v", err)
	}
}
