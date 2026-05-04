package routes

import (
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla Intercambio
func RegisterIntercambioRoutes(r *mux.Router) {
	r.HandleFunc("/intercambios", controllers.GetAllIntercambio).Methods("GET")
	r.HandleFunc("/intercambios/{id}", controllers.GetIntercambioByID).Methods("GET")
	r.HandleFunc("/intercambios", controllers.CreateIntercambio).Methods("POST")
	r.HandleFunc("/intercambios/{id}", controllers.UpdateIntercambio).Methods("PUT")
	r.HandleFunc("/intercambios/{id}", controllers.DeleteIntercambio).Methods("DELETE")
}
