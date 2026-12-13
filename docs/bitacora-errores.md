# Bitácora de errores encontrados y cómo se corrigieron

## 1. El JSON de un producto salía vacío: `{}`

**Síntoma.** Al serializar directamente una entidad del AA2:

```go
p, _ := inventario.NewProducto("DL-12W", "Downlight", 18.5, 200)
b, _ := json.Marshal(p)   // → {}
```

**Causa.** Todos los campos de `Producto` son privados (`codigo`, `precio`…) por la encapsulación del AA2,
y `encoding/json` solo serializa campos **exportados**.

**Corrección.** No se rompió la encapsulación. Se creó `api/dto.go` con structs planos de campos públicos y
etiquetas `json:"codigo"`, y funciones `aProductoJSON(p)` que copian los valores usando los getters.

## 2. El servidor se cayó: `fatal error: concurrent map writes`

**Cómo se encontró.** Se ejecutaron las pruebas de concurrencia sobre una versión **sin** el candado
(`sync.RWMutex`): 50 goroutines creando proformas a la vez.

```
fatal error: concurrent map writes
goroutine 8377 [running]:
highlights/proformas.(*Registro).Crear(...)
	proformas/proformas.go:240
highlights/api.(*Sistema).crearProforma(...)
	api/handlers.go:229
```

**Causa.** Varias goroutines escribían al mismo tiempo en `Registro.proformas` (un `map`). En Go esto no es
un error que se pueda atrapar: el **runtime detiene todo el programa**, es decir, se cae el servidor para
todos los usuarios.

**Corrección.** Toda operación que modifica datos toma `s.mu.Lock()` y lo suelta con `defer s.mu.Unlock()`.

## 3. `go test -race`: 14 avisos `DATA RACE` en las entregas, aunque el resultado «salió bien»

**Cómo se encontró.** 100 entregas simultáneas de 1 driver (stock 15), sin candado, repetido 36 veces
(6 por HTTP real y 30 llamando directo al handler). **Sin** `-race` la prueba pasó todas las veces: el stock terminó en 0 y hubo 15 guías. **Con** `-race`:

```
WARNING: DATA RACE
Read at 0x00c00011f298 by goroutine 108:
  highlights/entregas.(*Despacho).Entregado()   entregas/entregas.go:116
  highlights/entregas.(*Despacho).Entregar()    entregas/entregas.go:95
  highlights/api.(*Sistema).registrarEntrega()  api/handlers.go:307
...
```

Los accesos sin proteger estaban en `d.contador++`, `d.guias = append(...)` (entregas.go:108-109) y en
`p.stock += variacion` (bodega).

**Lección.** Los errores de concurrencia son **intermitentes**: que una prueba pase no prueba que el código
sea correcto. En otra ejecución, dos goroutines pueden leer «queda 1 unidad» al mismo tiempo, y las dos
despachar (stock −1) o generar el mismo número de guía. Por eso las pruebas se corren con `-race`.

**Corrección.** `registrarEntrega` toma el candado de escritura **antes** de buscar la proforma y lo suelta
al final, así *revisar pendiente → revisar stock → descontar → numerar guía* ocurre como una sola operación.

## 4. Carrera entre leer y cambiar el precio

**Cómo se encontró.** Prueba `TestConcurrencia_LecturasYEscriturasMezcladas` sin candado:
`-race` reportó lectura de `Producto.precio` (`GET`, inventario.go:83) mientras otra goroutine lo escribía
(`PUT`, handlers.go:101).

**Corrección.** Las consultas también toman candado, pero de **lectura** (`RLock`): muchas lecturas pueden ir a
la vez, pero ninguna se mezcla con una escritura. La conversión a DTO se hace **dentro** del candado para no
copiar un objeto a medio modificar.

## 5. Los mensajes de error mostraban `>` en lugar de `>`

**Síntoma.** Al probar con curl:
`{"error":"inventario: dato inválido: el precio de X debe ser > 0"}`

**Causa.** `json.Encoder` escapa `<`, `>` y `&` por defecto (pensado para incrustar JSON en HTML).

**Corrección.** `enc.SetEscapeHTML(false)` en `responder`. Ahora: `"... debe ser > 0"`.

## 6. `gofmt` marcó un archivo sin formato

`gofmt -l .` listó `api/respuestas.go`: las columnas del bloque `var ( ... )` de errores no estaban alineadas.
Se corrigió con `gofmt -w .` y desde entonces se ejecuta `gofmt -l . && go vet ./...` antes de cada commit.
