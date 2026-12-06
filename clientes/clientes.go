// Package clientes gestiona las empresas a quienes High Lights
// cotiza, entrega y factura proyectos de iluminación.
package clientes

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Errores centinela del paquete.
var (
	ErrDatoInvalido = errors.New("clientes: dato inválido")
	ErrDuplicado    = errors.New("clientes: el RUC ya está registrado")
	ErrNoEncontrado = errors.New("clientes: cliente no encontrado")
)

// ----------------------------------------------------------------- Cliente

// Cliente es una empresa identificada por su RUC.
type Cliente struct {
	ruc         string
	razonSocial string
	correo      string // correo de facturación
}

// NewCliente crea un cliente validando RUC, razón social y correo.
func NewCliente(ruc, razonSocial, correo string) (*Cliente, error) {
	if !rucValido(ruc) {
		return nil, fmt.Errorf("%w: RUC %q (13 dígitos terminados en 001)", ErrDatoInvalido, ruc)
	}
	c := &Cliente{ruc: ruc}
	if err := c.SetRazonSocial(razonSocial); err != nil {
		return nil, err
	}
	if err := c.SetCorreo(correo); err != nil {
		return nil, err
	}
	return c, nil
}

// RUC devuelve el RUC (identificador, no cambia).
func (c *Cliente) RUC() string { return c.ruc }

// RazonSocial devuelve el nombre legal de la empresa.
func (c *Cliente) RazonSocial() string { return c.razonSocial }

// Correo devuelve el correo de facturación.
func (c *Cliente) Correo() string { return c.correo }

// SetRazonSocial cambia la razón social; no acepta texto vacío.
func (c *Cliente) SetRazonSocial(razonSocial string) error {
	razonSocial = strings.TrimSpace(razonSocial)
	if razonSocial == "" {
		return fmt.Errorf("%w: la razón social es obligatoria", ErrDatoInvalido)
	}
	c.razonSocial = razonSocial
	return nil
}

// SetCorreo cambia el correo; validación básica: debe tener "@" y un punto después.
func (c *Cliente) SetCorreo(correo string) error {
	correo = strings.TrimSpace(correo)
	arroba := strings.Index(correo, "@")
	if arroba < 1 || !strings.Contains(correo[arroba:], ".") {
		return fmt.Errorf("%w: correo %q no válido", ErrDatoInvalido, correo)
	}
	c.correo = correo
	return nil
}

// String implementa fmt.Stringer.
func (c *Cliente) String() string {
	return fmt.Sprintf("%s | %s | %s", c.ruc, c.razonSocial, c.correo)
}

// ----------------------------------------------------------------- Cartera

// Cartera guarda los clientes en un map por RUC (búsqueda directa).
type Cartera struct {
	clientes map[string]*Cliente
}

// NewCartera crea una cartera vacía.
func NewCartera() *Cartera {
	return &Cartera{clientes: make(map[string]*Cliente)}
}

// Registrar agrega un cliente nuevo; falla si el RUC ya existe.
func (ca *Cartera) Registrar(c *Cliente) error {
	if _, existe := ca.clientes[c.ruc]; existe {
		return fmt.Errorf("%w: %s", ErrDuplicado, c.ruc)
	}
	ca.clientes[c.ruc] = c
	return nil
}

// Buscar devuelve el cliente con ese RUC o ErrNoEncontrado.
func (ca *Cartera) Buscar(ruc string) (*Cliente, error) {
	c, ok := ca.clientes[ruc]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNoEncontrado, ruc)
	}
	return c, nil
}

// Listar devuelve los clientes ordenados por razón social.
func (ca *Cartera) Listar() []*Cliente {
	lista := make([]*Cliente, 0, len(ca.clientes))
	for _, c := range ca.clientes {
		lista = append(lista, c)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].razonSocial < lista[j].razonSocial })
	return lista
}

// rucValido es privada: 13 dígitos que terminan en "001".
func rucValido(ruc string) bool {
	if len(ruc) != 13 || !strings.HasSuffix(ruc, "001") {
		return false
	}
	for _, r := range ruc {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
