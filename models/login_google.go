package models

type UsuarioGoogle struct {
	Subject string
	Correo  string
}

type LoginGoogle struct {
	Token string `json:"token"`
}

type VincularGoogle struct {
	Contrasena string `json:"contrasena"`
	Token  string `json:"token"`
}