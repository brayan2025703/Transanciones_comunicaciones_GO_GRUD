package routes

import (
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla Calificacion
func RegisterCalificacionRoutes(r *mux.Router) {
	r.HandleFunc("/calificaciones", controllers.GetAllCalificacion).Methods("GET")
	r.HandleFunc("/calificaciones/{id}", controllers.GetCalificacionByID).Methods("GET")
	r.HandleFunc("/calificaciones", controllers.CreateCalificacion).Methods("POST")
	r.HandleFunc("/calificaciones/{id}", controllers.UpdateCalificacion).Methods("PUT")
	r.HandleFunc("/calificaciones/{id}", controllers.DeleteCalificacion).Methods("DELETE")
}
