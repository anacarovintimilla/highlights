# Sistema de Gestión de Proyectos High Lights

Proyecto de la materia **Programación Orientada a Objetos**, Ingeniería en Inteligencia Artificial (UIDE).
Lenguaje: **Go**. Autora: **Ana Carolina Vintimilla (Ana Caro)**. Fecha: **13 de diciembre de 2026**.

| Etapa | Contenido | Estado |
|---|---|---|
| Aprendizaje Autónomo 1 | Funciones y paquetes, datos en mapas globales | ✅ |
| Aprendizaje Autónomo 2 | Structs, métodos, constructores, encapsulación, errores e interfaces | ✅ |
| **Evaluación final** | **Servicios web JSON (24), concurrencia segura y pruebas** | ✅ **Esta versión** |

## ¿Qué problema resuelve?

High Lights ejecuta proyectos de iluminación: cotiza, despacha luminarias a la obra, recibe sobrantes
y al final factura. Es fácil facturar lo cotizado en lugar de lo que realmente quedó instalado.
El sistema une todo en un solo flujo:

**inventario → usuarios → clientes → proformas → entregas → devoluciones → liquidación → reportes**

**Objetivo de esta etapa:** exponer el mismo sistema del AA2 como **servicios web que reciben y responden
JSON**, sin cambiar su lógica, atendiendo **varias solicitudes a la vez sin corromper los datos** y con
**pruebas documentadas**.

## Cómo ejecutarlo

Requisito: Go 1.22 o superior (se usan las rutas `"GET /api/productos/{codigo}"` de `http.ServeMux`).
Solo biblioteca estándar.

```bash
go build ./...                      # compila todos los paquetes
go vet ./...                        # revisión estática
go run .                            # servidor web en http://localhost:9090
go test ./...                       # todas las pruebas
go test -race ./...                 # las mismas, con el detector de carreras
go test -v -run Aceptacion ./api    # escenarios de aceptación, paso a paso
go run ./cmd/carga -n 200           # (con el servidor corriendo) 400 solicitudes simultáneas
go run ./cmd/demo                   # la demostración por consola del AA2, sin cambios
```

> En Windows, `go test -race` necesita un compilador de C (gcc, por ejemplo con MSYS2 o TDM-GCC).
> Sin él, `go test ./...` funciona igual.

Para probar los servicios a mano: abrir **`pruebas.http`** en VS Code con la extensión **REST Client**
y hacer clic en *Send Request* sobre cada solicitud, en orden.

### Datos de la demostración

Son los mismos datos base de `main` en el AA2, más un administrador:

| Tipo | Datos |
|---|---|
| Usuarios | `0102030405` Ana Caro (operaciones) · `1712345678` Rommel (bodega) · `1799999999` Administrador |
| Productos | `DL-12W` Downlight LED 12W $18.50 ×200 · `TL-40W` Lineal LED 40W $42.00 ×80 · `DR-60` Driver 0-10V $35.00 ×15 |
| Cliente | `1790012345001` Constructora Andina S.A. |

¿Por qué un administrador? En el AA2, `main` creaba usuarios, clientes y proformas directamente. En la web,
toda operación que cambia datos pasa por `Directorio.Autorizar` con la cédula de la cabecera `X-Usuario`, y
ni operaciones ni bodega tienen permiso para crear proformas. Las consultas `GET` son libres.

## Estructura del repositorio

```
highlights/
├── go.mod
├── README.md
├── main.go                         ← crea el Sistema y arranca el servidor web
├── api/                            ← NUEVO: capa web
│   ├── sistema.go                  ← Sistema: los contenedores del AA2 + sync.RWMutex
│   ├── servidor.go                 ← rutas y middleware (permisos y registro)
│   ├── handlers.go                 ← los 24 servicios
│   ├── dto.go                      ← structs JSON con etiquetas json:"..."
│   ├── respuestas.go               ← leer/escribir JSON, error → código HTTP
│   ├── api_test.go                 ← cada servicio con httptest
│   ├── aceptacion_test.go          ← escenarios de usuario
│   └── concurrencia_test.go        ← solicitudes simultáneas (go test -race)
├── inventario/inventario.go        ← Producto, Bodega, interfaz Movimiento, StockInsuficienteError
├── usuarios/usuarios.go            ← Rol, Usuario, Directorio
├── clientes/clientes.go            ← Cliente, Cartera
├── proformas/proformas.go          ← Estado, Item, Totales, Proforma, Registro
├── entregas/entregas.go            ← GuiaRemision, Despacho
├── devoluciones/devoluciones.go    ← Motivo, NotaDevolucion, Recepcion
├── liquidacion/liquidacion.go      ← Linea, Liquidacion
├── reportes/reportes.go            ← interfaz Documento y reportes
├── */*_test.go                     ← NUEVO: pruebas unitarias de cada paquete
├── cmd/demo/main.go                ← la demostración por consola del AA2
├── cmd/carga/main.go               ← NUEVO: generador de carga concurrente
├── pruebas.http                    ← NUEVO: solicitudes para REST Client
└── docs/
    ├── diagrama-clases.png         ← diagrama de clases (también .svg y .dot)
    └── bitacora-errores.md         ← errores encontrados y cómo se corrigieron
```

