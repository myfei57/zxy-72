package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(plant *Plant) http.Handler {
	r := chi.NewRouter()
	r.Get(routeHealth, healthHandler)
	r.Get(routeStatus, statusHandler(plant))
	r.Post(routeStart, startHandler(plant))
	r.Post(routeShutdown, shutdownHandler(plant))
	r.Post(routeSwitch, switchHandler(plant))
	r.Post(routeMaintain, maintainHandler(plant))
	r.Get(routeTelemetry, telemetryHandler(plant))
	r.Get(routeEvents, eventsHandler(plant))
	r.Get(routeAlarms, alarmsHandler(plant))
	r.Get(routeDiagnostics, diagnosticsHandler(plant))
	r.Get(routeRamp, opHandler(plant.RunRampProfile))
	r.Get(routeBackwash, opHandler(plant.RunBackwashCheck))
	r.Get(routeFeed, opHandler(plant.RunFeedRamp))
	r.Get(routeRecovery, opHandler(plant.RunRecoveryControl))
	r.Get(routeFlush, opHandler(plant.RunFlushProgram))
	r.Get(routeDosing, opHandler(plant.RunDosingControl))
	r.Get(routeHydraulics, opHandler(plant.RunHydraulics))
	r.Get(routeTankLevel, opHandler(plant.RunTankLevel))
	r.Get(routeReport, reportHandler(plant))
	r.Get(routeAudit, auditHandler(plant))
	r.Get(routeSummary, summaryHandler(plant))
	r.Get(routeSelfTest, selfTestHandler(plant))
	r.Get(routeVersion, versionHandler(plant))
	return r
}
