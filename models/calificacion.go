package models

import "time"

type Calificacion struct {
	ID_Calificacion      int       `json:"id_calificacion"`
	ID_Intercambio       int       `json:"id_intercambio"`
	ID_UsuarioCalifica   int       `json:"id_usuario_califica"`
	ID_UsuarioCalificado int       `json:"id_usuario_calificado"`
	Puntuacion           int       `json:"puntuacion"`
	Comentario           string    `json:"comentario"`
	Activo               bool      `json:"activo"`
	FechaCreacion        time.Time `json:"fecha_creacion"`
	FechaModificacion    time.Time `json:"fecha_modificacion"`
}
