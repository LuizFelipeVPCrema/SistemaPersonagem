package models

import "time"

type StatusFicha string

const (
	StatusFichaAtiva      StatusFicha = "ativa"
	StatusFichaArquivada  StatusFicha = "arquivada"
	StatusFichaMorta      StatusFicha = "morta"
	StatusFichaDesativada StatusFicha = "desativada"
)

type Ficha struct {
	ID int64 `json:"id"`

	Sistema SistemaRPG `json:"sistema"`

	Nome      string      `json:"nome"`
	Jogador   string      `json:"jogador"`
	Conceito  string      `json:"conceito"`
	Descricao string      `json:"descricao"`
	Anotacoes string      `json:"anotacoes"`
	Status    StatusFicha `json:"status"`

	Atributos   []Atributo   `json:"atributos,omitempty"`
	Recursos    []Recurso    `json:"recursos,omitempty"`
	Pericias    []Pericia    `json:"pericias,omitempty"`
	Itens       []Item       `json:"itens,omitempty"`
	Habilidades []Habilidade `json:"habilidades,omitempty"`
	Magias      []Magia      `json:"magias,omitempty"`

	OrdemParanormal *OrdemParanormalFicha `json:"ordem_paranormal,omitempty"`

	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

func (f Ficha) EhSistema(s SistemaRPG) bool {
	return f.Sistema == s
}

func (f Ficha) Validar() error {
	if f.Nome == "" {
		return ErrNomeObrigatorio
	}

	if !f.Sistema.Valido() {
		return ErrSistemaInvalido
	}

	return nil
}
