package site

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

func pede(t *testing.T, metodo, caminho string, campos url.Values, htmx bool) (int, string, http.Header) {
	t.Helper()
	r := httptest.NewRequest(metodo, caminho, strings.NewReader(campos.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if htmx {
		r.Header.Set("HX-Request", "true")
	}
	w := httptest.NewRecorder()
	Rotas(nil).ServeHTTP(w, r)
	return w.Code, w.Body.String(), w.Header()
}

func tem(t *testing.T, corpo string, trechos ...string) {
	t.Helper()
	for _, s := range trechos {
		if !strings.Contains(corpo, s) {
			t.Errorf("faltou %q na resposta:\n%.600s", s, corpo)
		}
	}
}

// Todo link interno precisa ter destino e toda imagem precisa existir.
func TestPaginaSemLinkQuebrado(t *testing.T) {
	codigo, corpo, _ := pede(t, "GET", "/", nil, false)
	if codigo != 200 {
		t.Fatalf("status %d", codigo)
	}
	for _, m := range regexp.MustCompile(`href="#([^"]+)"`).FindAllStringSubmatch(corpo, -1) {
		if !strings.Contains(corpo, `id="`+m[1]+`"`) {
			t.Errorf("link para #%s não tem destino", m[1])
		}
	}
	publica := os.DirFS("../public")
	for _, m := range regexp.MustCompile(`(?:src|href)="/((?:img|css|js)/[^"]+|icone\.svg)"`).FindAllStringSubmatch(corpo, -1) {
		if _, err := fs.Stat(publica, m[1]); err != nil {
			t.Errorf("arquivo não existe: %s", m[1])
		}
	}
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllStringSubmatch(corpo, -1) {
		if ids[m[1]] {
			t.Errorf("id repetido: %s", m[1])
		}
		ids[m[1]] = true
	}
	for _, g := range gruposTecnologias {
		for _, tec := range g.Itens {
			for _, id := range tec.Onde {
				if !ids[id] {
					t.Errorf("%s aponta para %q, que não existe", tec.Nome, id)
				}
			}
		}
	}
}

func TestTemaVaiParaFrente(t *testing.T) {
	_, corpo, _ := pede(t, "GET", "/projetos?tema=infra", nil, true)
	if strings.Contains(corpo, "<html") {
		t.Error("o HTMX recebeu a página inteira")
	}
	if k, s := strings.Index(corpo, `id="kubernetes"`), strings.Index(corpo, `id="systemos"`); k < 0 || s < 0 || k > s {
		t.Errorf("kubernetes deveria vir antes do systemos (%d, %d)", k, s)
	}
	if n := strings.Count(corpo, "cartao aceso"); n != 2 {
		t.Errorf("acesos: %d, esperava 2", n)
	}
	if v := novaVitrine("nao-existe"); v.Tema != "" || len(v.Projetos) != len(projetos) {
		t.Error("tema desconhecido deveria mostrar tudo, sem marcar nada")
	}
}

func TestSemHTMXVoltaParaAPagina(t *testing.T) {
	codigo, _, h := pede(t, "GET", "/projetos?tema=infra", nil, false)
	if codigo != http.StatusSeeOther || h.Get("Location") != "/?tema=infra#projetos" {
		t.Errorf("%d %q", codigo, h.Get("Location"))
	}
}

func TestTecnologiasAcesas(t *testing.T) {
	_, corpo, _ := pede(t, "GET", "/tecnologias?onde=biblioteca", nil, true)
	if n := strings.Count(corpo, `class="aceso"`); n != 3 { // C#, ORMs e Docker
		t.Errorf("acesas: %d, esperava 3", n)
	}
	_, corpo, _ = pede(t, "GET", "/tecnologias", nil, true)
	if strings.Contains(corpo, `class="aceso"`) {
		t.Error("sem filtro nada deveria acender")
	}
}

func TestOcorrenciaSegueARegra(t *testing.T) {
	const rota = "/simulacoes/ocorrencia"
	_, corpo, _ := pede(t, "POST", rota, url.Values{"id": {"1"}, "estado": {"0"}, "acao": {"concluir"}}, true)
	tem(t, corpo, `name="estado" value="0"`, "WARN", "só conclui se estiver EM_ATENDIMENTO")
	_, corpo, _ = pede(t, "POST", rota, url.Values{"id": {"1"}, "estado": {"0"}, "acao": {"atender"}}, true)
	tem(t, corpo, `name="estado" value="1"`, "INFO", "EM_ATENDIMENTO")
	_, corpo, _ = pede(t, "POST", rota, url.Values{"id": {"1"}, "estado": {"1"}, "acao": {"concluir"}}, true)
	tem(t, corpo, `name="estado" value="2"`, "CONCLUIDA")
	_, corpo, _ = pede(t, "POST", rota, url.Values{"id": {"1"}, "estado": {"2"}, "acao": {"nova"}}, true)
	tem(t, corpo, `name="id" value="2"`, `name="estado" value="0"`)
	if codigo, _, _ := pede(t, "POST", rota, url.Values{"acao": {"apagar"}}, true); codigo != 400 {
		t.Errorf("ação desconhecida deu %d", codigo)
	}
}

func TestPodCaiEVolta(t *testing.T) {
	_, corpo, _ := pede(t, "POST", "/simulacoes/pods/derrubar", url.Values{"vez": {"0"}}, true)
	tem(t, corpo, "Caiu, reiniciando", `hx-post="/simulacoes/pods/voltar"`, "Pod A caiu")
	_, corpo, _ = pede(t, "POST", "/simulacoes/pods/voltar", url.Values{"vez": {"0"}}, true)
	tem(t, corpo, "No ar, 1 reinício<", `name="vez" value="1"`, "Pod A voltou")
	// valores inventados não podem quebrar a página
	if codigo, _, _ := pede(t, "POST", "/simulacoes/pods/derrubar", url.Values{"vez": {"99"}, "a": {"-5"}, "b": {"x"}}, true); codigo != 200 {
		t.Errorf("status %d", codigo)
	}
}

// Link para fora abre em outra aba; link da própria página, não.
func TestLinkExternoAbreEmOutraAba(t *testing.T) {
	_, corpo, _ := pede(t, "GET", "/", nil, false)
	for _, a := range regexp.MustCompile(`<a [^>]+>`).FindAllString(corpo, -1) {
		externo := strings.Contains(a, `href="http`)
		if externo != strings.Contains(a, `target="_blank"`) {
			t.Errorf("aba errada: %s", a)
		}
	}
}

// O CSS e o JavaScript precisam mudar de endereço quando mudam de conteúdo,
// senão a Cloudflare e o navegador seguem com a versão antiga.
func TestVersaoDosEstaticos(t *testing.T) {
	publica := os.DirFS("../public")
	v, err := versao(publica)
	if err != nil {
		t.Fatal(err)
	}
	site := Rotas(publica)
	busca := func(caminho string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		site.ServeHTTP(w, httptest.NewRequest("GET", caminho, nil))
		return w
	}
	corpo := busca("/").Body.String()
	links := regexp.MustCompile(`(?:src|href)="(/[^"]*\.(?:css|js))"`).FindAllStringSubmatch(corpo, -1)
	if len(links) == 0 {
		t.Fatal("nenhum CSS ou JavaScript na página")
	}
	for _, m := range links {
		if !strings.HasPrefix(m[1], "/v/"+v+"/") {
			t.Errorf("endereço sem versão: %s", m[1])
		}
		if w := busca(m[1]); w.Code != 200 {
			t.Errorf("%s: status %d", m[1], w.Code)
		}
	}
	if regra := busca("/v/outra/css/base.css").Header().Get("Cache-Control"); regra != "no-store" {
		t.Errorf("versão desconhecida pode ficar guardada: %q", regra)
	}

	outro := fstest.MapFS{"css/a.css": {Data: []byte("a{}")}, "js/a.js": {Data: []byte("1")}}
	antes, _ := versao(outro)
	outro["css/a.css"].Data = []byte("b{}")
	if depois, _ := versao(outro); antes == depois {
		t.Error("o conteúdo mudou e a versão não")
	}
}
