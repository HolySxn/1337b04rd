package httpServer

import "net/http"

func addRoutes(mux *http.ServeMux, boardHandler *BoardHandler) {
	mux.HandleFunc("GET /catalog", boardHandler.CatalogHandler)
}