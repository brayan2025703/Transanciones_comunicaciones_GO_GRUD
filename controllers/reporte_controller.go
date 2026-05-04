package controllers

import (
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/config"
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllReporte(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_reporte, id_usuario, id_publicacion, descripcion, estado, activo, fecha_creacion, fecha_modificacion FROM "Transacciones_comunicacion"."Reporte"`)

	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.Reporte
	for rows.Next() {
		var rep models.Reporte
		rows.Scan(&rep.ID_Reporte, &rep.ID_Usuario, &rep.ID_Publicacion, &rep.Descripcion, &rep.Estado, &rep.Activo, &rep.FechaCreacion, &rep.FechaModificacion)
		list = append(list, rep)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetReporteByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var rep models.Reporte
	err := config.DB.QueryRow(
		`SELECT id_reporte, id_usuario, id_publicacion, descripcion, estado, activo, fecha_creacion, fecha_modificacion FROM "Transacciones_comunicacion"."Reporte" WHERE id_reporte=$1`, id).
		Scan(&rep.ID_Reporte, &rep.ID_Usuario, &rep.ID_Publicacion, &rep.Descripcion, &rep.Estado, &rep.Activo, &rep.FechaCreacion, &rep.FechaModificacion)

	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Reporte no encontrado"})
		return
	}
	respondJSON(w, 200, rep)
}

//create reporte
func CreateReporte(w http.ResponseWriter, r *http.Request) {
	var rep models.Reporte
	if err := json.NewDecoder(r.Body).Decode(&rep); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Transacciones_comunicacion"."Reporte" (id_usuario, id_publicacion, descripcion, estado, activo) VALUES ($1,$2,$3,$4,$5) RETURNING id_reporte`,
		rep.ID_Usuario, rep.ID_Publicacion, rep.Descripcion, rep.Estado, rep.Activo,
	).Scan(&rep.ID_Reporte)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, rep)
}

//update reporte
func UpdateReporte(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var rep models.Reporte
	json.NewDecoder(r.Body).Decode(&rep)
	_, err := config.DB.Exec(
		`UPDATE "Transacciones_comunicacion"."Reporte" SET descripcion=$1, estado=$2, activo=$3 WHERE id_reporte=$4`,
		rep.Descripcion, rep.Estado, rep.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Reporte actualizado correctamente"})
}

//delete reporte
func DeleteReporte(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Transacciones_comunicacion"."Reporte" WHERE id_reporte=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Reporte eliminado correctamente"})
}
