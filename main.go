package main

import (
	"log"
	"net/http"

	"github.com/screamingandmore-cell/webhook-idempotente/infra"
	"github.com/screamingandmore-cell/webhook-idempotente/usecase"
)

func main() {

	meuBanco := &infra.BancoIdempotente{Historico: make(map[string]bool)}
	processador := &usecase.ProcessadorDeWebhook{Banco: meuBanco}
	http.HandleFunc("/webhook", processador.HandleWebhook)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
