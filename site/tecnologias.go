package site

import "html/template"

// Tecnologia é um cartão da seção Tecnologias. Onde guarda os ids dos
// trabalhos e projetos em que ela foi usada: é por eles que o cartão acende.
type Tecnologia struct {
	Nome  string
	Texto template.HTML
	Onde  []string
}

type GrupoTecnologias struct {
	Nome  string
	Itens []Tecnologia
}

var gruposTecnologias = []GrupoTecnologias{
	{Nome: "Back-end", Itens: []Tecnologia{
		{
			Nome:  "Node.js e Express",
			Texto: `APIs com validação, login por JWT, logs e testes. <a href="#systemos">SystemOS</a>, <a href="#tarefas">Minhas Tarefas</a>, <a href="#cidadeativa">CidadeAtiva</a> e <a href="#edugram">edugram</a>.`,
			Onde:  []string{"systemos", "tarefas", "cidadeativa", "edugram"},
		},
		{
			Nome:  "PHP e Laravel",
			Texto: `API com token, filas, tarefas agendadas e avisos por e-mail no <a href="#contas">Contas</a>. Também projetos na <a href="#devconnection">DevConnection</a>.`,
			Onde:  []string{"contas", "devconnection"},
		},
		{
			Nome:  "Go",
			Texto: `Uso em projetos na <a href="#devconnection">DevConnection</a>. Este site também é feito em Go, com HTMX.`,
			Onde:  []string{"devconnection"},
		},
		{
			Nome:  "Python e Flask",
			Texto: `<a href="#bancos-ftp">Support Tools</a>, sistema de transferência de backups. Também usei pandas para limpar e organizar dados.`,
			Onde:  []string{"bancos-ftp"},
		},
		{
			Nome:  "C# e .NET",
			Texto: `REST e gRPC na <a href="#biblioteca">BibliotecaApi</a>.`,
			Onde:  []string{"biblioteca"},
		},
		{
			Nome:  "Tempo real e P2P",
			Texto: `Comunicação entre jogadores em sistemas de jogos da <a href="#devconnection">DevConnection</a>.`,
			Onde:  []string{"devconnection"},
		},
		{
			Nome:  "Java e Spring Boot",
			Texto: `Primeiras APIs REST, em exercícios da faculdade.`,
		},
	}},
	{Nome: "Front-end", Itens: []Tecnologia{
		{
			Nome:  "React e Vite",
			Texto: `Painéis, formulários e filtros no <a href="#systemos">SystemOS</a>, <a href="#tarefas">Minhas Tarefas</a>, <a href="#contas">Contas</a> e <a href="#edugram">edugram</a>. Site da <a href="#artfox">ArtFox</a>. Também uso na <a href="#devconnection">DevConnection</a>.`,
			Onde:  []string{"systemos", "tarefas", "contas", "edugram", "artfox", "devconnection"},
		},
		{
			Nome:  "TypeScript",
			Texto: `<a href="#systemos">SystemOS</a> e <a href="#kubernetes">Tarefas no Kubernetes</a>, do servidor à tela. Também projetos na <a href="#devconnection">DevConnection</a>.`,
			Onde:  []string{"systemos", "kubernetes", "devconnection"},
		},
		{
			Nome:  "JavaScript",
			Texto: `Extensão que preenche solicitações de suporte com IA, no <a href="#powertools">PowerTools</a>.`,
			Onde:  []string{"powertools"},
		},
		{
			Nome:  "Tailwind CSS e shadcn/ui",
			Texto: `<a href="#artfox">ArtFox</a> e <a href="#tarefas">Minhas Tarefas</a>.`,
			Onde:  []string{"artfox", "tarefas"},
		},
	}},
	{Nome: "Bancos de dados", Itens: []Tecnologia{
		{
			Nome:  "PostgreSQL",
			Texto: `Índices que deixaram a busca do <a href="#tarefas">Minhas Tarefas</a> 19 vezes mais rápida. Views, functions, procedures e triggers no <a href="https://github.com/LuizaBordignon/baroness-banco2" target="_blank" rel="noopener">Hotel Baroness</a>, feito em equipe. Também uso na <a href="#devconnection">DevConnection</a>.`,
			Onde:  []string{"tarefas", "devconnection"},
		},
		{
			Nome:  "Redis",
			Texto: `Filas para conexões de jogadores e processamento de eventos na <a href="#devconnection">DevConnection</a>.`,
			Onde:  []string{"devconnection"},
		},
		{
			Nome:  "Prisma, TypeORM e EF Core",
			Texto: `Migrations e consultas no <a href="#systemos">SystemOS</a>, na <a href="#cidadeativa">CidadeAtiva</a> e na <a href="#biblioteca">BibliotecaApi</a>.`,
			Onde:  []string{"systemos", "cidadeativa", "biblioteca"},
		},
		{
			Nome:  "SQLite",
			Texto: `Controle dos links no <a href="#bancos-ftp">Support Tools</a>.`,
			Onde:  []string{"bancos-ftp"},
		},
	}},
	{Nome: "Infra e IA", Itens: []Tecnologia{
		{
			Nome:  "Docker",
			Texto: `Seis serviços juntos no <a href="#contas">Contas</a>. Também na <a href="#biblioteca">BibliotecaApi</a>, na <a href="#cidadeativa">CidadeAtiva</a>, no <a href="#edugram">edugram</a> e na <a href="#devconnection">DevConnection</a>.`,
			Onde:  []string{"contas", "biblioteca", "cidadeativa", "edugram", "devconnection"},
		},
		{
			Nome:  "Kubernetes",
			Texto: `Réplicas e verificações de saúde no <a href="#kubernetes">Tarefas no Kubernetes</a>. Também uso na <a href="#devconnection">DevConnection</a>.`,
			Onde:  []string{"kubernetes", "devconnection"},
		},
		{
			Nome:  "Nuvem",
			Texto: `VPS, Dokploy, Cloudflare R2 e backups na <a href="#devconnection">DevConnection</a>. R2 também no <a href="#edugram">edugram</a>. Vercel, Render e Neon no <a href="#tarefas">Minhas Tarefas</a>.`,
			Onde:  []string{"devconnection", "edugram", "tarefas"},
		},
		{
			Nome:  "IA e RAG",
			Texto: `Sugestões a partir do atendimento no <a href="#powertools">PowerTools</a>. RAG para recomendar produtos e orquestração de LLMs na <a href="#devconnection">DevConnection</a>.`,
			Onde:  []string{"powertools", "devconnection"},
		},
		{
			Nome:  "Claude Code",
			Texto: `Uso na <a href="#devconnection">DevConnection</a>. No <a href="#tarefas">Minhas Tarefas</a>, ajudou na implementação e as decisões de arquitetura foram minhas.`,
			Onde:  []string{"devconnection", "tarefas"},
		},
	}},
	{Nome: "Pagamentos, segurança e testes", Itens: []Tecnologia{
		{
			Nome:  "Stripe e Asaas",
			Texto: `Gateways, webhooks, assinaturas e cobrança na <a href="#devconnection">DevConnection</a>.`,
			Onde:  []string{"devconnection"},
		},
		{
			Nome:  "Segurança",
			Texto: `RLS, ClamAV, sandbox de execução e CSP em sistemas da <a href="#devconnection">DevConnection</a>. Cloudflare Tunnel no <a href="#edugram">edugram</a>.`,
			Onde:  []string{"devconnection", "edugram"},
		},
		{
			Nome:  "Playwright",
			Texto: `Testes automatizados na <a href="#devconnection">DevConnection</a>, junto com mutation testing.`,
			Onde:  []string{"devconnection"},
		},
	}},
}

// Filtro é um botão de marcar acima das tecnologias.
type Filtro struct {
	ID, Nome string
	Onde     []string
}

var filtros = []Filtro{
	{ID: "devconnection", Nome: "DevConnection", Onde: []string{"devconnection"}},
	{ID: "thomson-reuters", Nome: "Thomson Reuters", Onde: []string{"powertools", "bancos-ftp"}},
	{ID: "systemos", Nome: "SystemOS", Onde: []string{"systemos"}},
	{ID: "contas", Nome: "Contas", Onde: []string{"contas"}},
	{ID: "artfox", Nome: "ArtFox", Onde: []string{"artfox"}},
	{ID: "tarefas", Nome: "Minhas Tarefas", Onde: []string{"tarefas"}},
	{ID: "cidadeativa", Nome: "CidadeAtiva", Onde: []string{"cidadeativa"}},
	{ID: "biblioteca", Nome: "BibliotecaApi", Onde: []string{"biblioteca"}},
	{ID: "kubernetes", Nome: "Kubernetes", Onde: []string{"kubernetes"}},
	{ID: "edugram", Nome: "edugram", Onde: []string{"edugram"}},
}
