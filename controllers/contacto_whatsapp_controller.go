package controllers

import (
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/config"
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/models"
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

//create contacto whatsapp
func CreateContactoWhatsApp(w http.ResponseWriter, r *http.Request) {
	var c models.ContactoWhatsApp
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Transacciones_comunicacion"."ContactoWhatsApp" (id_publicacion, id_usuario_interesado, id_usuario_propietario, activo) VALUES ($1,$2,$3,$4) RETURNING id_contacto`,
		c.ID_Publicacion, c.ID_UsuarioInteresado, c.ID_UsuarioPropietario, c.Activo,
	).Scan(&c.ID_Contacto)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, c)
}

//update contacto whatsapp
func UpdateContactoWhatsApp(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var c models.ContactoWhatsApp
	json.NewDecoder(r.Body).Decode(&c)
	_, err := config.DB.Exec(
		`UPDATE "Transacciones_comunicacion"."ContactoWhatsApp" SET id_publicacion=$1, id_usuario_interesado=$2, id_usuario_propietario=$3, activo=$4 WHERE id_contacto=$5`,
		c.ID_Publicacion, c.ID_UsuarioInteresado, c.ID_UsuarioPropietario, c.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Contacto WhatsApp actualizado correctamente"})
}

//delete contacto whatsapp
func DeleteContactoWhatsApp(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Transacciones_comunicacion"."ContactoWhatsApp" WHERE id_contacto=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Contacto WhatsApp eliminado correctamente"})
}
