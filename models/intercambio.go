package models

import "time"

type Intercambio struct {
	ID_Intercambio      int       `json:"id_intercambio"`
	ID_Publicacion      int       `json:"id_publicacion"`
	ID_UsuarioInteresado int      `json:"id_usuario_interesado"`
	Estado              string    `json:"estado"`
	MensajeInicial      string    `json:"mensaje_inicial"`
	Activo              bool      `json:"activo"`
	FechaCreacion       time.Time `json:"fecha_creacion"`
	FechaModificacion   time.Time `json:"fecha_modificacion"`
}
