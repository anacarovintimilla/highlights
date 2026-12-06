// Programa principal del Sistema de Gestión de Proyectos High Lights.
// main solo crea los objetos y los conecta; la lógica vive en los paquetes.
//
// Parte 1: flujo completo de un proyecto (cotizar, entregar, devolver, liquidar).
// Parte 2: casos que DEBEN fallar, para mostrar el manejo de errores.
package main

import (
	"errors"
	"fmt"
	"log"

	"highlights/clientes"
	"highlights/devoluciones"
	"highlights/entregas"
	"highlights/inventario"
	"highlights/liquidacion"
	"highlights/proformas"
	"highlights/reportes"
	"highlights/usuarios"
)

func main() {
	fmt.Println("Sistema de Gestión High Lights")

	// Objetos del sistema. Despacho y Recepción reciben la misma
	// bodega, así todos trabajan sobre el mismo stock.
	directorio := usuarios.NewDirectorio()
	bodega := inventario.NewBodega()
	cartera := clientes.NewCartera()
	registro := proformas.NewRegistro()
	despacho := entregas.NewDespacho(bodega)
	recepcion := devoluciones.NewRecepcion(bodega, despacho)

	// ---------------------------------------------------------- Datos base
	ana := debe(usuarios.NewUsuario("0102030405", "Ana Caro", usuarios.RolOperaciones))
	rommel := debe(usuarios.NewUsuario("1712345678", "Rommel", usuarios.RolBodega))
	revisar(directorio.Registrar(ana))
	revisar(directorio.Registrar(rommel))

	revisar(bodega.Registrar(debe(inventario.NewProducto("DL-12W", "Downlight LED 12W 3000K", 18.50, 200))))
	revisar(bodega.Registrar(debe(inventario.NewProducto("TL-40W", "Lineal LED 40W 4000K", 42.00, 80))))
	revisar(bodega.Registrar(debe(inventario.NewProducto("DR-60", "Driver 0-10V 60W", 35.00, 15))))

	andina := debe(clientes.NewCliente("1790012345001", "Constructora Andina S.A.", "facturas@andina.ec"))
	revisar(cartera.Registrar(andina))

	// ---------------------------------------------- Parte 1: flujo completo
	fmt.Println("\n 1. Proforma ")
	pf := debe(registro.Crear(andina, "Oficinas Torre Norte"))
	revisar(pf.AgregarItem(debe(bodega.Buscar("DL-12W")), 120))
	revisar(pf.AgregarItem(debe(bodega.Buscar("TL-40W")), 30))
	revisar(pf.Aprobar())
	fmt.Printf("%s creada para %s: %d ítems, total $%.2f, estado %s\n",
		pf.Numero(), pf.Cliente().RazonSocial(), len(pf.Items()), pf.TotalCotizado().Total, pf.Estado())

	fmt.Println("\n 2. Entregas a obra ")
	g1 := debe(despacho.Entregar(pf, "DL-12W", 120, "Residente de obra"))
	g2 := debe(despacho.Entregar(pf, "TL-40W", 30, "Residente de obra"))
	fmt.Println(g1.Numero(), "y", g2.Numero(), "emitidas")

	fmt.Println("\n 3. Devoluciones ")
	d1 := debe(recepcion.Recibir(pf, "DL-12W", 10, devoluciones.MotivoSobrante))
	d2 := debe(recepcion.Recibir(pf, "TL-40W", 2, devoluciones.MotivoDefectuoso))
	fmt.Println(d1.Numero(), "(sobrante, vuelve al stock) y", d2.Numero(), "(defectuoso, no vuelve)")

	fmt.Println("\n 4. Liquidación (requiere permiso) ")
	revisar(directorio.Autorizar(ana.Cedula(), "liquidacion"))
	liq := debe(liquidacion.NewLiquidacion(pf, despacho, recepcion))
	fmt.Print(reportes.EstadoProyecto(liq))
	fmt.Print(reportes.ResumenFacturacion(liq))

	fmt.Println("\n 5. Historial del proyecto (interfaz Documento, polimorfismo) ")
	// Cuatro tipos distintos en el mismo slice: todos cumplen reportes.Documento.
	docs := []reportes.Documento{pf, g1, g2, d1, d2, liq}
	fmt.Print(reportes.Historial(docs))

	fmt.Println("\n 6. Inventario final y stock bajo (< 60) ")
	for _, p := range bodega.Productos() {
		fmt.Println(" ", p)
	}
	fmt.Println("Stock bajo:")
	fmt.Print(reportes.StockBajo(bodega, 60))

	// ------------------------------------- Parte 2: manejo de errores
	fmt.Println("\n *Casos que deben fallar* ")

	// a) Setter que valida: precio negativo.
	dl, _ := bodega.Buscar("DL-12W")
	mostrar("**Precio negativo", dl.SetPrecio(-5))

	// b) Errores predefinidos del paquete con errors.Is: cliente duplicado.
	err := cartera.Registrar(andina)
	mostrar("**Cliente duplicado", err)
	fmt.Println(" es clientes.ErrDuplicado?", errors.Is(err, clientes.ErrDuplicado))

	// c) Datos inválidos en el constructor.
	_, err = clientes.NewCliente("123", "", "sin-correo")
	mostrar("**RUC inválido", err)

	// d) Entregar más de lo cotizado.
	pf2 := debe(registro.Crear(andina, "Bodega Sur"))
	revisar(pf2.AgregarItem(debe(bodega.Buscar("DR-60")), 40)) // se cotizan 40, hay 15
	_, err = despacho.Entregar(pf2, "DR-60", 5, "Residente")
	mostrar("**Entregar con proforma en borrador", err)
	revisar(pf2.Aprobar())
	_, err = despacho.Entregar(pf2, "DR-60", 50, "Residente")
	mostrar("**Entregar más de lo cotizado", err)

	// e) Error personalizado con errors.As: stock insuficiente.
	_, err = despacho.Entregar(pf2, "DR-60", 40, "Residente")
	mostrar("**Stock insuficiente", err)
	var sinStock *inventario.StockInsuficienteError
	if errors.As(err, &sinStock) {
		fmt.Printf("  Faltan %d unidades de %s, se debe generar orden de compra\n",
			sinStock.Solicitado-sinStock.Disponible, sinStock.Codigo)
	}

	// f) Devolver más de lo que está en obra.
	_, err = recepcion.Recibir(pf, "TL-40W", 100, devoluciones.MotivoSobrante)
	mostrar("**Devolver más de lo entregado", err)

	// g) Usuario sin permiso.
	err = directorio.Autorizar(rommel.Cedula(), "liquidacion")
	mostrar("**Bodega intenta liquidar", err)
	fmt.Println(" es usuarios.ErrSinPermiso?", errors.Is(err, usuarios.ErrSinPermiso))

	// h) Liquidar dos veces.
	_, err = liquidacion.NewLiquidacion(pf, despacho, recepcion)
	mostrar("**Liquidar dos veces", err)
}

// debe es una función genérica: si hubo error detiene el programa, si no,
// devuelve el valor. Se usa solo en el flujo que se espera que funcione.
func debe[T any](valor T, err error) T {
	revisar(err)
	return valor
}

// revisar detiene el programa si una operación que debía funcionar falló.
func revisar(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// mostrar imprime el resultado de un caso que debe fallar.
func mostrar(caso string, err error) {
	if err == nil {
		fmt.Printf(" %s: NO falló (revisar)\n", caso)
		return
	}
	fmt.Printf(" %s  %v\n", caso, err)
}
