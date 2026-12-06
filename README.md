# Sistema de Gestión de Proyectos High Lights

Proyecto de la materia **Programación Orientada a Objetos**, Ingeniería en Inteligencia Artificial (UIDE).
Lenguaje: **Go**. Autora: **Ana Caro**.

| Etapa | Contenido | Estado |
|---|---|---|
| Aprendizaje Autónomo 1 | Funciones y paquetes, datos en mapas globales | ✅ |
| **Aprendizaje Autónomo 2** | **Structs, métodos, constructores, encapsulación, errores e interfaces** | ✅ **Esta versión** |
| Evaluación final | Aplicación web con al menos 8 servicios | Pendiente |

## ¿Qué problema resuelve?

High Lights ejecuta proyectos de iluminación: cotiza, despacha luminarias a la obra, recibe sobrantes
y al final factura. Es fácil facturar lo cotizado en lugar de lo que realmente quedó instalado.
El sistema une todo en un solo flujo:

**inventario → usuarios → clientes → proformas → entregas → devoluciones → liquidación → reportes**

## Cómo ejecutarlo

Requisito: Go 1.22 o superior.

```bash
go build ./...    # compila todos los paquetes
go vet ./...      # revisión estática
go run .          # ejecuta la demostración
```

La demostración tiene dos partes:
1. **Flujo completo**: se crea una proforma, se aprueba, se entrega a obra, se reciben devoluciones, se liquida y se imprimen los reportes.
2. **Casos que deben fallar**: se intentan, a propósito, ocho operaciones inválidas y se muestra el error de cada una.

## Estructura del repositorio

```
highlights/
├── go.mod
├── README.md
├── main.go                         ← crea los objetos y los conecta
├── inventario/inventario.go        ← Producto, Bodega, interfaz Movimiento, StockInsuficienteError
├── usuarios/usuarios.go            ← Rol, Usuario, Directorio
├── clientes/clientes.go            ← Cliente, Cartera
├── proformas/proformas.go          ← Estado, Item, Totales, Proforma, Registro
├── entregas/entregas.go            ← GuiaRemision, Despacho
├── devoluciones/devoluciones.go    ← Motivo, NotaDevolucion, Recepcion
├── liquidacion/liquidacion.go      ← Linea, Liquidacion
└── reportes/reportes.go            ← interfaz Documento y reportes
```

Dependencias (sin ciclos):

```
proformas    ──► clientes, inventario
entregas     ──► proformas, inventario
devoluciones ──► entregas, proformas, inventario
liquidacion  ──► proformas, entregas, devoluciones
reportes     ──► inventario, liquidacion
inventario, usuarios, clientes ──► solo biblioteca estándar
```

---

## Decisiones de diseño

### 1. ¿Por qué estas entidades?

Cada **documento o cosa real** del negocio se volvió un struct, y cada **lugar donde se guardan** esas
cosas se volvió otro struct (un "contenedor"):

| Paquete | Entidad (la cosa) | Contenedor (dónde se guarda) | Por qué |
|---|---|---|---|
| inventario | `Producto` | `Bodega` | Una luminaria tiene código, precio y stock; la bodega los agrupa. |
| usuarios | `Usuario` | `Directorio` | Cada persona tiene cédula, nombre y rol. |
| clientes | `Cliente` | `Cartera` | Cada empresa se identifica por su RUC. |
| proformas | `Proforma`, `Item` | `Registro` | La cotización tiene líneas (ítems) y un ciclo de vida. |
| entregas | `GuiaRemision` | `Despacho` | Cada salida a obra es un documento con número. |
| devoluciones | `NotaDevolucion` | `Recepcion` | Cada regreso de obra es un documento con motivo. |
| liquidacion | `Liquidacion`, `Linea` | — | Es el cierre del proyecto: se calcula una sola vez. |

En el AA1 los datos vivían en **mapas globales** de cada paquete (por ejemplo, `precios`, `stock`,
`descripciones` por separado). Ahora cada dato está **dentro de su objeto**, y `main` crea los contenedores
con `NewBodega()`, `NewCartera()`, etc. Así se podrían tener, por ejemplo, dos bodegas distintas, lo que
con variables globales era imposible.

También se crearon **tipos propios** en lugar de `string` sueltos: `usuarios.Rol`,
`proformas.Estado` (con `iota` y método `String()`) y `devoluciones.Motivo`. Así el compilador
evita mezclar, por ejemplo, un estado con un nombre de proyecto.

### 2. De funciones sueltas (AA1) a métodos (AA2)

