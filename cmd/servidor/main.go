// Servidor para rodar o portfólio no computador: go run ./cmd/servidor
package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/LuizaBordignon/portifolio/site"
)

func main() {
	porta := cmp.Or(os.Getenv("PORT"), "8080")
	s := &http.Server{
		Addr:              ":" + porta,
		Handler:           site.Rotas(comCache(http.FileServer(http.Dir("public")))),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("portfólio em http://localhost:%s", porta)
	log.Fatal(s.ListenAndServe())
}

// comCache deixa as imagens guardadas por um dia. CSS e JavaScript são sempre
// conferidos, para uma atualização aparecer na hora, mesmo atrás da Cloudflare.
func comCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		regra := "no-cache"
		if strings.HasPrefix(r.URL.Path, "/img/") {
			regra = "public, max-age=86400"
		}
		w.Header().Set("Cache-Control", regra)
		h.ServeHTTP(w, r)
	})
}
