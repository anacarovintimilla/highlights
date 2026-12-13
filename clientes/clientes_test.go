package clientes

import (
	"errors"
	"testing"
)

func TestNewCliente(t *testing.T) {
	casos := []struct {
		nombre, ruc, razon, correo string
		ok                         bool
	}{
		{"válido", "1790012345001", "Andina", "a@andina.ec", true},
		{"RUC corto", "123", "Andina", "a@andina.ec", false},
		{"RUC sin 001", "1790012345002", "Andina", "a@andina.ec", false},
		{"RUC con letras", "17900123450A1", "Andina", "a@andina.ec", false},
		{"razón social vacía", "1790012345001", " ", "a@andina.ec", false},
		{"correo sin arroba", "1790012345001", "Andina", "andina.ec", false},
		{"correo sin punto", "1790012345001", "Andina", "a@andina", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := NewCliente(c.ruc, c.razon, c.correo)
			if c.ok && err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if !c.ok && !errors.Is(err, ErrDatoInvalido) {
				t.Fatalf("se esperaba ErrDatoInvalido, llegó %v", err)
			}
		})
	}
}

func TestCartera(t *testing.T) {
	ca := NewCartera()
	b, _ := NewCliente("1790000000001", "Beta", "b@b.ec")
	a, _ := NewCliente("1790000001001", "Alfa", "a@a.ec")
	_ = ca.Registrar(b)
	_ = ca.Registrar(a)
	if err := ca.Registrar(a); !errors.Is(err, ErrDuplicado) {
		t.Errorf("se esperaba ErrDuplicado, llegó %v", err)
	}
	if _, err := ca.Buscar("0000000000001"); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("se esperaba ErrNoEncontrado, llegó %v", err)
	}
	lista := ca.Listar()
	if len(lista) != 2 || lista[0].RazonSocial() != "Alfa" {
		t.Errorf("Listar debe ordenar por razón social: %v", lista)
	}
}
