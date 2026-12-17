# Portfólio de Luiza Bordignon

Meu site pessoal, feito em Go com HTMX. O servidor monta o HTML, e o HTMX troca só o pedaço da página que mudou. Não tem etapa de build nem dependência além da biblioteca padrão do Go.

## Rodar

Precisa do Go 1.22 ou mais novo.

```sh
go run ./cmd/servidor   # http://localhost:8080
go test ./...
```

Para usar outra porta: `PORT=3000 go run ./cmd/servidor`.

Com Docker, do mesmo jeito que roda no Dokploy:

```sh
docker build -t portifolio . && docker run --rm -p 8080:8080 portifolio
```

## Onde fica cada coisa

```
site/                 conteúdo, rotas e testes
  projetos.go         projetos do carrossel e temas
  tecnologias.go      tecnologias e onde usei cada uma
  experiencia.go      o que faço na DevConnection
  simulacoes.go       regras das simulações
  rotas.go            rotas e cabeçalhos de segurança
  templates/          HTML de cada seção
public/               CSS, JavaScript, imagens e o código do fundo
cmd/servidor/         servidor para rodar no computador
api/                  entrada do site na Vercel
```

Para incluir um projeto, acrescente um item em `site/projetos.go` e a imagem em `public/img`. Em `Numeros` só entra o que dá para conferir no repositório ou medir. O ganho de 19x na busca vem do `npm run db:benchmark` do [climba-todo](https://github.com/LuizaBordignon/climba-todo), com 50 mil registros: 61 ms sem índice e 3 ms com ele.

## O que o HTMX faz

| Ação na página | Rota | O que volta |
| --- | --- | --- |
| Escolher um tema | `GET /projetos?tema=` | os cartões, com o tema na frente |
| Marcar um trabalho | `GET /tecnologias?onde=` | as tecnologias, com as usadas acesas |
| Atender ou concluir na CidadeAtiva | `POST /simulacoes/ocorrencia` | a nova etapa e a linha do log |
| Derrubar um pod | `POST /simulacoes/pods/derrubar` | o pod caído, que pede para voltar depois de 2,2 s |

As simulações não guardam nada no servidor: o estado vai no próprio formulário. Os temas e os filtros também funcionam sem JavaScript, como links e formulário comuns.

O JavaScript que sobrou em `public/js` cuida só do que precisa rodar no navegador: a animação do nome, o carrossel e o botão de copiar o e-mail.
