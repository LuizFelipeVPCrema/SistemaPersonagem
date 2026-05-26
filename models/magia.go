package models

type TipoMagia string

const (
	TipoMagiaMagia  TipoMagia = "magia"
	TipoMagiaRitual TipoMagia = "ritual"
	TipoMagiaPoder  TipoMagia = "poder_sobrenatural"
)

type Magia struct {
	ID      int64 `json:"id"`
	FichaID int64 `json:"ficha_id"`

	Nome      string    `json:"nome"`
	Tipo      TipoMagia `json:"tipo"`
	Descricao string    `json:"descricao"`

	CirculoOuNivel int    `json:"circulo_ou_nivel"`
	Elemento       string `json:"elemento,omitempty"`
	Escola         string `json:"escola,omitempty"`

	Custo       string `json:"custo"`
	Execucao    string `json:"execucao"`
	Alcance     string `json:"alcance"`
	Alvo        string `json:"alvo"`
	Duracao     string `json:"duracao"`
	Resistencia string `json:"resistencia"`

	Ordem int `json:"ordem"`
}
