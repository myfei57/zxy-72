package console

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func statusHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, plant.Status())
	}
}

func startHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := plant.Start(); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
	}
}

func shutdownHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := plant.Shutdown(); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
	}
}

func switchHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := plant.SwitchTank(); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "switched"})
	}
}

func maintainHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := plant.Maintain(); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "maintained"})
	}
}

func telemetryHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, plant.Telemetry())
	}
}

func eventsHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"count":  plant.EventCount(),
			"events": plant.Events(100),
		})
	}
}

func alarmsHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, plant.Alarms())
	}
}

func diagnosticsHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, plant.Diagnostics())
	}
}

func opHandler(fn func() map[string]any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, fn())
	}
}

func reportHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, plant.Report())
	}
}

func auditHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, plant.AuditReport())
	}
}

func summaryHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, plant.Summary())
	}
}

func selfTestHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, plant.SelfTest())
	}
}

func versionHandler(plant *Plant) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		build := plant.Build()
		writeJSON(w, http.StatusOK, map[string]string{"label": build.Label()})
	}
}
