package usecase

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/screamingandmore-cell/webhook-idempotente/domain"
)

type ProcessadorDeWebhook struct {
	Banco domain.RastreadorDeEventos
}

func (p *ProcessadorDeWebhook) Executar(idEvento, idPedido, status string) error {
	if p.Banco.EventoJaExistente(idEvento) == true {
		fmt.Printf("IGNORADO: O evento %s ja foi processado antes\n", idEvento)
		return nil

	} else {
		Aviso := domain.AvisoPagamento{
			IDEvento: idEvento,
			IDPedido: idPedido,
			Status:   status,
		}
		fmt.Printf("SUCESSO: Processando novo pagamento para o pedido %s\n", Aviso.IDPedido)
		p.Banco.SalvarEvento(Aviso)
	}
	return nil

}

func (p *ProcessadorDeWebhook) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo não permitido", http.StatusMethodNotAllowed)
		return
	}
	var av domain.AvisoPagamento
	err := json.NewDecoder(r.Body).Decode(&av)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	p.Executar(av.IDEvento, av.IDPedido, av.Status)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"mensagem": "Webhook recebido com sucesso!"}`))
}
