package api

import (
	"net/http"
	"testing"
)

// Pruebas de ACEPTACIÓN: cada una describe lo que hace una persona de
// High Lights, paso a paso, y comprueba lo que ella vería. Cada paso es un
// t.Run, así `go test -v` muestra el escenario como una lista de pasos.

// Escenario 1: «Se registra un producto nuevo y luego se consulta».
func TestAceptacion_CrearProductoYConsultarlo(t *testing.T) {
	h := NewSistemaDemo().Handler()

	t.Run("1. El administrador registra el panel PN-60 con 40 unidades", func(t *testing.T) {
		var p ProductoJSON
		c := pedir(t, h, "POST", "/api/productos", admin,
			`{"codigo":"pn-60","descripcion":"Panel LED 60x60 40W","precio":55.00,"stock":40}`, &p)
		if c != http.StatusCreated || p.Codigo != "PN-60" {
			t.Fatalf("código %d, producto %+v", c, p)
		}
	})
	t.Run("2. Lo consulta por su código y ve los mismos datos", func(t *testing.T) {
		var p ProductoJSON
		pedir(t, h, "GET", "/api/productos/PN-60", "", "", &p)
		if p.Precio != 55 || p.Stock != 40 {
			t.Fatalf("producto = %+v", p)
		}
	})
	t.Run("3. Aparece en el listado general", func(t *testing.T) {
		var lista []ProductoJSON
		pedir(t, h, "GET", "/api/productos", "", "", &lista)
		if len(lista) != 4 {
			t.Fatalf("hay %d productos, se esperaban 4", len(lista))
		}
	})
}

// Escenario 2: «Un proyecto completo, de la cotización a la factura».
func TestAceptacion_ProyectoCompletoHastaFacturar(t *testing.T) {
	h := NewSistemaDemo().Handler()

	t.Run("1. El administrador crea la proforma de Oficinas Torre Norte", func(t *testing.T) {
		var pf ProformaJSON
		pedir(t, h, "POST", "/api/proformas", admin, `{"ruc":"1790012345001","proyecto":"Oficinas Torre Norte"}`, &pf)
		if pf.Numero != "PF-0001" || pf.Estado != "borrador" {
			t.Fatalf("proforma = %+v", pf)
		}
	})
	t.Run("2. Agrega 120 downlights y 30 lineales y la aprueba", func(t *testing.T) {
		pedir(t, h, "POST", "/api/proformas/PF-0001/items", admin, `{"codigo":"DL-12W","unidades":120}`, nil)
		pedir(t, h, "POST", "/api/proformas/PF-0001/items", admin, `{"codigo":"TL-40W","unidades":30}`, nil)
		var pf ProformaJSON
		pedir(t, h, "POST", "/api/proformas/PF-0001/aprobar", admin, "", &pf)
		if pf.Estado != "aprobada" || pf.Totales.Total != 4002 {
			t.Fatalf("estado %s, total %.2f (esperado aprobada, 4002)", pf.Estado, pf.Totales.Total)
		}
	})
	t.Run("3. Bodega despacha todo a la obra", func(t *testing.T) {
		for _, cuerpo := range []string{
			`{"codigo":"DL-12W","unidades":120,"responsable":"Residente de obra"}`,
			`{"codigo":"TL-40W","unidades":30,"responsable":"Residente de obra"}`,
		} {
			if c := pedir(t, h, "POST", "/api/proformas/PF-0001/entregas", CedulaBodega, cuerpo, nil); c != 201 {
				t.Fatalf("entrega → %d", c)
			}
		}
		var p ProductoJSON
		pedir(t, h, "GET", "/api/productos/DL-12W", "", "", &p)
		if p.Stock != 80 {
			t.Fatalf("stock DL-12W = %d, se esperaba 80", p.Stock)
		}
	})
	t.Run("4. Vuelven 10 downlights sobrantes y 2 lineales defectuosos", func(t *testing.T) {
		var n NotaJSON
		pedir(t, h, "POST", "/api/proformas/PF-0001/devoluciones", CedulaBodega,
			`{"codigo":"DL-12W","unidades":10,"motivo":"sobrante"}`, &n)
		if !n.ReingresaStock {
			t.Error("el sobrante debía volver al stock")
		}
		pedir(t, h, "POST", "/api/proformas/PF-0001/devoluciones", CedulaBodega,
			`{"codigo":"TL-40W","unidades":2,"motivo":"defectuoso"}`, &n)
		if n.ReingresaStock {
			t.Error("lo defectuoso NO debía volver al stock")
		}
	})
	t.Run("5. Bodega intenta liquidar y el sistema se lo impide", func(t *testing.T) {
		if c := pedir(t, h, "POST", "/api/proformas/PF-0001/liquidacion", CedulaBodega, "", nil); c != 403 {
			t.Fatalf("código %d, se esperaba 403", c)
		}
	})
	t.Run("6. Ana (operaciones) liquida: se factura lo instalado, no lo cotizado", func(t *testing.T) {
		var l LiquidacionJSON
		pedir(t, h, "POST", "/api/proformas/PF-0001/liquidacion", CedulaOperaciones, "", &l)
		if l.AFacturar.Total != 3692.65 || l.Diferencia != 309.35 {
			t.Fatalf("a facturar %.2f (esperado 3692.65), diferencia %.2f (esperado 309.35)", l.AFacturar.Total, l.Diferencia)
		}
	})
	t.Run("7. El historial muestra los 6 documentos del proyecto en orden", func(t *testing.T) {
		var docs []DocumentoJSON
		pedir(t, h, "GET", "/api/proformas/PF-0001/historial", "", "", &docs)
		quiere := []string{"PF-0001", "GR-0001", "GR-0002", "DV-0001", "DV-0002", "LQ-PF-0001"}
		if len(docs) != len(quiere) {
			t.Fatalf("historial = %+v", docs)
		}
		for i, n := range quiere {
			if docs[i].Numero != n {
				t.Errorf("documento %d = %s, se esperaba %s", i, docs[i].Numero, n)
			}
		}
	})
}