Dependencias (sin ciclos): las mismas del AA2, más `api`, que depende de todos y de quien nadie depende.

```
api          ──► los 8 paquetes del dominio
proformas    ──► clientes, inventario
entregas     ──► proformas, inventario
devoluciones ──► entregas, proformas, inventario
liquidacion  ──► proformas, entregas, devoluciones
reportes     ──► inventario, liquidacion
inventario, usuarios, clientes ──► solo biblioteca estándar
```

---

## Decisiones de diseño

### 1. ¿Por qué estos servicios?

Cada funcionalidad del AA2 se volvió un grupo de servicios, porque cada una corresponde a un área de la empresa
que trabaja por separado:

| # | Funcionalidad | Quién la usa | Servicios |
|---|---|---|---|
| 1 | Inventario | Bodega, ventas | `GET /api/productos` · `GET /api/productos/{codigo}` · `POST /api/productos` · `PUT /api/productos/{codigo}` |
| 2 | Clientes | Ventas | `GET /api/clientes` · `GET /api/clientes/{ruc}` · `POST /api/clientes` |
| 3 | Usuarios y permisos | Administración | `GET /api/usuarios` · `POST /api/usuarios` · `DELETE /api/usuarios/{cedula}` |
| 4 | Proformas | Ventas | `GET /api/proformas` · `GET /api/proformas/{numero}` · `POST /api/proformas` · `POST /api/proformas/{numero}/items` · `POST /api/proformas/{numero}/aprobar` |
| 5 | Entregas a obra | Bodega | `GET` y `POST /api/proformas/{numero}/entregas` |
| 6 | Devoluciones | Bodega, obra | `GET` y `POST /api/proformas/{numero}/devoluciones` |
| 7 | Liquidación | Operaciones | `POST` y `GET /api/proformas/{numero}/liquidacion` |
| 8 | Reportes | Gerencia | `GET /api/proformas/{numero}/historial` · `GET /api/reportes/stock-bajo?minimo=60` |
| — | Estado | — | `GET /api/estado` |

### 2. De métodos (AA2) a servicios web

Igual que en el AA2 cada función del AA1 pasó a ser un método, ahora **cada servicio llama al mismo método
del AA2**. No se reescribió ninguna regla de negocio.

| AA2 (método) | Evaluación final (servicio) |
|---|---|
| `inventario.NewProducto(...)` + `bodega.Registrar(p)` | `POST /api/productos` |
| `bodega.Buscar(codigo)` | `GET /api/productos/{codigo}` |
| `bodega.Productos()` | `GET /api/productos` |
| `producto.SetPrecio` / `SetDescripcion` | `PUT /api/productos/{codigo}` |
| `clientes.NewCliente(...)` + `cartera.Registrar` / `cartera.Buscar` / `cartera.Listar` | `POST` / `GET /api/clientes` |
| `usuarios.NewUsuario(...)` + `directorio.Registrar` / `directorio.Listar` | `POST` / `GET /api/usuarios` |
| `usuario.Desactivar()` | `DELETE /api/usuarios/{cedula}` |
| `directorio.Autorizar(cedula, modulo)` | middleware `conPermiso` (cabecera `X-Usuario`) |
| `registro.Crear(cliente, nombre)` / `registro.Buscar(numero)` | `POST /api/proformas` / `GET /api/proformas/{numero}` |
| `proforma.AgregarItem(producto, u)` | `POST /api/proformas/{numero}/items` |
| `proforma.Aprobar()` | `POST /api/proformas/{numero}/aprobar` |
| `despacho.Entregar(pf, codigo, u, responsable)` / `despacho.Guias(numero)` | `POST` / `GET /api/proformas/{numero}/entregas` |
| `recepcion.Recibir(pf, codigo, u, motivo)` / `recepcion.Notas(numero)` | `POST` / `GET /api/proformas/{numero}/devoluciones` |
| `liquidacion.NewLiquidacion(pf, despacho, recepcion)` | `POST /api/proformas/{numero}/liquidacion` |
| `reportes.Documento` (interfaz) | `GET /api/proformas/{numero}/historial` |
| `bodega.StockBajo(min)` | `GET /api/reportes/stock-bajo?minimo=60` |

