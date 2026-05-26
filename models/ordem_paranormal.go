package models

type ClasseOrdem string

const (
	ClasseOrdemCombatente   ClasseOrdem = "combatente"
	ClasseOrdemEspecialista ClasseOrdem = "especialista"
	ClasseOrdemOcultista    ClasseOrdem = "ocultista"
)

type ElementoOrdem string

const (
	ElementoSangue       ElementoOrdem = "sangue"
	ElementoMorte        ElementoOrdem = "morte"
	ElementoConhecimento ElementoOrdem = "conhecimento"
	ElementoEnergia      ElementoOrdem = "energia"
	ElementoMedo         ElementoOrdem = "medo"
)

type OrdemParanormalFicha struct {
	FichaID int64 `json:"ficha_id"`

	Origem string      `json:"origem"`
	Classe ClasseOrdem `json:"classe"`
	Trilha string      `json:"trilha"`

	NEX     int    `json:"nex"`
	Patente string `json:"patente"`

	Defesa       int `json:"defesa"`
	Deslocamento int `json:"deslocamento"`

	Protecao string `json:"protecao"`

	LimitePEPorTurno int `json:"limite_pe_por_turno"`

	ElementoAfinidade ElementoOrdem `json:"elemento_afinidade,omitempty"`

	ExposicaoParanormalDescricao string `json:"exposicao_paranormal_descricao,omitempty"`
}

func (o OrdemParanormalFicha) Validar() error {
	if o.NEX < 0 || o.NEX > 100 {
		return ErrValorInvalido
	}

	return nil
}

func NovaFichaOrdemParanormal(nome string, jogador string) Ficha {
	return Ficha{
		Sistema: SistemaOrdemParanormal,
		Nome:    nome,
		Jogador: jogador,
		Status:  StatusFichaAtiva,

		Atributos: []Atributo{
			{
				Codigo:    AtributoForca,
				Nome:      "Força",
				Valor:     1,
				ValorBase: 1,
				Ordem:     1,
			},
			{
				Codigo:    AtributoAgilidade,
				Nome:      "Agilidade",
				Valor:     1,
				ValorBase: 1,
				Ordem:     2,
			},
			{
				Codigo:    AtributoIntelecto,
				Nome:      "Intelecto",
				Valor:     1,
				ValorBase: 1,
				Ordem:     3,
			},
			{
				Codigo:    AtributoPresenca,
				Nome:      "Presença",
				Valor:     1,
				ValorBase: 1,
				Ordem:     4,
			},
			{
				Codigo:    AtributoVigor,
				Nome:      "Vigor",
				Valor:     1,
				ValorBase: 1,
				Ordem:     5,
			},
		},

		Recursos: []Recurso{
			{
				Codigo: RecursoVida,
				Nome:   "Pontos de Vida",
				Atual:  0,
				Maximo: 0,
				Minimo: 0,
				Ordem:  1,
			},
			{
				Codigo: RecursoSanidade,
				Nome:   "Sanidade",
				Atual:  0,
				Maximo: 0,
				Minimo: 0,
				Ordem:  2,
			},
			{
				Codigo: RecursoPontoDeEsforco,
				Nome:   "Pontos de Esforço",
				Atual:  0,
				Maximo: 0,
				Minimo: 0,
				Ordem:  3,
			},
		},

		OrdemParanormal: &OrdemParanormalFicha{
			Classe: ClasseOrdemCombatente,
			NEX:    5,
		},
	}
}
