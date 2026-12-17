package site

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"strings"
)

// versao resume o conteúdo do CSS e do JavaScript. Ela entra no endereço desses
// arquivos: a Cloudflare guarda cada endereço por horas, então uma atualização
// só aparece na hora se o endereço mudar junto.
func versao(publica fs.FS) (string, error) {
	soma := sha256.New()
	for _, pasta := range []string{"css", "js"} {
		err := fs.WalkDir(publica, pasta, func(nome string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := fs.ReadFile(publica, nome)
			soma.Write([]byte(nome))
			soma.Write(b)
			return err
		})
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(soma.Sum(nil))[:10], nil
}

// serveEstaticos entrega a pasta public. O endereço /v/{versao}/css/base.css é
// o mesmo arquivo que /css/base.css.
func serveEstaticos(publica fs.FS, atual string) http.Handler {
	arquivos := http.FileServerFS(publica)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v/{versao}/", func(w http.ResponseWriter, r *http.Request) {
		// durante um deploy o servidor antigo pode receber o endereço novo:
		// ele responde, mas ninguém pode guardar essa resposta
		regra := "no-store"
		if r.PathValue("versao") == atual {
			regra = "no-cache"
		}
		w.Header().Set("Cache-Control", regra)
		http.StripPrefix("/v/"+r.PathValue("versao"), arquivos).ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		regra := "no-cache"
		if strings.HasPrefix(r.URL.Path, "/img/") {
			regra = "public, max-age=86400"
		}
		w.Header().Set("Cache-Control", regra)
		arquivos.ServeHTTP(w, r)
	})
	return mux
}