// Escenario 3: «Bodega no puede despachar más de lo que hay; el sistema dice cuánto comprar».
func TestAceptacion_StockInsuficienteSugiereCompra(t *testing.T) {
	h := NewSistemaDemo().Handler()
	pedir(t, h, "POST", "/api/proformas", admin, `{"ruc":"1790012345001","proyecto":"Bodega Sur"}`, nil)
	pedir(t, h, "POST", "/api/proformas/PF-0001/items", admin, `{"codigo":"DR-60","unidades":40}`, nil)
	pedir(t, h, "POST", "/api/proformas/PF-0001/aprobar", admin, "", nil)

	t.Run("1. Bodega intenta despachar 40 drivers y hay 15", func(t *testing.T) {
		var e ErrorJSON
		if c := pedir(t, h, "POST", "/api/proformas/PF-0001/entregas", CedulaBodega,
			`{"codigo":"DR-60","unidades":40,"responsable":"Residente"}`, &e); c != 422 {
			t.Fatalf("código %d", c)
		}
		if e.Faltante == nil || e.Faltante.AComprar != 25 {
			t.Fatalf("faltante = %+v", e.Faltante)
		}
	})
	t.Run("2. El stock sigue intacto y no se emitió ninguna guía", func(t *testing.T) {
		var p ProductoJSON
		pedir(t, h, "GET", "/api/productos/DR-60", "", "", &p)
		var guias []GuiaJSON
		pedir(t, h, "GET", "/api/proformas/PF-0001/entregas", "", "", &guias)
		if p.Stock != 15 || len(guias) != 0 {
			t.Fatalf("stock %d, guías %d", p.Stock, len(guias))
		}
	})
	t.Run("3. Despacha las 15 disponibles y funciona", func(t *testing.T) {
		if c := pedir(t, h, "POST", "/api/proformas/PF-0001/entregas", CedulaBodega,
			`{"codigo":"DR-60","unidades":15,"responsable":"Residente"}`, nil); c != 201 {
			t.Fatalf("código %d", c)
		}
	})
}
