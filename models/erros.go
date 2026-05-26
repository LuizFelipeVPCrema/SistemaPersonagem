package models

import "errors"

var (
	ErrNomeObrigatorio = errors.New("nome da ficha é obrigatório")
	ErrSistemaInvalido = errors.New("sistema RPG inválido")
	ErrValorInvalido   = errors.New("valor inválido")
	ErrRecursoInvalido = errors.New("recurso esgotado")
)
