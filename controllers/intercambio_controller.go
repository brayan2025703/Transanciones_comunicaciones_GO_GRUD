package controllers

import (
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/config"
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/models"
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

//create intercambio
func CreateIntercambio(w http.ResponseWriter, r *http.Request) {
	var i models.Intercambio
	if err := json.NewDecoder(r.Body).Decode(&i); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Transacciones_comunicacion"."Intercambio" (id_publicacion, id_usuario_interesado, estado, mensaje_inicial, activo) VALUES ($1,$2,$3,$4,$5) RETURNING id_intercambio`,
		i.ID_Publicacion, i.ID_UsuarioInteresado, i.Estado, i.MensajeInicial, i.Activo,
	).Scan(&i.ID_Intercambio)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, i)
}

//update intercambio
func UpdateIntercambio(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var i models.Intercambio
	json.NewDecoder(r.Body).Decode(&i)
	_, err := config.DB.Exec(
		`   "Transacciones_comunicacion"."Intercambio" SET estado=$1, mensaje_inicial=$2, activo=$3 WHERE id_intercambio=$4`,
		i.Estado, i.MensajeInicial, i.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Intercambio actualizado correctamente"})
}

//delete intercambio
func DeleteIntercambio(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Transacciones_comunicacion"."Intercambio" WHERE id_intercambio=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Intercambio eliminado correctamente"})
}
