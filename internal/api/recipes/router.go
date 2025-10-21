package recipes

import (
	"net/http"

	svc "recipe-capture/internal/recipes"
)

// Register wires recipe-specific routes into the mux.
func Register(mux *http.ServeMux, service svc.Service) {
	mux.Handle("/v1/recipes:fetch", fetchHandler(service))
}
