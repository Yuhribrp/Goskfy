package api

import (
	"github.com/Yuhribrp/goskfy/internal/services"
	"github.com/go-chi/chi"
)

type API struct {
	Router *chi.Mux
	TasksServices services.TaskServices
}
