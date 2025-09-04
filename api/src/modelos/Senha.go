package modelos

// Senha representa a estrutura de senha para atualização
type Senha struct {
	Nova  string `json:"nova"`
	Atual string `json:"atual"`
}
