package infra

import (
	"github.com/screamingandmore-cell/webhook-idempotente/domain"
)

type BancoIdempotente struct {
	Historico map[string]bool
}

func (b *BancoIdempotente) EventoJaExistente(idEvento string) bool {
	if _, ok := b.Historico[idEvento]; ok { //VERIFICAR SE O ID DO EVENTO EXISTE NO HISTORICO // OK retorna um booleano indicando a existência do valor true ou false
		return true
	}

	return false
}

func (b *BancoIdempotente) SalvarEvento(a domain.AvisoPagamento) error {
	b.Historico[a.IDEvento] = true // INSERE O ID DO EVENTO NO HISTORICO
	return nil

}
