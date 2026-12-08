package main

import (
	"embed"
	"io/fs"
	"net/http"
)

const checkerPath = "/check/"

//go:embed web
var checkerAssets embed.FS

func (b *bot) checkerButton() button {
	return button{Text: "Check one .txt file", URL: b.publicURL + checkerPath}
}

func (b *bot) checkerReply(instructions string) (string, []button) {
	text := "*File format check*\n" + instructions
	if b.publicURL == "" {
		return text + "\n\nThe checker link needs the administrator to set `PUBLIC_URL`.", nil
	}
	return text, []button{b.checkerButton()}
}

func mountChecker(mux *http.ServeMux) {
	assets, err := fs.Sub(checkerAssets, "web")
	if err != nil {
		panic(err)
	}
	files := http.StripPrefix(checkerPath, http.FileServerFS(assets))
	mux.HandleFunc("GET "+checkerPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'none'; form-action 'none'; base-uri 'none'; frame-ancestors 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	})
}
