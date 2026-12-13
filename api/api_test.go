package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// pedir hace una solicitud al handler SIN levantar un servidor real:
// httptest.NewRecorder guarda la respuesta en memoria. Si destino no es nil,
// decodifica el JSON de la respuesta ahí.
func pedir(t *testing.T, h http.Handler, metodo, ruta, usuario, cuerpo string, destino any) int {
	t.Helper()
	var body *bytes.Reader
	if cuerpo == "" {
		body = bytes.NewReader(nil)
	} else {
		body = bytes.NewReader([]byte(cuerpo))
	}
	req := httptest.NewRequest(metodo, ruta, body)
	req.Header.Set("Content-Type", "application/json")
	if usuario != "" {
		req.Header.Set("X-Usuario", usuario)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if destino != nil {
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("%s %s: Content-Type = %q, se esperaba application/json", metodo, ruta, ct)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), destino); err != nil {
			t.Fatalf("%s %s: respuesta no es JSON válido: %v\n%s", metodo, ruta, err, rec.Body.String())
		}
	}
	return rec.Code
}

const admin = CedulaAdmin

// proformaAprobada deja lista PF-0001 (120 DL-12W + 30 TL-40W, aprobada).
func proformaAprobada(t *testing.T, h http.Handler) {
	t.Helper()
	pasos := []struct{ ruta, cuerpo string }{
		{"/api/proformas", `{"ruc":"1790012345001","proyecto":"Torre Norte"}`},
		{"/api/proformas/PF-0001/items", `{"codigo":"DL-12W","unidades":120}`},
		{"/api/proformas/PF-0001/items", `{"codigo":"TL-40W","unidades":30}`},
		{"/api/proformas/PF-0001/aprobar", ``},
	}
	for _, p := range pasos {
		if c := pedir(t, h, "POST", p.ruta, admin, p.cuerpo, nil); c >= 300 {
			t.Fatalf("POST %s → %d", p.ruta, c)
		}
	}
}

// Una prueba por servicio: método, ruta, usuario, cuerpo y código esperado.
// Cubre el caso feliz y los errores principales de cada uno.
func TestServicios(t *testing.T) {
	casos := []struct {
		nombre, metodo, ruta, usuario, cuerpo string
		codigo                                int
	}{
		// Estado
		{"estado", "GET", "/api/estado", "", "", 200},
		// Inventario
		{"listar productos", "GET", "/api/productos", "", "", 200},
		{"obtener producto", "GET", "/api/productos/dl-12w", "", "", 200},
		{"producto inexistente", "GET", "/api/productos/NADA", "", "", 404},
		{"crear producto", "POST", "/api/productos", admin, `{"codigo":"PN-01","descripcion":"Panel 60x60","precio":55,"stock":40}`, 201},
		{"crear producto duplicado", "POST", "/api/productos", admin, `{"codigo":"DL-12W","descripcion":"x","precio":1,"stock":1}`, 409},
		{"crear producto precio negativo", "POST", "/api/productos", admin, `{"codigo":"X","descripcion":"x","precio":-1,"stock":1}`, 400},
		{"crear producto sin X-Usuario", "POST", "/api/productos", "", `{"codigo":"X","descripcion":"x","precio":1,"stock":1}`, 401},
		{"operaciones no crea productos", "POST", "/api/productos", CedulaOperaciones, `{"codigo":"X","descripcion":"x","precio":1,"stock":1}`, 403},
		{"crear producto usuario inexistente", "POST", "/api/productos", "9999999999", `{}`, 403},
		{"crear producto JSON roto", "POST", "/api/productos", admin, `{"codigo":`, 400},
		{"crear producto campo desconocido", "POST", "/api/productos", admin, `{"codigo":"X","precioo":3}`, 400},
		{"actualizar precio", "PUT", "/api/productos/DL-12W", admin, `{"precio":19.90}`, 200},
		{"actualizar sin campos", "PUT", "/api/productos/DL-12W", admin, `{}`, 400},
		{"actualizar stock no permitido", "PUT", "/api/productos/DL-12W", admin, `{"stock":999}`, 400},
		// Clientes
		{"listar clientes", "GET", "/api/clientes", "", "", 200},
		{"obtener cliente", "GET", "/api/clientes/1790012345001", "", "", 200},
		{"crear cliente", "POST", "/api/clientes", admin, `{"ruc":"0990000000001","razon_social":"Costa S.A.","correo":"pagos@costa.ec"}`, 201},
		{"crear cliente RUC inválido", "POST", "/api/clientes", admin, `{"ruc":"123","razon_social":"X","correo":"a@b.ec"}`, 400},
		{"bodega no crea clientes", "POST", "/api/clientes", CedulaBodega, `{"ruc":"0990000000001","razon_social":"X","correo":"a@b.ec"}`, 403},
		// Usuarios
		{"listar usuarios", "GET", "/api/usuarios", "", "", 200},
		{"crear usuario", "POST", "/api/usuarios", admin, `{"cedula":"1100000000","nombre":"David","rol":"operaciones"}`, 201},
		{"crear usuario rol inválido", "POST", "/api/usuarios", admin, `{"cedula":"1100000001","nombre":"X","rol":"jefe"}`, 400},
		{"desactivarse a sí mismo", "DELETE", "/api/usuarios/" + admin, admin, "", 400},
		// Proformas
		{"listar proformas", "GET", "/api/proformas", "", "", 200},
		{"crear proforma cliente inexistente", "POST", "/api/proformas", admin, `{"ruc":"0000000000001","proyecto":"X"}`, 404},
		{"proforma inexistente", "GET", "/api/proformas/PF-9999", "", "", 404},
		// Reportes
		{"stock bajo", "GET", "/api/reportes/stock-bajo?minimo=60", "", "", 200},
		{"stock bajo parámetro inválido", "GET", "/api/reportes/stock-bajo?minimo=abc", "", "", 400},
		// Método no permitido (lo resuelve ServeMux)
		{"método no permitido", "PATCH", "/api/productos", admin, "", 405},
	}
	h := NewSistemaDemo().Handler()
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := pedir(t, h, c.metodo, c.ruta, c.usuario, c.cuerpo, nil); got != c.codigo {
				t.Errorf("%s %s → %d, se esperaba %d", c.metodo, c.ruta, got, c.codigo)
			}
		})
	}
}

