package controllers

import (
	"api/src/autenticacao"
	"api/src/banco"
	"api/src/modelos"
	"api/src/repositorios"
	"api/src/seguranca"
	"encoding/json"
	"io/ioutil"
	"net/http"
)

// Login é responsável por autenticar um usuário na API
func Login(w http.ResponseWriter, r *http.Request) {
	corpoRequisicao, erro := ioutil.ReadAll(r.Body)
	if erro != nil {
		http.Error(w, "Erro ao ler o corpo da requisição: "+erro.Error(), http.StatusUnprocessableEntity)
		return
	}

	var usuario modelos.Usuario
	erro = json.Unmarshal(corpoRequisicao, &usuario)
	if erro != nil {
		http.Error(w, "Erro ao converter o corpo da requisição em JSON: "+erro.Error(), http.StatusBadRequest)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		http.Error(w, "Erro ao conectar com o banco de dados: "+erro.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	repositorio := repositorios.NovoRepositorioDeUsuarios(db)
	usuarioSalvoNoBanco, erro := repositorio.BuscarPorEmail(usuario.Email)
	if erro != nil {
		http.Error(w, "Erro ao conectar com o banco de dados: "+erro.Error(), http.StatusInternalServerError)
		return
	}

	if erro = seguranca.VerificarSenha(usuario.Senha, usuarioSalvoNoBanco.Senha); erro != nil {
		http.Error(w, "Usuário ou senha inválidos", http.StatusUnauthorized)
		return
	}

	token, erro := autenticacao.CriarToken(usuarioSalvoNoBanco.ID)
	if erro != nil {
		http.Error(w, "Erro ao criar o token: "+erro.Error(), http.StatusInternalServerError)
		return
	}
	w.Write([]byte(token))
}
