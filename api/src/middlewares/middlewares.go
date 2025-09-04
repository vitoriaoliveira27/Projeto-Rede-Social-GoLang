package middlewares

import (
	"api/src/autenticacao"
	"fmt"
	"log"
	"net/http"
)

// Logger é um middleware que registra o método e a URL de cada requisição recebida
func Logger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Método: %s, URL: %s\n", r.Method, r.URL.Path)
		next(w, r)
	}
}

// Autenticar é um middleware que autentica o usuário antes de permitir o acesso a uma rota protegida
func Autenticar(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if erro := autenticacao.ValidarToken(r); erro != nil {
			http.Error(w, fmt.Sprintf("Erro ao validar o token: %s", erro.Error()), http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
