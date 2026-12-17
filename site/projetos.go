package site

import "sort"

type Tema struct{ ID, Nome string }

var temas = []Tema{
	{"sistemas", "Sistemas completos"},
	{"sites", "Sites e apps no ar"},
	{"apis", "APIs e arquitetura"},
	{"infra", "Infra e nuvem"},
}

// Numero é um dado do projeto. Só entra o que dá para conferir no repositório
// ou medir: rotas, testes, réplicas, tempo de resposta.
type Numero struct{ Valor, Nome string }

// Projeto é um cartão do carrossel. Quem não tem Imagem usa um desenho ou
// uma simulação, escolhido pelo ID em templates/projetos.html.
type Projeto struct {
	ID, Nome, Tema  string
	Resumo          string
	Numeros         []Numero
	Tecnologias     string
	Imagem, Alt     string
	Codigo          string
	Site, AbrirSite string
}

func (p Projeto) NomeTema() string {
	for _, t := range temas {
		if t.ID == p.Tema {
			return t.Nome
		}
	}
	return ""
}

var projetos = []Projeto{
	{
		ID: "systemos", Nome: "SystemOS", Tema: "sistemas",
		Resumo:      "Gestão de ordens de serviço para assistência técnica. A API recusa mudanças de etapa fora do fluxo e registra quem alterou cada ordem e quando.",
		Numeros:     []Numero{{"9", "etapas no fluxo da ordem"}, {"25", "rotas de API"}},
		Tecnologias: "TypeScript, Express, Prisma, PostgreSQL, React",
		Imagem:      "systemos.webp", Alt: "Painel do SystemOS com totais por etapa e ordens recentes",
		Codigo: "https://github.com/LuizaBordignon/SystemOS",
	},
	{
		ID: "contas", Nome: "Contas a pagar e receber", Tema: "sistemas",
		Resumo:      "Controle financeiro para pequenas empresas. Avisa por e-mail sobre contas perto do vencimento e gera o fechamento do período em uma fila, com arquivo CSV.",
		Numeros:     []Numero{{"20", "rotas de API"}, {"6", "serviços no Docker"}},
		Tecnologias: "Laravel, PostgreSQL, React, Docker Compose",
		Imagem:      "contas.webp", Alt: "Tela de lançamentos com contas a pagar e a receber",
		Codigo: "https://github.com/LuizaBordignon/devconnectionn",
	},
	{
		ID: "artfox", Nome: "ArtFox", Tema: "sites",
		Resumo:      "Site institucional de uma empresa de comunicação visual de Urussanga, com serviços, trabalhos realizados e pedido de orçamento.",
		Numeros:     []Numero{{"5", "páginas no ar"}},
		Tecnologias: "React, Vite, React Router, Tailwind CSS",
		Imagem:      "artfox.webp", Alt: "Página inicial da ArtFox",
		Codigo: "https://github.com/LuizaBordignon/artfox",
		Site:   "https://artfox.vercel.app", AbrirSite: "Abrir site",
	},
	{
		ID: "tarefas", Nome: "Minhas Tarefas", Tema: "sites",
		Resumo:      "Lista de tarefas com busca e filtros, em SQL sem ORM. Com índice, a busca em 50 mil registros caiu de 61 ms para 3 ms. A API hiberna e pode demorar na primeira visita.",
		Numeros:     []Numero{{"19x", "busca mais rápida"}, {"32", "testes automatizados"}},
		Tecnologias: "React, Node, Express, PostgreSQL, shadcn/ui",
		Imagem:      "tarefas.webp", Alt: "Tela do Minhas Tarefas com contadores, busca e cartões",
		Codigo: "https://github.com/LuizaBordignon/climba-todo",
		Site:   "https://climba-todo.vercel.app", AbrirSite: "Abrir app",
	},
	{
		ID: "cidadeativa", Nome: "CidadeAtiva", Tema: "apis",
		Resumo:      "API para registrar problemas da cidade e acompanhar o atendimento. Ao concluir uma ocorrência sem atendimento, ela recusa a ação e registra um aviso. Projeto em trio na faculdade.",
		Numeros:     []Numero{{"17", "rotas de API"}, {"3", "pessoas no time"}},
		Tecnologias: "Node, Express, TypeORM, PostgreSQL, Zod",
		Codigo:      "https://github.com/LuizaBordignon/CidadesInteligentes",
	},
	{
		ID: "biblioteca", Nome: "BibliotecaApi", Tema: "apis",
		Resumo:      "Empréstimo de livros por REST e gRPC, com a mesma regra de negócio nos dois: é preciso ter exemplar disponível e cada pessoa pode ficar com até três livros. Projeto em grupo.",
		Numeros:     []Numero{{"9", "rotas REST"}, {"9", "métodos gRPC"}},
		Tecnologias: "C#, .NET 10, gRPC, EF Core, Docker",
		Codigo:      "https://github.com/LuizaBordignon/gRPC_BibliotecaApi",
	},
	{
		ID: "kubernetes", Nome: "Tarefas no Kubernetes", Tema: "infra",
		Resumo:      "CRUD criado para estudar Kubernetes. Uma rota encerra o processo de propósito, para demonstrar a recuperação automática do pod.",
		Numeros:     []Numero{{"2", "réplicas do backend"}, {"2", "verificações de saúde"}},
		Tecnologias: "Elysia, Bun, TypeScript, React, Docker, Kind",
		Codigo:      "https://github.com/LuizaBordignon/Kubernetes",
	},
	{
		ID: "edugram", Nome: "edugram", Tema: "infra",
		Resumo:      "Rede social feita para uma formatura na família. As fotos e os vídeos ficam em um bucket privado.",
		Numeros:     []Numero{{"3", "formatos: stories, feed e reels"}},
		Tecnologias: "React, Express, Cloudflare R2, Docker",
		Codigo:      "https://github.com/LuizaBordignon/formatura-eduarda",
	},
}

// Vitrine é o carrossel com o tema escolhido na frente.
type Vitrine struct {
	Tema     string
	Temas    []Tema
	Projetos []Projeto
}

// novaVitrine ignora um tema que não existe, em vez de mostrar uma lista vazia.
func novaVitrine(tema string) Vitrine {
	v := Vitrine{Temas: temas, Projetos: append([]Projeto(nil), projetos...)}
	for _, t := range temas {
		if t.ID == tema {
			v.Tema = tema
		}
	}
	sort.SliceStable(v.Projetos, func(i, j int) bool {
		return v.Projetos[i].Tema == v.Tema && v.Projetos[j].Tema != v.Tema
	})
	return v
}
