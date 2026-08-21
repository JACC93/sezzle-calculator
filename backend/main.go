package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"net/http"
	"strconv"
	"strings"
)

type CalcRequest struct {
	Expresion string  `json:"expresion"`
	Numero1   float64 `json:"numero1"`
	Numero2   float64 `json:"numero2"`
	Operacion string  `json:"operacion"`
}

type CalcResponse struct {
	Resultado float64 `json:"resultado"`
	Error     string  `json:"error,omitempty"`
}

func evalExpresion(exp string) (float64, error) {
	exp = strings.ReplaceAll(exp, "×", "*")
	exp = strings.ReplaceAll(exp, "÷", "/")
	exp = strings.TrimSpace(exp)

	tokens := strings.Fields(exp)
	if len(tokens) == 0 {
		return 0, fmt.Errorf("expresión vacía")
	}

	total, err := strconv.ParseFloat(tokens[0], 64)
	if err != nil {
		return 0, fmt.Errorf("número inválido: %s", tokens[0])
	}

	for i := 1; i < len(tokens); i += 2 {
		if i+1 >= len(tokens) {
			break
		}
		op := tokens[i]
		nextNum, err := strconv.ParseFloat(tokens[i+1], 64)
		if err != nil {
			return 0, fmt.Errorf("número inválido: %s", tokens[i+1])
		}

		switch op {
		case "+":
			total += nextNum
		case "-":
			total -= nextNum
		case "*":
			total *= nextNum
		case "/":
			if nextNum == 0 {
				return 0, fmt.Errorf("Error división por cero")
			}
			total /= nextNum
		case "^":
			res := 1.0
			for p := 0; p < int(nextNum); p++ {
				res *= total
			}
			total = res
		case "%":
			total = total * (nextNum / 100.0)
		default:
			return 0, fmt.Errorf("operador desconocido: %s", op)
		}
	}

	return total, nil
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req CalcRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(CalcResponse{Error: "JSON inválido"})
		return
	}

	var res CalcResponse

	if req.Expresion != "" {
		resultado, err := evalExpresion(req.Expresion)
		if err != nil {
			res.Error = err.Error()
		} else {
			res.Resultado = resultado
		}
	} else {
		// Compatibilidad con operaciones de 2 términos o raíz
		switch req.Operacion {
		case "add", "+":
			res.Resultado = req.Numero1 + req.Numero2
		case "subtract", "-":
			res.Resultado = req.Numero1 - req.Numero2
		case "multiply", "*", "×":
			res.Resultado = req.Numero1 * req.Numero2
		case "divide", "/", "÷":
			if req.Numero2 == 0 {
				res.Error = "División por cero"
			} else {
				res.Resultado = req.Numero1 / req.Numero2
			}
		case "sqrt":
			if req.Numero1 < 0 {
				res.Error = "Raíz cuadrada de número negativo"
			} else {
				// Cálculo simple de raíz
				x := req.Numero1
				if x == 0 {
					res.Resultado = 0
				} else {
					z := 1.0
					for i := 0; i < 20; i++ {
						z -= (z*z - x) / (2 * z)
					}
					res.Resultado = z
				}
			}
		default:
			res.Error = "Operación no soportada"
		}
	}
	w.Header().Set("Content-Type", "application/json")
	if res.Error != "" {
		w.WriteHeader(http.StatusBadRequest)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	json.NewEncoder(w).Encode(res)
}

func main() {
	http.HandleFunc("/api/calculate", calculateHandler)

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8092"
	}

	log.Printf("Servidor corriendo en el puerto :%s", port)
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, nil))
}