| AA1 (función) | AA2 (método / constructor) |
|---|---|
| `inventario.RegistrarProducto(codigo, desc, precio, cant)` | `inventario.NewProducto(...)` + `bodega.Registrar(p)` |
| `inventario.ConsultarProducto(codigo)` (devolvía 4 valores) | `bodega.Buscar(codigo)` → `*Producto` con getters |
| `inventario.MoverStock(codigo, cant)` | `bodega.Aplicar(movimiento)` (recibe una interfaz) |
| `inventario.ListarCodigos()` | `bodega.Productos()` / `bodega.StockBajo(min)` |
| `usuarios.RegistrarUsuario(...)` | `usuarios.NewUsuario(...)` + `directorio.Registrar(u)` |
| `usuarios.TienePermiso(cedula, modulo)` (bool) | `usuario.PuedeUsar(modulo)` y `directorio.Autorizar(...)` (error) |
| `clientes.RegistrarCliente(...)` / `BuscarCliente(ruc)` | `clientes.NewCliente(...)` + `cartera.Registrar` / `cartera.Buscar` |
| `proformas.CrearProforma(ruc, nombre)` | `registro.Crear(cliente, nombre)` |
| `proformas.AgregarItem(numero, codigo, u)` | `proforma.AgregarItem(producto, u)` |
| `proformas.AprobarProforma(numero)` | `proforma.Aprobar()` |
| `proformas.CalcularTotal(numero, unidades)` | `proforma.TotalCotizado()` / `proforma.Valorar(unidades)` |
| `entregas.RegistrarEntrega(...)` | `despacho.Entregar(proforma, codigo, u, responsable)` |
| `devoluciones.RegistrarDevolucion(...)` | `recepcion.Recibir(proforma, codigo, u, motivo)` |
| `liquidacion.CalcularLiquidacion` + `CerrarProyecto` | `liquidacion.NewLiquidacion(pf, despacho, recepcion)` |
| `reportes.EstadoProyecto(numero)` | `reportes.EstadoProyecto(liquidacion)` |

Cambio importante: en el AA1 se pasaba el **número** de proforma (un string) y cada paquete lo buscaba en
sus mapas. Ahora se pasa el **objeto** (`*Proforma`, `*Producto`, `*Cliente`). Eso elimina búsquedas
repetidas y errores por escribir mal un número.

### 3. Receptor de valor o de puntero

| Receptor | Dónde | Por qué |
|---|---|---|
| **Puntero** (`*Producto`, `*Proforma`, `*Bodega`…) | Todas las entidades y contenedores | Tienen **setters** o estado que cambia (stock, estado de la proforma, listas de guías). Con receptor de valor, el cambio se haría sobre una copia y se perdería. Por consistencia, sus getters también usan puntero. |
| **Valor** (`Item`, `Estado`, `Rol`, `Motivo`) | Tipos pequeños e inmutables | No se modifican desde sus métodos; copiarlos es barato y seguro. |

Consecuencia que se ve en la demo: como `VariacionStock()` usa receptor puntero, el tipo que cumple
`inventario.Movimiento` es `*GuiaRemision` (no `GuiaRemision`), y por eso se pasan punteros.

### 4. Slice o map

| Estructura | Tipo | Por qué |
|---|---|---|
| `Bodega.productos` | `map[string]*Producto` | Siempre se busca por **código**: acceso directo. |
| `Directorio.usuarios` | `map[string]*Usuario` | Se busca por **cédula**. |
| `Cartera.clientes` | `map[string]*Cliente` | Se busca por **RUC**. |
| `Registro.proformas` | `map[string]*Proforma` | Se busca por **número** (PF-0001). |
| `Proforma.items` | `[]Item` | Importa el **orden** en que se cotizó (como en el documento impreso). |
| `Despacho.guias`, `Recepcion.notas` | `[]*GuiaRemision`, `[]*NotaDevolucion` | Importa el **orden cronológico** de los movimientos. |
| `Liquidacion.lineas` | `[]Linea` | Es un reporte que se imprime en orden. |

Cuando un map se debe listar ordenado (`bodega.Productos()`, `directorio.Listar()`), se pasa a un slice y
se ordena con `sort.Slice`.

### 5. Encapsulación

- **Todos los campos de las entidades son privados** (minúscula). Se leen con getters al estilo Go:
  `Codigo()`, `Precio()`, `RazonSocial()` (sin el prefijo `Get`).
- **Los setters usan receptor puntero y validan**: `SetPrecio` rechaza precios ≤ 0, `SetCorreo` exige `@`,
  `SetRol` solo acepta roles existentes. Los constructores `NewX` **reutilizan los setters** para no repetir
  validaciones.
- **No todo tiene setter, a propósito:**
  - El **stock** no tiene `SetStock`. Solo cambia con `bodega.Aplicar(movimiento)`, es decir, siempre
    respaldado por una guía o una nota. Así nadie puede "inventar" unidades.
  - El **estado** de la proforma solo cambia con `Aprobar()` y `MarcarLiquidada()`, que respetan el orden
    borrador → aprobada → liquidada.
  - Los identificadores (código, RUC, cédula, número) no cambian después de crearse.
