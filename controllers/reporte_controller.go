package controllers

import (
	"Transacciones_GO_CRUD/config"
	"Transacciones_GO_CRUD/models"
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

