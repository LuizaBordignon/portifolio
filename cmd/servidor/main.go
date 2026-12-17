// Servidor para rodar o portfólio no computador: go run ./cmd/servidor
package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/LuizaBordignon/portifolio/site"
)

func main() {
	porta := cmp.Or(os.Getenv("PORT"), "8080")
	s := &http.Server{
		Addr:              ":" + porta,
		Handler:           site.Rotas(http.FileServer(http.Dir("public"))),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("portfólio em http://localhost:%s", porta)
	log.Fatal(s.ListenAndServe())
}