- **Se devuelven copias de los slices** (`proforma.Items()`, `liquidacion.Lineas()`) para que quien llama no
  pueda modificar el contenido interno.
- **Excepción justificada:** `Totales` y `Linea` tienen campos públicos porque son **resultados de solo
  lectura** que se entregan como copia; no tienen reglas que proteger.

### 6. Manejo de errores

Todas las operaciones que pueden fallar devuelven `error` y quien las llama lo revisa. Se usan tres técnicas:

1. **Errores centinela** por paquete (`ErrDuplicado`, `ErrNoEncontrado`, `ErrDatoInvalido`,
   `ErrSinPermiso`, `ErrEstadoInvalido`…). Se envuelven con `fmt.Errorf("%w: ...", ErrX)` para agregar
   detalle sin perder el error original, y se detectan con `errors.Is`.
2. **Error personalizado** `inventario.StockInsuficienteError`: es un struct que implementa `Error()` y lleva
   datos (código, disponible, solicitado). Con `errors.As` el programa recupera esos datos y calcula cuántas
   unidades faltan comprar.
3. **Operaciones atómicas**: si una entrega falla por stock, **no** se registra la guía ni avanza la
   numeración. La liquidación calcula todo **antes** de cambiar el estado de la proforma.

En `main`, la función genérica `debe[T]` detiene el programa si falla algo que debía funcionar, y la
función `mostrar` imprime los casos que fallan a propósito.

### 7. Interfaces y polimorfismo

Hay **dos interfaces**, cada una con varias implementaciones. Ninguna se declara con "implements": en Go la
implementación es **implícita**.

**`inventario.Movimiento`**: cualquier documento que mueve stock.

```go
type Movimiento interface {
    CodigoProducto() string
    VariacionStock() int
}
```

| Implementación | `VariacionStock()` |
|---|---|
| `*entregas.GuiaRemision` | `-unidades` (sale de bodega) |
| `*devoluciones.NotaDevolucion` | `+unidades`, o `0` si es defectuoso (no vuelve a la venta) |

`bodega.Aplicar(m Movimiento)` es **un solo método** que funciona con los dos documentos. Si mañana se
agrega un "ajuste por inventario físico", basta con que tenga esos dos métodos.

**`reportes.Documento`**: cualquier documento del proyecto.

```go
type Documento interface {
    Numero() string
    Detalle() string
}
```

La implementan **cuatro tipos de cuatro paquetes distintos**: `*proformas.Proforma`,
`*entregas.GuiaRemision`, `*devoluciones.NotaDevolucion` y `*liquidacion.Liquidacion`.
`reportes.Historial([]Documento)` los recorre todos en un mismo slice y cada uno se describe con su propio
`Detalle()`.

Las interfaces se definen **en el paquete que las usa** (`inventario` usa `Movimiento`, `reportes` usa
`Documento`), no en el que las implementa. Es la costumbre en Go y además evita ciclos de importación.

También se implementan interfaces de la biblioteca estándar: `fmt.Stringer` (`Producto`, `Usuario`,
`Cliente`, `Estado`) y `error` (`StockInsuficienteError`).

---

## Salida de la demostración (resumen)

```
PF-0001 - Oficinas Torre Norte (cliente Constructora Andina S.A.) - estado: liquidada
  Código     Cotiz.  Entreg.  Devuel.     Neto
  DL-12W        120      120       10      110
  TL-40W         30       30        2       28
  Cotizado:  $  4002.00
  A FACTURAR $  3692.65
  Diferencia $   309.35

=== Casos que deben fallar ===
✓ Precio negativo → inventario: dato inválido: el precio de DL-12W debe ser > 0 (recibido -5.00)
✓ Stock insuficiente → entregas: no se emitió la guía para PF-0002: inventario: stock insuficiente de DR-60 (disponible 15, solicitado 40)
   faltan 25 unidades de DR-60 → generar orden de compra
✓ Bodega intenta liquidar → usuarios: sin permiso: Rommel (bodega) no puede usar "liquidacion"
✓ Liquidar dos veces → liquidacion: proformas: operación no permitida en este estado: PF-0001 está liquidada
...
```

## Avance funcional respecto al AA1

Funcionan las 8 funcionalidades definidas en el AA1: inventario, usuarios y permisos, clientes, proformas,
entregas, devoluciones, liquidación y reportes. Además se agregaron:
- Devoluciones por producto **defectuoso** que no regresan al stock.
- Detección de **stock insuficiente** con datos para generar una orden de compra.
- **Historial** de todos los documentos del proyecto.
- Usuarios **desactivables**.

## Alcance

- Datos en memoria; se pierden al cerrar el programa.
- Solo biblioteca estándar (`fmt`, `errors`, `sort`, `strings`, `log`).
- Para la evaluación final, los contenedores (`Bodega`, `Cartera`, `Registro`…) serán la base de los
  servicios web.
