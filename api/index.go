// Package handler é a entrada do site na Vercel, que roda Go como função.
package handler

import (
	"net/http"

	"github.com/LuizaBordignon/portifolio/site"
)

var rotas = site.Rotas(nil)

func Handler(w http.ResponseWriter, r *http.Request) { rotas.ServeHTTP(w, r) }
