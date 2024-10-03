package router

import (
	"log/slog"
	"net/http"

	"github.com/hunting-incidents/api/api/configs"
	"github.com/hunting-incidents/api/api/incidents"
)

func New() *http.ServeMux {

	configCtrl := configs.New(configs.NewRepository())
	incidentsCtrl := incidents.New(incidents.NewRepository())

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte("OK")); err != nil {
			slog.Error("Failed to write response", "err", err)
			return
		}
	})

	// Configs
	{
		mux.HandleFunc("GET /configs/incident-types", configCtrl.IncidentTypes)
		mux.HandleFunc("GET /configs/incident-targets", configCtrl.IncidentTargets)
		mux.HandleFunc("GET /configs/incident-causes", configCtrl.IncidentCauses)
	}

	// Incidents
	{
		mux.HandleFunc("GET /incidents", incidentsCtrl.ListIncidents)
		mux.HandleFunc("GET /incidents/geojson", incidentsCtrl.ListIncidentsGeoJSON)
	}

	/*
		WIP:
			- Add routes for listing incidents
		TODO:
		- Add routes for login
			- Send a JWT token in mail
			- Create user history entry for audit on login request (mail sent)
			- The token is verified by the server
			- A cookie with a unique token and session ID (stored in Redis) is created
			- Create user history entry for audit on login (cookie created)
			TODO: define a format for history including login info, IP, session
				ID etc in order to be able to audit user activities (See what is legal or not)
		- Add routes for logout
			- The cookie is deleted
			- The session ID is deleted from Redis
			- Create user history entry for audit on logout
		- Add routes for creating incidents
			- The user must be logged in
			- The user must have the correct permissions (admin, for now. Later, we can add more roles for contributors)
			- The incident is created in the database (don't forget to add the
				history entry linked to user's ID and session ID, see what is
				legal or not. Same as user history, need to have a format for
				history entries. Also, could use json in postgres)
		- Add route to update incident (edit description, titles, sources, etc. Status too !)
			- Don't forget to add the history entry linked to user's ID and session ID
		- Add route to delete incident (soft delete for now, we don't want to loose data)
			- Don't forget to add the history entry linked to user's ID and session ID
	*/

	return mux
}
