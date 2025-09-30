package test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Resp é o envelope de resposta usado nos testes.
type Resp struct {
	Code int
	Body []byte
}

// Do executa uma request HTTP contra o router do Gin.
// - method: http.MethodGet / Post / Put / Delete ...
// - path:   "/api/clients" etc.
// - body:   struct/map para JSON (marshal automático). Use nil para sem corpo.
// - headers: headers extras (ex.: {"X-Actor-Type":"user"})
func Do(t *testing.T, r *gin.Engine, method, path string, body any, headers map[string]string) Resp {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return Resp{Code: w.Code, Body: w.Body.Bytes()}
}

// DoRaw permite enviar um corpo já serializado (útil quando quer testar JSON inválido).
func DoRaw(t *testing.T, r *gin.Engine, method, path string, raw []byte, headers map[string]string) Resp {
	t.Helper()
	var reader io.Reader
	if raw != nil {
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return Resp{Code: w.Code, Body: w.Body.Bytes()}
}

// MustJSON faz unmarshal do corpo para o destino e falha o teste se der erro.
func MustJSON(t *testing.T, b []byte, out any) {
	t.Helper()
	require.NoError(t, json.Unmarshal(b, out))
}

// JSONEq compara JSON sem depender de ordem de campos (útil p/ asserts).
func JSONEq(t *testing.T, expected string, got []byte) {
	t.Helper()
	require.JSONEq(t, expected, string(got))
}
