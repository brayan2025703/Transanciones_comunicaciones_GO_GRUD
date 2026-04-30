package controllers

import (
	"Transacciones_GO_CRUD/config"
	"Transacciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllIntercambio(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_intercambio, id_publicacion, id_usuario_interesado, estado, mensaje_inicial, activo, fecha_creacion, fecha_modificacion FROM "Transacciones_comunicacion"."Intercambio"`)

	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.Intercambio
	for rows.Next() {
		var i models.Intercambio
		rows.Scan(&i.ID_Intercambio, &i.ID_Publicacion, &i.ID_UsuarioInteresado, &i.Estado, &i.MensajeInicial, &i.Activo, &i.FechaCreacion, &i.FechaModificacion)
		list = append(list, i)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetIntercambioByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var i models.Intercambio
	err := config.DB.QueryRow(
		`SELECT id_intercambio, id_publicacion, id_usuario_interesado, estado, mensaje_inicial, activo, fecha_creacion, fecha_modificacion FROM "Transacciones_comunicacion"."Intercambio" WHERE id_intercambio=$1`, id).
		Scan(&i.ID_Intercambio, &i.ID_Publicacion, &i.ID_UsuarioInteresado, &i.Estado, &i.MensajeInicial, &i.Activo, &i.FechaCreacion, &i.FechaModificacion)

	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Intercambio no encontrado"})
		return
	}
	respondJSON(w, 200, i)
}

