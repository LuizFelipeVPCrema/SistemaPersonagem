package models

type TipoHabilidade string

const (
	TipoHabilidadeGeral       TipoHabilidade = "geral"
	TipoHabilidadeClasse      TipoHabilidade = "classe"
	TipoHabilidadeOrigem      TipoHabilidade = "origem"
	TipoHabilidadeRacial      TipoHabilidade = "racial"
	TipoHabilidadeTrilha      TipoHabilidade = "trilha"
	TipoHabilidadePoder       TipoHabilidade = "poder"
	TipoHabilidadeVantagem    TipoHabilidade = "vantagem"
	TipoHabilidadeDesvantagem TipoHabilidade = "desvantagem"
)

type Habilidade struct {
	ID      int64 `json:"id"`
	FichaID int64 `json:"ficha_id"`

	Nome      string         `json:"nome"`
	Tipo      TipoHabilidade `json:"tipo"`
	Descricao string         `json:"descricao"`

	Fonte string `json:"fonte"`
	Custo string `json:"custo"`
	Ativa bool   `json:"ativa"`

	Ordem int `json:"ordem"`
}
