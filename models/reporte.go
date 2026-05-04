package models

import "time"

type Reporte struct {
	ID_Reporte        int       `json:"id_reporte"`
	ID_Usuario        int       `json:"id_usuario"`
	ID_Publicacion    int       `json:"id_publicacion"`
	Descripcion       string    `json:"descripcion"`
	Estado            string    `json:"estado"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}
