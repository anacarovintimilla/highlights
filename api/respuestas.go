package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"highlights/clientes"
	"highlights/devoluciones"
	"highlights/entregas"
	"highlights/inventario"
	"highlights/proformas"
	"highlights/usuarios"
)

// Errores centinela del paquete.
var (
	ErrJSONInvalido = errors.New("api: JSON inválido")
	ErrSinUsuario   = errors.New("api: falta la cabecera X-Usuario")
	ErrYaLiquidada  = errors.New("api: la proforma ya tiene liquidación")
	ErrSinLiquidar  = errors.New("api: la proforma aún no se liquida")
	ErrParametro    = errors.New("api: parámetro inválido")
)

// tamanoMaximo limita el cuerpo de cada solicitud (1 MB) para que un cliente
// no pueda agotar la memoria del servidor enviando un JSON enorme.
const tamanoMaximo = 1 << 20

// leerJSON decodifica el cuerpo en destino. Rechaza campos desconocidos
// (ayuda a detectar errores de tipeo como "unidade") y datos extra al final.
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, tamanoMaximo)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return fmt.Errorf("%w: %v", ErrJSONInvalido, err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("%w: el cuerpo debe tener un solo objeto JSON", ErrJSONInvalido)
	}
	return nil
}

// responder escribe cualquier valor como JSON con el código HTTP indicado.
func responder(w http.ResponseWriter, codigo int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // sin esto, ">" sale como "\u003e" en los mensajes de error
	if err := enc.Encode(valor); err != nil {
		log.Printf("api: no se pudo escribir la respuesta: %v", err)
	}
}

// responderError traduce un error del dominio a un código HTTP y un JSON.
// Gracias a los errores centinela del AA2 (errors.Is) y al error
// personalizado StockInsuficienteError (errors.As), la capa web no necesita
// conocer los mensajes: solo el TIPO de error.
func responderError(w http.ResponseWriter, err error) {
	cuerpo := ErrorJSON{Error: err.Error()}
	var sinStock *inventario.StockInsuficienteError
	if errors.As(err, &sinStock) {
		cuerpo.Faltante = &FaltanteJSON{
			Codigo: sinStock.Codigo, Disponible: sinStock.Disponible, Solicitado: sinStock.Solicitado,
			AComprar: sinStock.Solicitado - sinStock.Disponible,
		}
	}
	responder(w, codigoHTTP(err), cuerpo)
}

// codigoHTTP decide el código de estado según el tipo de error.
func codigoHTTP(err error) int {
	var sinStock *inventario.StockInsuficienteError
	switch {
	case errors.Is(err, ErrJSONInvalido), errors.Is(err, ErrParametro),
		errors.Is(err, inventario.ErrDatoInvalido), errors.Is(err, clientes.ErrDatoInvalido),
		errors.Is(err, usuarios.ErrDatoInvalido), errors.Is(err, proformas.ErrDatoInvalido),
		errors.Is(err, entregas.ErrDatoInvalido), errors.Is(err, devoluciones.ErrDatoInvalido):
		return http.StatusBadRequest // 400: el cliente envió datos mal formados
	case errors.Is(err, ErrSinUsuario):
		return http.StatusUnauthorized // 401: no dijo quién es
	case errors.Is(err, usuarios.ErrSinPermiso):
		return http.StatusForbidden // 403: se sabe quién es, pero no puede
	case errors.Is(err, inventario.ErrNoEncontrado), errors.Is(err, clientes.ErrNoEncontrado),
		errors.Is(err, usuarios.ErrNoEncontrado), errors.Is(err, proformas.ErrNoEncontrada),
		errors.Is(err, ErrSinLiquidar):
		return http.StatusNotFound // 404
	case errors.Is(err, inventario.ErrDuplicado), errors.Is(err, clientes.ErrDuplicado),
		errors.Is(err, usuarios.ErrDuplicado), errors.Is(err, ErrYaLiquidada):
		return http.StatusConflict // 409: choca con algo que ya existe
	case errors.As(err, &sinStock), errors.Is(err, proformas.ErrEstadoInvalido),
		errors.Is(err, entregas.ErrExcedePendiente), errors.Is(err, devoluciones.ErrExcedeObra):
		return http.StatusUnprocessableEntity // 422: datos bien formados, pero la regla de negocio lo impide
	}
	return http.StatusInternalServerError // 500: algo que no se esperaba
}
