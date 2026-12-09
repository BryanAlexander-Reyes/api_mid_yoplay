package test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	beego "github.com/beego/beego/v2/server/web"
)

// Los endpoints que reciben JSON deben rechazar un cuerpo inválido antes de
// contactar los servicios CRUD externos.
func TestMIDRejectsInvalidJSON(t *testing.T) {
	tests := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/creacion-usuario"},
		{http.MethodPost, "/api/enviarcorreoregistro"},
		{http.MethodPost, "/api/verificarcodigocorreo"},
		{http.MethodPost, "/api/torneo"},
		{http.MethodPost, "/api/reglamento"},
		{http.MethodPost, "/api/equipo/registro"},
		{http.MethodPost, "/api/recuperarcontrasena"},
		{http.MethodPut, "/api/cambiarcontrasena"},
		{http.MethodPost, "/api/login"},
		{http.MethodPost, "/api/loginGoogle"},
		{http.MethodPost, "/api/vincularGoogle"},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader("{"))
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()

			beego.BeeApp.Handlers.ServeHTTP(res, req)

			if res.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, se esperaba %d; respuesta: %s", res.Code, http.StatusBadRequest, res.Body.String())
			}
		})
	}
}
