package domain

type AvisoPagamento struct {
	IDEvento string `json:"id_evento"`
	IDPedido string `json:"id_pedido"`
	Status   string `json:"status"`
}

type RastreadorDeEventos interface {
	EventoJaExistente(idEvento string) bool
	SalvarEvento(v AvisoPagamento) error
}
