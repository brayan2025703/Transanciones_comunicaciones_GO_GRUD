package controllers

import (
	"Transacciones_GO_CRUD/config"
	"Transacciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllContactoWhatsApp(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_contacto, id_publicacion, id_usuario_interesado, id_usuario_propietario, activo, fecha_creacion, fecha_modificacion FROM "Transacciones_comunicacion"."ContactoWhatsApp"`)

	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.ContactoWhatsApp
	for rows.Next() {
		var c models.ContactoWhatsApp
		rows.Scan(&c.ID_Contacto, &c.ID_Publicacion, &c.ID_UsuarioInteresado, &c.ID_UsuarioPropietario, &c.Activo, &c.FechaCreacion, &c.FechaModificacion)
		list = append(list, c)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetContactoWhatsAppByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var c models.ContactoWhatsApp
	err := config.DB.QueryRow(
		`SELECT id_contacto, id_publicacion, id_usuario_interesado, id_usuario_propietario, activo, fecha_creacion, fecha_modificacion FROM "Transacciones_comunicacion"."ContactoWhatsApp" WHERE id_contacto=$1`, id).
		Scan(&c.ID_Contacto, &c.ID_Publicacion, &c.ID_UsuarioInteresado, &c.ID_UsuarioPropietario, &c.Activo, &c.FechaCreacion, &c.FechaModificacion)

	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Contacto no encontrado"})
		return
	}
	respondJSON(w, 200, c)
}