Cambio importante: en el AA2, `main` creaba los contenedores (`NewBodega()`, `NewCartera()`…) como variables
locales. Ahora los guarda el struct **`Sistema`**, y cada servicio es un **método** de `Sistema`, porque todos
los servicios deben trabajar sobre los mismos objetos.

Al dominio del AA2 solo se le agregó `Registro.Listar()` (para `GET /api/proformas`, igual que `Cartera.Listar`)
y `Registro.Buscar` acepta el número en minúsculas, como ya lo hacía `Bodega.Buscar`.

### 3. JSON: encapsulación y etiquetas

Las entidades del AA2 tienen **todos sus campos privados**, y `encoding/json` solo serializa campos exportados:
`json.Marshal(producto)` devuelve `{}`. Para **no romper la encapsulación**, `api/dto.go` tiene 21 structs
"planos" (DTO) con campos públicos y etiquetas que fijan el nombre en el JSON:

```go
type ProductoJSON struct {
    Codigo      string  `json:"codigo"`
    Descripcion string  `json:"descripcion"`
    Precio      float64 `json:"precio"`
    Stock       int     `json:"stock"`
}
```

Se llenan con los **getters** del AA2 (`aProductoJSON(p)` usa `p.Codigo()`, `p.Precio()`…). Es la misma
excepción justificada que `Totales` y `Linea` en el AA2: son resultados de solo lectura que se entregan como
copia, sin reglas que proteger.

Además:
- `DisallowUnknownFields`: un `"precioo"` mal escrito da 400 en vez de ignorarse.
- El `PUT` de producto **no acepta stock**: en el AA2 el stock no tiene setter y solo cambia con
  `bodega.Aplicar(movimiento)`; en la web, igual.
- Las listas vacías salen como `[]` y no `null`; `omitempty` hace que `faltante` solo aparezca si falta stock.

### 4. Concurrencia

`net/http` atiende **cada solicitud en su propia goroutine**, y todas comparten los maps y slices de los
contenedores del AA2, que no son seguros para uso concurrente. `Sistema` los protege con **un `sync.RWMutex`**:

| Decisión | Por qué |
|---|---|
| `RLock` en las consultas, `Lock` en los cambios | Muchas lecturas pueden ir a la vez; una escritura nunca se mezcla con otra ni con una lectura. |
| **Un solo candado** para todo el sistema | Una entrega lee la proforma, revisa lo despachado y descuenta stock de la bodega. Con un candado la operación completa es atómica y no hay interbloqueo por tomar candados en distinto orden. |
| Leer el JSON **antes** de tomar el candado | El candado se retiene el menor tiempo posible. |
| Convertir a DTO **dentro** del candado | Nadie cambia el objeto mientras se copia. |
| `atomic.Int64` para contar solicitudes | Se incrementa en cada solicitud sin tomar el candado. |
| Canales en `main` y `cmd/carga` | `main` espera Ctrl+C por un canal para apagar con `Shutdown`; la carga cierra un canal para que todas las goroutines arranquen al mismo instante. |

### 5. Manejo de errores

Se reutilizan las tres técnicas del AA2:

1. **Errores centinela** → código HTTP con `errors.Is`, en una sola función (`codigoHTTP`):

   | Código | Cuándo | Error del AA2 |
   |---|---|---|
   | 400 | JSON mal formado o dato inválido | `ErrDatoInvalido` de cada paquete, `ErrJSONInvalido` |
   | 401 | Falta la cabecera `X-Usuario` | `ErrSinUsuario` |
   | 403 | El rol no tiene permiso, o el usuario no existe o está inactivo | `usuarios.ErrSinPermiso` |
   | 404 | No existe | `ErrNoEncontrado`, `ErrNoEncontrada` |
   | 409 | Ya existe, o la proforma ya se liquidó | `ErrDuplicado`, `ErrYaLiquidada` |
   | 422 | La regla de negocio lo impide | `ErrEstadoInvalido`, `ErrExcedePendiente`, `ErrExcedeObra`, `*StockInsuficienteError` |

