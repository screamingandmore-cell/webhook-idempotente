# 🛡️ Motor de Webhooks Idempotente em Go

Um microsserviço de alta performance focado em resiliência e **Idempotência**, desenvolvido puramente em Go (Golang). 

Este estudo de projeto resolve um dos problemas em arquiteturas distribuídas e integrações de APIs: **o processamento duplicado de eventos** causado por instabilidades de rede e retentativas  automáticas de plataformas externas.

## 🧠 O Problema e a Solução

Plataformas de pagamento e sistemas de mensageria frequentemente disparam o mesmo webhook múltiplas vezes em caso de oscilação na internet. Um backend comum processaria a mesma requisição repetidas vezes.

Este motor implementa o padrão de Idempotência: ele rastreia de forma otimizada os IDs de eventos recebidos. Se um disparo duplicado chegar, o sistema o intercepta, devolve uma resposta de sucesso para acalmar a plataforma de origem, mas **ignora silenciosamente o processamento da regra de negócio**, garantindo a integridade dos dados.

## 🏗️ Arquitetura Limpa

O estudo foi  estruturado pensando em organização , isolando completamente as regras de negócio da infraestrutura externa.

* `domain/`: O coração do sistema. Contém as entidades (Structs) e as Interfaces (contratos) que ditam as regras. Não possui dependências externas.
* `usecase/`: Onde a regra de negócio  é orquestrada. Orquestra as validações antes de acionar a persistência de dados.
* `infra/`: A camada de adaptadores. Implementa o armazenamento (atualmente em memória, via Mapas nativos do Go) respeitando os contratos do domínio.
* `main.go`: O ponto de entrada. Responsável apenas por instanciar as dependências, injetá-las e iniciar o servidor HTTP nativo.

## 🚀 Aplicações Práticas 

Este motor atua como um *middleware* blindado, sendo a porta de entrada ideal para cenários como:
* **Integrações de Pagamento:** Impedir dupla cobrança ou envio duplicado de recibos via Stripe, Mercado Pago, etc.
* **Automação com n8n:** Atuar como um "filtro de segurança" antes de acionar fluxos pesados e integrações de CRM.
* **Agentes de IA e Mensageria:** Receber webhooks de plataformas como a Evolution API (WhatsApp) de forma segura, garantindo que um *lead* (como o agendamento de uma clínica ou imobiliária) não seja processado ou contatado duas vezes por um Agente de IA caso a API de origem oscile.

## 💻 Como Executar

### Pré-requisitos
* Go 1.20+ instalado.
* Postman ou Insomnia para testes de API.

### Passos

1. Clone o repositório:
```bash
git clone https://github.com/screamingandmore-cell/webhook-idempotente.git 
```