package usuarios

import (
	"errors"
	"testing"
)

func TestNewUsuarioValidaciones(t *testing.T) {
	if _, err := NewUsuario("123", "Ana", RolVentas); !errors.Is(err, ErrDatoInvalido) {
		t.Errorf("cédula corta: se esperaba ErrDatoInvalido, llegó %v", err)
	}
	if _, err := NewUsuario("0102030405", "", RolVentas); !errors.Is(err, ErrDatoInvalido) {
		t.Errorf("nombre vacío: se esperaba ErrDatoInvalido, llegó %v", err)
	}
	if _, err := NewUsuario("0102030405", "Ana", Rol("gerente")); !errors.Is(err, ErrDatoInvalido) {
		t.Errorf("rol inexistente: se esperaba ErrDatoInvalido, llegó %v", err)
	}
}

func TestPermisosPorRol(t *testing.T) {
	casos := []struct {
		rol    Rol
		modulo string
		puede  bool
	}{
		{RolAdministrador, "liquidacion", true},
		{RolVentas, "proformas", true},
		{RolVentas, "entregas", false},
		{RolBodega, "entregas", true},
		{RolBodega, "liquidacion", false},
		{RolOperaciones, "liquidacion", true},
		{RolOperaciones, "inventario", false},
	}
	for _, c := range casos {
		u, _ := NewUsuario("0102030405", "X", c.rol)
		if got := u.PuedeUsar(c.modulo); got != c.puede {
			t.Errorf("%s en %q: PuedeUsar = %v, se esperaba %v", c.rol, c.modulo, got, c.puede)
		}
	}
}

func TestDesactivarQuitaPermisos(t *testing.T) {
	d := NewDirectorio()
	u, _ := NewUsuario("0102030405", "Ana", RolAdministrador)
	_ = d.Registrar(u)
	if err := d.Autorizar(u.Cedula(), "inventario"); err != nil {
		t.Fatal(err)
	}
	u.Desactivar()
	if err := d.Autorizar(u.Cedula(), "inventario"); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("usuario inactivo: se esperaba ErrSinPermiso, llegó %v", err)
	}
}
