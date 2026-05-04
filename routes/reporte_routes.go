package routes

import (
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla Reporte
func RegisterReporteRoutes(r *mux.Router) {
	r.HandleFunc("/reportes", controllers.GetAllReporte).Methods("GET")
	r.HandleFunc("/reportes/{id}", controllers.GetReporteByID).Methods("GET")
	r.HandleFunc("/reportes", controllers.CreateReporte).Methods("POST")
	r.HandleFunc("/reportes/{id}", controllers.UpdateReporte).Methods("PUT")
	r.HandleFunc("/reportes/{id}", controllers.DeleteReporte).Methods("DELETE")
}
