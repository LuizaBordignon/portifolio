package site

type Area struct{ Nome, Texto string }

// areas é o que faço na DevConnection.
var areas = []Area{
	{"Arquitetura e backend", "Sistemas multi-tenant, APIs e serviços, da modelagem de dados às decisões de arquitetura."},
	{"Filas com Redis", "Processamento assíncrono para gerenciar conexões de jogadores e tratar eventos."},
	{"Tempo real", "Conexão P2P para a comunicação entre jogadores."},
	{"IA com RAG", "Recomendação de produtos, integração e orquestração de LLMs."},
	{"Pagamentos", "Gateways, webhooks do Asaas e da Stripe, assinaturas e cobrança."},
	{"Segurança", "Liderança da frente de segurança do HarmonikaOS, com revisão de RLS. ClamAV, sandbox e CSP em plataformas de jogos."},
	{"Infra e deploy", "VPS, Dokploy, Cloudflare R2, buckets privados e rotinas de backup."},
	{"Testes e performance", "Playwright, mutation testing e otimização de aplicações e infraestrutura."},
}
