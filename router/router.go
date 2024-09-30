package router

import (
	"log/slog"
	"net/http"

	"github.com/hunting-incidents/api/api/configs"
)

func New() *http.ServeMux {

	configCtrl := configs.New(configs.NewRepository())

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte("OK")); err != nil {
			slog.Error("Failed to write response", "err", err)
			return
		}
	})

	// Configs
	{
		mux.HandleFunc("/configs/incident-types", configCtrl.IncidentTypes)
		mux.HandleFunc("/configs/incident-targets", configCtrl.IncidentTargets)
		mux.HandleFunc("/configs/incident-causes", configCtrl.IncidentCauses)
		mux.HandleFunc("/configs/incident-status", configCtrl.IncidentStatus)
	}

	return mux
}
