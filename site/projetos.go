package site

import "sort"

type Tema struct{ ID, Nome string }

var temas = []Tema{
	{"sistemas", "Sistemas completos"},
	{"sites", "Sites e apps no ar"},
	{"apis", "APIs e arquitetura"},
	{"infra", "Infra e nuvem"},
}

// Projeto é um cartão do carrossel. Quem não tem Imagem usa um desenho ou
// uma simulação, escolhido pelo ID em templates/projetos.html.
type Projeto struct {
	ID, Nome, Tema  string
	Resumo          string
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
		Resumo:      "Gestão de ordens de serviço para assistência técnica. O sistema só deixa avançar para a etapa certa, e toda mudança fica registrada com data e responsável.",
		Tecnologias: "TypeScript, Express, Prisma, PostgreSQL, React",
		Imagem:      "systemos.webp", Alt: "Painel do SystemOS com totais por etapa e ordens recentes",
		Codigo: "https://github.com/LuizaBordignon/SystemOS",
	},
	{
		ID: "contas", Nome: "Contas a pagar e receber", Tema: "sistemas",
		Resumo:      "Controle financeiro para uma pequena empresa. Avisa por e-mail quando uma conta está para vencer e fecha o período em segundo plano, mandando o CSV no final.",
		Tecnologias: "Laravel, PostgreSQL, React, Docker Compose",
		Imagem:      "contas.webp", Alt: "Tela de lançamentos com contas a pagar e a receber",
		Codigo: "https://github.com/LuizaBordignon/devconnectionn",
	},
	{
		ID: "artfox", Nome: "ArtFox", Tema: "sites",
		Resumo:      "Site de uma empresa de comunicação visual de Urussanga. Tem os serviços, os trabalhos feitos e o caminho para pedir orçamento.",
		Tecnologias: "React, Vite, React Router, Tailwind CSS",
		Imagem:      "artfox.webp", Alt: "Página inicial da ArtFox",
		Codigo: "https://github.com/LuizaBordignon/artfox",
		Site:   "https://artfox.vercel.app", AbrirSite: "Abrir site",
	},
	{
		ID: "tarefas", Nome: "Minhas Tarefas", Tema: "sites",
		Resumo:      "Lista de tarefas com busca, filtros e 32 testes. Escrevi o SQL sem ORM e comparei a busca com e sem índice em 50 mil registros. A primeira visita pode demorar, porque a API hiberna.",
		Tecnologias: "React, Node, Express, PostgreSQL, shadcn/ui",
		Imagem:      "tarefas.webp", Alt: "Tela do Minhas Tarefas com contadores, busca e cartões",
		Codigo: "https://github.com/LuizaBordignon/climba-todo",
		Site:   "https://climba-todo.vercel.app", AbrirSite: "Abrir app",
	},
	{
		ID: "cidadeativa", Nome: "CidadeAtiva", Tema: "apis",
		Resumo:      "API para registrar problemas da cidade e acompanhar o atendimento. Tente concluir antes de atender: ela recusa e registra o aviso no log. Feita em trio na faculdade.",
		Tecnologias: "Node, Express, TypeORM, PostgreSQL, Zod",
		Codigo:      "https://github.com/LuizaBordignon/CidadesInteligentes",
	},
	{
		ID: "biblioteca", Nome: "BibliotecaApi", Tema: "apis",
		Resumo:      "Empréstimo de livros por REST e por gRPC, com os dois usando a mesma regra: precisa ter exemplar e a pessoa pode ficar com até três livros. Trabalho em grupo.",
		Tecnologias: "C#, .NET 10, gRPC, EF Core, Docker",
		Codigo:      "https://github.com/LuizaBordignon/gRPC_BibliotecaApi",
	},
	{
		ID: "kubernetes", Nome: "Tarefas no Kubernetes", Tema: "infra",
		Resumo:      "Um CRUD pequeno que fiz para aprender Kubernetes. O backend roda em dois pods e tem uma rota que derruba o processo de propósito.",
		Tecnologias: "Elysia, Bun, TypeScript, React, Docker, Kind",
		Codigo:      "https://github.com/LuizaBordignon/Kubernetes",
	},
	{
		ID: "edugram", Nome: "edugram", Tema: "infra",
		Resumo:      "Um “Instagram” que fiz de presente para uma formatura na família, com stories, feed e reels. As fotos e os vídeos ficam em um bucket privado.",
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
