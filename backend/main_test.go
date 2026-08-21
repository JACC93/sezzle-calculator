package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEvalExpresionExhaustivo(t *testing.T) {
	tests := []struct {
		nombre    string
		expresion string
		esperado  float64
		hasError  bool
	}{
		{"Suma y resta compuestas", "1 + 2 - 3 + 4", 4, false},
		{"Multiplicación y división", "10 × 2 ÷ 4", 5, false},
		{"Potencia", "2 ^ 3", 8, false},
		{"Porcentaje", "50 % 10", 5, false},
		{"Espacios irregulares", "  5   +   5 ", 10, false},
		{"Error: Expresión vacía", "", 0, true},
		{"Error: Primer token inválido", "abc + 2", 0, true},
		{"Error: Segundo token inválido", "2 + xyz", 0, true},
		{"Error: Operador no soportado", "5 $ 2", 0, true},
		{"Error: División por cero", "10 ÷ 0", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.nombre, func(t *testing.T) {
			res, err := evalExpresion(tt.expresion)
			if (err != nil) != tt.hasError {
				t.Fatalf("evalExpresion(%q) error inesperado: %v", tt.expresion, err)
			}
			if !tt.hasError && res != tt.esperado {
				t.Errorf("evalExpresion(%q) = %v; esperado %v", tt.expresion, res, tt.esperado)
			}
		})
	}
}

func TestCalculateHandlerExhaustivo(t *testing.T) {
	tests := []struct {
		nombre       string
		metodo       string
		payload      interface{}
		statusEsper  int
		comprobarErr bool
	}{
		{
			nombre:      "Preflight OPTIONS check",
			metodo:      "OPTIONS",
			payload:     nil,
			statusEsper: http.StatusOK,
		},
		{
			nombre:      "Método no permitido (GET)",
			metodo:      "GET",
			payload:     nil,
			statusEsper: http.StatusMethodNotAllowed,
		},
		{
			nombre:      "JSON malformado",
			metodo:      "POST",
			payload:     "invalid json",
			statusEsper: http.StatusBadRequest,
		},
		{
			nombre:      "Evaluación de expresión válida",
			metodo:      "POST",
			payload:     CalcRequest{Expresion: "10 + 20"},
			statusEsper: http.StatusOK,
		},
		{
			nombre:       "Evaluación de expresión con error",
			metodo:       "POST",
			payload:      CalcRequest{Expresion: "10 / 0"},
			statusEsper:  http.StatusBadRequest,
			comprobarErr: true,
		},
		{
			nombre:      "Operación individual: Raíz válida",
			metodo:      "POST",
			payload:     CalcRequest{Numero1: 16, Operacion: "sqrt"},
			statusEsper: http.StatusOK,
		},
		{
			nombre:       "Operación individual: Raíz de negativo",
			metodo:      "POST",
			payload:     CalcRequest{Numero1: -4, Operacion: "sqrt"},
			statusEsper:  http.StatusBadRequest,
			comprobarErr: true,
		},
		{
			nombre:      "Operaciones fallback: Resta y Multiplicación",
			metodo:      "POST",
			payload:     CalcRequest{Numero1: 10, Numero2: 5, Operacion: "-"},
			statusEsper: http.StatusOK,
		},
		{
			nombre:       "Operaciones fallback: División por cero",
			metodo:       "POST",
			payload:      CalcRequest{Numero1: 10, Numero2: 0, Operacion: "divide"},
			statusEsper:  http.StatusBadRequest,
			comprobarErr: true,
		},
		{
			nombre:       "Operación no soportada",
			metodo:       "POST",
			payload:      CalcRequest{Numero1: 10, Numero2: 2, Operacion: "invalida"},
			statusEsper:  http.StatusBadRequest,
			comprobarErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.nombre, func(t *testing.T) {
			var body []byte
			if str, ok := tt.payload.(string); ok {
				body = []byte(str)
			} else if tt.payload != nil {
				body, _ = json.Marshal(tt.payload)
			}

			req := httptest.NewRequest(tt.metodo, "/api/calculate", bytes.NewBuffer(body))
			rr := httptest.NewRecorder()

			calculateHandler(rr, req)

			if rr.Code != tt.statusEsper {
				t.Errorf("Status incorrecto: obtuvo %v esperado %v", rr.Code, tt.statusEsper)
			}

			if tt.comprobarErr {
				var res CalcResponse
				json.NewDecoder(rr.Body).Decode(&res)
				if res.Error == "" {
					t.Errorf("Se esperaba un mensaje de error en la respuesta y llegó vacío")
				}
			}
		})
	}
}