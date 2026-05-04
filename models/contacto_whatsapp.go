package models

import "time"

type ContactoWhatsApp struct {
	ID_Contacto          int       `json:"id_contacto"`
	ID_Publicacion       int       `json:"id_publicacion"`
	ID_UsuarioInteresado int       `json:"id_usuario_interesado"`
	ID_UsuarioPropietario int      `json:"id_usuario_propietario"`
	Activo               bool      `json:"activo"`
	FechaCreacion        time.Time `json:"fecha_creacion"`
	FechaModificacion    time.Time `json:"fecha_modificacion"`
}
