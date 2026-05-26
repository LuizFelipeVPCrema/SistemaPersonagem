package models

type SistemaRPG string

const (
	SistemaOrdemParanormal SistemaRPG = "ordem_paranormal"
	SistemaCallOfCthulhu   SistemaRPG = "call_of_cthulhu"
	SistemaDnD             SistemaRPG = "dnd"
	SistemaTormanta20      SistemaRPG = "tormanta20"
)

func (s SistemaRPG) Valido() bool {
	switch s {
	case SistemaOrdemParanormal,
		SistemaCallOfCthulhu,
		SistemaDnD,
		SistemaTormanta20:
		return true
	default:
		return false
	}
}