func TestRespuestaJSONDeProducto(t *testing.T) {
	h := NewSistemaDemo().Handler()
	var p ProductoJSON
	pedir(t, h, "GET", "/api/productos/DL-12W", "", "", &p)
	quiere := ProductoJSON{Codigo: "DL-12W", Descripcion: "Downlight LED 12W 3000K", Precio: 18.5, Stock: 200}
	if p != quiere {
		t.Errorf("producto = %+v, se esperaba %+v", p, quiere)
	}
}

func TestListasVaciasSonArreglosNoNull(t *testing.T) {
	h := NewSistema().Handler()
	req := httptest.NewRequest("GET", "/api/proformas", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("lista vacía = %s, se esperaba []", got)
	}
}

func TestStockInsuficienteDevuelveFaltante(t *testing.T) {
	h := NewSistemaDemo().Handler()
	pedir(t, h, "POST", "/api/proformas", admin, `{"ruc":"1790012345001","proyecto":"Bodega Sur"}`, nil)
	pedir(t, h, "POST", "/api/proformas/PF-0001/items", admin, `{"codigo":"DR-60","unidades":40}`, nil)
	pedir(t, h, "POST", "/api/proformas/PF-0001/aprobar", admin, "", nil)

	var e ErrorJSON
	codigo := pedir(t, h, "POST", "/api/proformas/PF-0001/entregas", admin,
		`{"codigo":"DR-60","unidades":40,"responsable":"Residente"}`, &e)
	if codigo != http.StatusUnprocessableEntity {
		t.Fatalf("código %d, se esperaba 422", codigo)
	}
	if e.Faltante == nil || e.Faltante.AComprar != 25 {
		t.Fatalf("faltante = %+v, se esperaba a_comprar=25", e.Faltante)
	}
}

func TestPermisosLiquidacion(t *testing.T) {
	h := NewSistemaDemo().Handler()
	proformaAprobada(t, h)
	if c := pedir(t, h, "POST", "/api/proformas/PF-0001/liquidacion", CedulaBodega, "", nil); c != 403 {
		t.Errorf("bodega liquida → %d, se esperaba 403", c)
	}
	if c := pedir(t, h, "POST", "/api/proformas/PF-0001/liquidacion", CedulaOperaciones, "", nil); c != 201 {
		t.Errorf("Ana (operaciones) liquida → %d, se esperaba 201", c)
	}
	if c := pedir(t, h, "POST", "/api/proformas/PF-0001/liquidacion", CedulaOperaciones, "", nil); c != 409 {
		t.Errorf("liquidar dos veces → %d, se esperaba 409", c)
	}
}

func TestUsuarioDesactivadoPierdePermisos(t *testing.T) {
	h := NewSistemaDemo().Handler()
	if c := pedir(t, h, "DELETE", "/api/usuarios/"+CedulaBodega, admin, "", nil); c != 200 {
		t.Fatalf("desactivar → %d", c)
	}
	c := pedir(t, h, "POST", "/api/productos", CedulaBodega, `{"codigo":"Z","descripcion":"z","precio":1,"stock":1}`, nil)
	if c != 403 {
		t.Errorf("usuario desactivado crea producto → %d, se esperaba 403", c)
	}
}
