package models

type CodigoPericia string

type GrauTreinamento string

const (
	GrauNenhum       GrauTreinamento = "nenhum"
	GrauTreinado     GrauTreinamento = "treinado"
	GrauVeterano     GrauTreinamento = "veterano"
	GrauExpert       GrauTreinamento = "expert"
	GrauEspecialista GrauTreinamento = "especialista"
)

type Pericia struct {
	ID      int64 `json:"id"`
	FichaID int64 `json:"ficha_id"`

	Codigo CodigoPericia `json:"codigo"`
	Nome   string        `json:"nome"`

	AtributoBase CodigoAtributo `json:"atributo_base"`

	ValorBase   int             `json:"valor_base"`
	Bonus       int             `json:"bonus"`
	Penalidade  int             `json:"penalidade"`
	Treinamento GrauTreinamento `json:"treinamento"`

	Ordem int `json:"ordem"`
}

func (p *Pericia) Total() int {
	return p.ValorBase + p.Bonus - p.Penalidade
}
