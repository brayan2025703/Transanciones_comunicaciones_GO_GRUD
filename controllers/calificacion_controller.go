package controllers

import (
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/config"
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllCalificacion(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_calificacion, id_intercambio, id_usuario_califica, id_usuario_calificado, puntuacion, comentario, activo, fecha_creacion, fecha_modificacion FROM "Transacciones_comunicacion"."Calificacion"`)

	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.Calificacion
	for rows.Next() {
		var c models.Calificacion
		rows.Scan(&c.ID_Calificacion, &c.ID_Intercambio, &c.ID_UsuarioCalifica, &c.ID_UsuarioCalificado, &c.Puntuacion, &c.Comentario, &c.Activo, &c.FechaCreacion, &c.FechaModificacion)
		list = append(list, c)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetCalificacionByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var c models.Calificacion
	err := config.DB.QueryRow(
		`SELECT id_calificacion, id_intercambio, id_usuario_califica, id_usuario_calificado, puntuacion, comentario, activo, fecha_creacion, fecha_modificacion FROM "Transacciones_comunicacion"."Calificacion" WHERE id_calificacion=$1`, id).
		Scan(&c.ID_Calificacion, &c.ID_Intercambio, &c.ID_UsuarioCalifica, &c.ID_UsuarioCalificado, &c.Puntuacion, &c.Comentario, &c.Activo, &c.FechaCreacion, &c.FechaModificacion)

	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Calificacion no encontrada"})
		return
	}
	respondJSON(w, 200, c)
}

//create calificacion
func CreateCalificacion(w http.ResponseWriter, r *http.Request) {
	var c models.Calificacion
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Transacciones_comunicacion"."Calificacion" (id_intercambio, id_usuario_califica, id_usuario_calificado, puntuacion, comentario, activo) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id_calificacion`,
		c.ID_Intercambio, c.ID_UsuarioCalifica, c.ID_UsuarioCalificado, c.Puntuacion, c.Comentario, c.Activo,
	).Scan(&c.ID_Calificacion)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, c)
}

//update calificacion
func UpdateCalificacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var c models.Calificacion
	json.NewDecoder(r.Body).Decode(&c)
	_, err := config.DB.Exec(
		`UPDATE "Transacciones_comunicacion"."Calificacion" SET puntuacion=$1, comentario=$2, activo=$3 WHERE id_calificacion=$4`,
		c.Puntuacion, c.Comentario, c.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Calificacion actualizada correctamente"})
}

//delete calificacion
func DeleteCalificacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Transacciones_comunicacion"."Calificacion" WHERE id_calificacion=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Calificacion eliminada correctamente"})
}
