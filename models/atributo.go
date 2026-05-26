package models

type CodigoAtributo string

const (
	AtributoForca     CodigoAtributo = "forca"
	AtributoAgilidade CodigoAtributo = "agilidade"
	AtributoIntelecto CodigoAtributo = "intelecto"
	AtributoPresenca  CodigoAtributo = "presenca"
	AtributoVigor     CodigoAtributo = "vigor"

	AtributoDestreza     CodigoAtributo = "destreza"
	AtributoConstituicao CodigoAtributo = "constituicao"
	AtributoSabedoria    CodigoAtributo = "sabedoria"
	AtributoCarisma      CodigoAtributo = "carisma"
)

type Atributo struct {
	ID      int64 `json:"id"`
	FichaID int64 `json:"ficha_id"`

	Codigo CodigoAtributo `json:"codigo"`
	Nome   string         `json:"nome"`

	Valor       int `json:"valor"`
	ValorBase   int `json:"valor_base"`
	Modificador int `json:"modificador"`

	Ordem int `json:"ordem"`
}

func (a *Atributo) Total() int {
	return a.Valor + a.Modificador
}
