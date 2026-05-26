package models

type CodigoRecurso string

const (
	RecursoVida                CodigoRecurso = "vida"
	RecursoMana                CodigoRecurso = "mana"
	RecursoStamina             CodigoRecurso = "stamina"
	RecursoSanidade            CodigoRecurso = "sanidade"
	RecursoPontoDeEsforco      CodigoRecurso = "ponto_de_esforco"
	RecursoPontoDeDeterminacao CodigoRecurso = "ponto_de_determinacao"
)

type Recurso struct {
	ID      int64 `json:"id"`
	FichaID int64 `json:"ficha_id"`

	Codigo CodigoRecurso `json:"codigo"`
	Nome   string        `json:"nome"`

	Atual  int `json:"atual"`
	Maximo int `json:"maximo"`
	Minimo int `json:"minimo"`

	Ordem int `json:"ordem"`
}

func (r *Recurso) EstaZerado() bool {
	return r.Atual <= r.Minimo
}

func (r *Recurso) EstaCheio() bool {
	return r.Atual >= r.Maximo
}

func (r *Recurso) Altenar(delta int) {
	r.Atual += delta

	if r.Atual > r.Maximo {
		r.Atual = r.Maximo
	}

	if r.Atual < r.Minimo {
		r.Atual = r.Minimo
	}
}

func (r *Recurso) Gastar(valor int) error {
	if valor < 0 {
		return ErrValorInvalido
	}

	if r.Atual-valor < r.Minimo {
		return ErrRecursoInvalido
	}

	r.Atual -= valor
	return nil
}

func (r *Recurso) Recuperar(valor int) error {
	if valor < 0 {
		return ErrValorInvalido
	}

	r.Atual += valor

	if r.Atual > r.Maximo {
		r.Atual = r.Maximo
	}

	return nil
}
