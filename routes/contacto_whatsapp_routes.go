package routes

import (
	"Transacciones_GO_CRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla ContactoWhatsApp
func RegisterContactoWhatsAppRoutes(r *mux.Router) {
	r.HandleFunc("/contactos-whatsapp", controllers.GetAllContactoWhatsApp).Methods("GET")
	r.HandleFunc("/contactos-whatsapp/{id}", controllers.GetContactoWhatsAppByID).Methods("GET")
	r.HandleFunc("/contactos-whatsapp", controllers.CreateContactoWhatsApp).Methods("POST")
	r.HandleFunc("/contactos-whatsapp/{id}", controllers.UpdateContactoWhatsApp).Methods("PUT")
	r.HandleFunc("/contactos-whatsapp/{id}", controllers.DeleteContactoWhatsApp).Methods("DELETE")
}
