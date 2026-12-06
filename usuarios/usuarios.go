// Package usuarios gestiona al personal interno que usa el sistema
// y los permisos que tiene cada rol.
package usuarios

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Errores centinela del paquete.
var (
	ErrDatoInvalido = errors.New("usuarios: dato inválido")
	ErrDuplicado    = errors.New("usuarios: la cédula ya está registrada")
	ErrNoEncontrado = errors.New("usuarios: usuario no encontrado")
	ErrSinPermiso   = errors.New("usuarios: sin permiso")
)

// Rol es un tipo propio (no un string suelto) para que el compilador
// ayude a no mezclar roles con otros textos.
type Rol string

// Roles válidos del sistema.
const (
	RolAdministrador Rol = "administrador"
	RolVentas        Rol = "ventas"
	RolBodega        Rol = "bodega"
	RolOperaciones   Rol = "operaciones"
)

// permisos indica qué módulos puede usar cada rol (privado: no se modifica desde fuera).
var permisos = map[Rol][]string{
	RolAdministrador: {"inventario", "usuarios", "clientes", "proformas", "entregas", "devoluciones", "liquidacion", "reportes"},
	RolVentas:        {"clientes", "proformas", "reportes"},
	RolBodega:        {"inventario", "entregas", "devoluciones"},
	RolOperaciones:   {"entregas", "devoluciones", "liquidacion", "reportes"},
}

// Valido indica si el rol existe en la tabla de permisos.
func (r Rol) Valido() bool {
	_, ok := permisos[r]
	return ok
}

// ----------------------------------------------------------------- Usuario

// Usuario es una persona del equipo de High Lights que usa el sistema.
type Usuario struct {
	cedula string
	nombre string
	rol    Rol
	activo bool
}

// NewUsuario crea un usuario activo validando cédula, nombre y rol.
func NewUsuario(cedula, nombre string, rol Rol) (*Usuario, error) {
	if !cedulaValida(cedula) {
		return nil, fmt.Errorf("%w: la cédula %q debe tener 10 dígitos", ErrDatoInvalido, cedula)
	}
	u := &Usuario{cedula: cedula, activo: true}
	if err := u.SetNombre(nombre); err != nil {
		return nil, err
	}
	if err := u.SetRol(rol); err != nil {
		return nil, err
	}
	return u, nil
}

// Cedula devuelve la cédula (identificador, no cambia).
func (u *Usuario) Cedula() string { return u.cedula }

// Nombre devuelve el nombre completo.
func (u *Usuario) Nombre() string { return u.nombre }

// Rol devuelve el rol del usuario.
func (u *Usuario) Rol() Rol { return u.rol }

// Activo indica si el usuario puede ingresar al sistema.
func (u *Usuario) Activo() bool { return u.activo }

// SetNombre cambia el nombre; no acepta texto vacío.
func (u *Usuario) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return fmt.Errorf("%w: el nombre es obligatorio", ErrDatoInvalido)
	}
	u.nombre = nombre
	return nil
}

// SetRol cambia el rol; solo acepta roles válidos.
func (u *Usuario) SetRol(rol Rol) error {
	if !rol.Valido() {
		return fmt.Errorf("%w: rol %q no existe", ErrDatoInvalido, rol)
	}
	u.rol = rol
	return nil
}

// Desactivar bloquea al usuario (por ejemplo, cuando deja la empresa).
func (u *Usuario) Desactivar() { u.activo = false }

// PuedeUsar indica si el usuario está activo y su rol tiene acceso al módulo.
func (u *Usuario) PuedeUsar(modulo string) bool {
	if !u.activo {
		return false
	}
	for _, m := range permisos[u.rol] {
		if m == modulo {
			return true
		}
	}
	return false
}

// String implementa fmt.Stringer.
func (u *Usuario) String() string {
	return fmt.Sprintf("%s | %-12s | %s", u.cedula, u.nombre, u.rol)
}

// -------------------------------------------------------------- Directorio

// Directorio guarda los usuarios en un map por cédula (búsqueda directa).
type Directorio struct {
	usuarios map[string]*Usuario
}

// NewDirectorio crea un directorio vacío.
func NewDirectorio() *Directorio {
	return &Directorio{usuarios: make(map[string]*Usuario)}
}

// Registrar agrega un usuario nuevo; falla si la cédula ya existe.
func (d *Directorio) Registrar(u *Usuario) error {
	if _, existe := d.usuarios[u.cedula]; existe {
		return fmt.Errorf("%w: %s", ErrDuplicado, u.cedula)
	}
	d.usuarios[u.cedula] = u
	return nil
}

// Buscar devuelve el usuario con esa cédula o ErrNoEncontrado.
func (d *Directorio) Buscar(cedula string) (*Usuario, error) {
	u, ok := d.usuarios[cedula]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNoEncontrado, cedula)
	}
	return u, nil
}

// Autorizar devuelve nil si el usuario puede usar el módulo, o un error
// que envuelve ErrSinPermiso para que quien llama lo detecte con errors.Is.
func (d *Directorio) Autorizar(cedula, modulo string) error {
	u, err := d.Buscar(cedula)
	if err != nil {
		return err
	}
	if !u.PuedeUsar(modulo) {
		return fmt.Errorf("%w: %s (%s) no puede usar %q", ErrSinPermiso, u.nombre, u.rol, modulo)
	}
	return nil
}

// Listar devuelve los usuarios ordenados por cédula.
func (d *Directorio) Listar() []*Usuario {
	lista := make([]*Usuario, 0, len(d.usuarios))
	for _, u := range d.usuarios {
		lista = append(lista, u)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].cedula < lista[j].cedula })
	return lista
}

// cedulaValida es privada: 10 caracteres, todos dígitos.
func cedulaValida(cedula string) bool {
	if len(cedula) != 10 {
		return false
	}
	for _, r := range cedula {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
