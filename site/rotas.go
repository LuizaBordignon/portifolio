// Package site monta o portfólio: o conteúdo, as rotas e os templates.
package site

import (
	"bytes"
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

//go:embed templates/*.html
var arquivos embed.FS

var paginas = template.Must(template.New("").Funcs(template.FuncMap{
	"ocorrenciaInicial": func() Ocorrencia { return Ocorrencia{ID: 1} },
	"clusterInicial":    func() Cluster { return Cluster{} },
}).ParseFS(arquivos, "templates/*.html"))

type Pagina struct {
	Endereco string
	Versao   string // começo do endereço do CSS e do JavaScript
	Vitrine  Vitrine
	Areas    []Area
	Stack    Stack
}

// Stack é a seção Tecnologias com os filtros marcados.
type Stack struct {
	Filtros []Filtro
	Grupos  []GrupoTecnologias
	marcado map[string]bool
	aceso   map[string]bool
}

func novaStack(marcados []string) Stack {
	s := Stack{Filtros: filtros, Grupos: gruposTecnologias, marcado: map[string]bool{}, aceso: map[string]bool{}}
	for _, f := range filtros {
		if slices.Contains(marcados, f.ID) {
			s.marcado[f.ID] = true
			for _, id := range f.Onde {
				s.aceso[id] = true
			}
		}
	}
	return s
}

func (s Stack) Marcado(id string) bool { return s.marcado[id] }

func (s Stack) Acesa(t Tecnologia) bool {
	return slices.ContainsFunc(t.Onde, func(id string) bool { return s.aceso[id] })
}

// Rotas devolve o site pronto para servir. Passe a pasta public; na Vercel quem
// entrega esses arquivos é a CDN, então pode ser nil.
func Rotas(publica fs.FS) http.Handler {
	mux := http.NewServeMux()
	prefixo := ""
	if publica != nil {
		v, err := versao(publica)
		if err != nil {
			log.Fatalf("pasta public: %v", err)
		}
		prefixo = "/v/" + v
		mux.Handle("GET /", serveEstaticos(publica, v))
	}
	mux.HandleFunc("GET /{$}", inicio(prefixo))
	mux.HandleFunc("GET /projetos", listaProjetos)
	mux.HandleFunc("GET /tecnologias", listaTecnologias)
	mux.HandleFunc("POST /simulacoes/ocorrencia", simulaOcorrencia)
	mux.HandleFunc("POST /simulacoes/pods/derrubar", simulaPods(Cluster.derrubar))
	mux.HandleFunc("POST /simulacoes/pods/voltar", simulaPods(Cluster.voltar))
	return comSeguranca(mux)
}

func comSeguranca(h http.Handler) http.Handler {
	const csp = "default-src 'self'; style-src 'self' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; " +
		"img-src 'self' data:; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", csp)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.ServeHTTP(w, r)
	})
}

func inicio(prefixo string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		marcados, veio := q["onde"]
		if !veio {
			marcados = []string{"devconnection"}
		}
		mostra(w, "pagina", Pagina{
			Endereco: "https://" + r.Host,
			Versao:   prefixo,
			Vitrine:  novaVitrine(q.Get("tema")),
			Areas:    areas,
			Stack:    novaStack(marcados),
		})
	}
}

func listaProjetos(w http.ResponseWriter, r *http.Request) {
	tema := r.URL.Query().Get("tema")
	if soPedaco(w, r) {
		mostra(w, "vitrine", novaVitrine(tema))
		return
	}
	http.Redirect(w, r, "/?tema="+url.QueryEscape(tema)+"#projetos", http.StatusSeeOther)
}

func listaTecnologias(w http.ResponseWriter, r *http.Request) {
	if soPedaco(w, r) {
		mostra(w, "grade", novaStack(r.URL.Query()["onde"]))
		return
	}
	http.Redirect(w, r, "/?"+url.Values{"onde": r.URL.Query()["onde"]}.Encode()+"#stack", http.StatusSeeOther)
}

// soPedaco diz se o pedido veio do HTMX, que quer só um pedaço da página.
func soPedaco(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Vary", "HX-Request")
	return r.Header.Get("HX-Request") == "true"
}

func simulaOcorrencia(w http.ResponseWriter, r *http.Request) {
	o := Ocorrencia{ID: max(1, numero(w, r, "id", 9999)), Estado: numero(w, r, "estado", concluida)}
	o, linha, ok := o.aplicar(r.PostFormValue("acao"))
	if !ok {
		http.Error(w, "ação desconhecida", http.StatusBadRequest)
		return
	}
	mostra(w, "ocorrencia-resposta", struct {
		Ocorrencia
		Log Log
	}{o, linha})
}

func simulaPods(acao func(Cluster) (Cluster, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c := Cluster{A: numero(w, r, "a", 999), B: numero(w, r, "b", 999), Vez: numero(w, r, "vez", 1)}
		c, aviso := acao(c)
		mostra(w, "pods-resposta", struct {
			Cluster
			Aviso string
		}{c, aviso})
	}
}

// numero lê um inteiro do formulário e segura entre 0 e maximo.
func numero(w http.ResponseWriter, r *http.Request, campo string, maximo int) int {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	n, _ := strconv.Atoi(strings.TrimSpace(r.PostFormValue(campo)))
	return min(max(n, 0), maximo)
}

// mostra só responde depois que o template inteiro deu certo, para um erro
// nunca mandar meia página.
func mostra(w http.ResponseWriter, nome string, dados any) {
	var b bytes.Buffer
	if err := paginas.ExecuteTemplate(&b, nome, dados); err != nil {
		log.Printf("template %s: %v", nome, err)
		http.Error(w, "Algo deu errado. Tente de novo daqui a pouco.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	b.WriteTo(w)
}