2. **Error personalizado** `*inventario.StockInsuficienteError`: con `errors.As` se recuperan sus datos y la
   respuesta incluye cuántas unidades faltan comprar:

   ```json
   { "error": "entregas: no se emitió la guía para PF-0002: inventario: stock insuficiente de DR-60 (disponible 15, solicitado 40)",
     "faltante": { "codigo": "DR-60", "disponible": 15, "solicitado": 40, "a_comprar": 25 } }
   ```

3. **Operaciones atómicas**: si una entrega falla, no se emite la guía ni se mueve el stock (AA2), y el `PUT`
   valida todo antes de cambiar algo.

### 6. Interfaces y polimorfismo

- `reportes.Documento`: el servicio de historial junta en un solo `[]reportes.Documento` la proforma, las guías,
  las notas y la liquidación, y cada una se describe con su propio `Detalle()`.
- `inventario.Movimiento`: `bodega.Aplicar` sigue recibiendo guías y notas por igual.
- `http.Handler`: los middleware `conPermiso` y `conRegistro` reciben y devuelven esta interfaz de la
  biblioteca estándar, y `grabadorEstado` **incrusta** `http.ResponseWriter` (composición) y solo redefine
  `WriteHeader`.

---

## Pruebas

```
$ go test -race ./...
ok   highlights/api
ok   highlights/clientes
ok   highlights/inventario
ok   highlights/liquidacion
ok   highlights/proformas
ok   highlights/usuarios
```

29 funciones de prueba, **85 casos** contando subpruebas:

- **Unitarias** (`go test`): constructores y setters que validan, permisos por rol, usuario desactivado,
  numeración sin huecos, precio congelado, copia defensiva de `Items()`, IVA, stock insuficiente con
  `errors.As`, y el flujo completo del dominio con los valores del AA2 (a facturar $3 692,65).
- **Servicios** (`net/http/httptest`): 30 casos con el código esperado (200, 201, 400, 401, 403, 404, 405, 409).
- **Aceptación**: «crear un producto y luego consultarlo», «proyecto completo hasta facturar», «stock
  insuficiente sugiere compra».
- **Concurrencia** (`-race`): 100 entregas simultáneas con 15 en stock → exactamente 15 aceptadas, stock 0,
  guías GR-0001…GR-0015 sin duplicados; 50 proformas simultáneas sin números repetidos; lecturas y escrituras
  mezcladas sin carreras.

Los errores encontrados están en [`docs/bitacora-errores.md`](docs/bitacora-errores.md).

## Salida de la demostración (resumen)

```
$ go run ./cmd/carga -n 200
PF-0001 aprobada: 200 drivers DR-60 cotizados, stock en bodega: 15
Lanzando 200 entregas y 200 consultas AL MISMO TIEMPO…
   200 × consulta → 200 OK
    15 × entrega  → 201 Created
   185 × entrega  → 422 Unprocessable Entity
400 solicitudes en 106ms
Stock final DR-60: 0 (nunca negativo)
Guías emitidas: 15, números únicos: 15
RESULTADO: datos consistentes, sin corrupción
```

## Diagrama de clases

![Diagrama de clases](docs/diagrama-clases.png)

## Avance funcional respecto al AA2

Las 8 funcionalidades del AA2 están disponibles como servicios web. Además se agregaron:
- **Permisos en cada operación** según el rol de quien la pide (en el AA2 solo se revisaba la liquidación).
- **Respuesta con lo que falta comprar** cuando no alcanza el stock.
- **Liquidaciones guardadas** para consultarlas después, y bloqueo de una segunda liquidación (409).
- **Contador de solicitudes** y **log** de cada solicitud con su código y tiempo.
- **Pruebas automatizadas** (el AA2 solo tenía la demostración por consola).

## Alcance

- Datos en memoria; se pierden al apagar el servidor.
- Solo biblioteca estándar (`net/http`, `encoding/json`, `sync`, `sync/atomic`, `testing`, `httptest`…).
- `X-Usuario` identifica al usuario, pero no es autenticación real (no hay contraseña ni token).
