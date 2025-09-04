package respostas

import (
	"encoding/json"
	"log"
	"net/http"
)

// JSON escreve uma resposta HTTP com o status code e os dados em formato JSON.
func JSON(w http.ResponseWriter, statusCode int, dados interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if dados != nil {
		if err := json.NewEncoder(w).Encode(dados); err != nil {
			log.Fatal("Erro ao encodar dados para JSON:", err)
		}
	}

}

// Erro retorna um erro em formato JSON
func Erro(w http.ResponseWriter, statusCode int, erro error) {
	JSON(w, statusCode, struct {
		Erro string `json:"erro"`
	}{
		Erro: erro.Error(),
	})
}
