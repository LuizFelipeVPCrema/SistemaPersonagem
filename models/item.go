package models

type TipoItem string

const (
	TipoItemGeral      TipoItem = "geral"
	TipoItemArma       TipoItem = "arma"
	TipoItemArmadura   TipoItem = "armadura"
	TipoItemConsumivel TipoItem = "consumivel"
	TipoItemFerramenta TipoItem = "ferramenta"
	TipoItemEspecial   TipoItem = "especial"
)

type Item struct {
	ID      int64 `json:"id"`
	FichaID int64 `json:"ficha_id"`

	Nome      string   `json:"nome"`
	Tipo      TipoItem `json:"tipo"`
	Descricao string   `json:"descricao"`

	Quantidade int `json:"quantidade"`
	Peso       int `json:"peso"`

	Equipado bool `json:"equipado"`

	Dano      string `json:"dano,omitempty"`
	Alcance   string `json:"alcance,omitempty"`
	Categoria string `json:"categoria,omitempty"`
	Espacos   int    `json:"espacos,omitempty"`
	Preco     int    `json:"preco,omitempty"`

	Ordem int `json:"ordem"`
}

func (i Item) EhArma() bool {
	return i.Tipo == TipoItemArma
}

func (i Item) EhConsumivel() bool {
	return i.Tipo == TipoItemConsumivel
}
