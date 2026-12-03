package controllers

import (
	"api_mid_yoplay/helper"
	"api_mid_yoplay/models"
	"encoding/json"
	"golang.org/x/crypto/bcrypt"
	"net/http"

	beego "github.com/beego/beego/v2/server/web"
)

type MidLoginGoogleController struct {
	beego.Controller
}

func (c *MidLoginGoogleController) IniciarSesionGoogle() {
	var request models.LoginGoogle

	err := json.NewDecoder(c.Ctx.Request.Body).Decode(&request)
	if err != nil {
		c.Ctx.Output.SetStatus(http.StatusBadRequest)
		c.Data["json"] = map[string]string{
			"mensaje": "No fue posible leer la peticion",
		}
		c.ServeJSON()
		return
	}
	ctx := c.Ctx.Request.Context()

	usuarioGoogle, err := helper.ValidarTokenGoogle(ctx, request.Token)
	if err != nil {
		c.Ctx.Output.SetStatus(http.StatusUnauthorized)
		c.Data["json"] = map[string]string{
			"mensaje": "No fue posible autenticar co Google",
		}
		c.ServeJSON()
		return
	}
	idUsuario, err := helper.ObtenerCorreoUsuario(usuarioGoogle.Correo)
	if err != nil {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]string{
			"codigo": "UsuarioNoEncontrado",
			"mensaje": "No fue posible autenticar el usuasuario con el CRUD",
		}
		c.ServeJSON()
		return
	}
	if idUsuario.ID <= 0 {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]string{
			"codigo": "UsuarioNoEncontrado",
			"mensaje": "EL usuario no se encuentra registrado",
		}
		c.ServeJSON()
		return
	}
	if idUsuario.Activo == false {
		c.Ctx.Output.SetStatus(http.StatusForbidden)
		c.Data["json"] = map[string]string{
			"codigo": "UsuarioNoActivo",
			"mensaje": "El usuario no está activo",
		}
		c.ServeJSON()
		return
	}
	if idUsuario.IdGoogle == nil || *idUsuario.IdGoogle == "" {

		err = helper.VincularIdGoogle(
			idUsuario.ID,
			usuarioGoogle.Subject,
		)
		if err != nil {
			c.Ctx.Output.SetStatus(http.StatusInternalServerError)
			c.Data["json"] = map[string]string{
				"codigo": "VinculacionFallida",
				"mensaje": "No fue posible vincular la cuenta de GOOGLE",
			}
			c.ServeJSON()
			return
		}
	} else if *idUsuario.IdGoogle != usuarioGoogle.Subject {
		c.Ctx.Output.SetStatus(http.StatusForbidden)
		c.Data["json"] = map[string]string{
			"mensaje": "La cuenta de google no coincide con la cuenta del usuario",
		}
		c.ServeJSON()
		return
	}
	c.Ctx.Output.SetStatus(http.StatusOK)
	c.Data["json"] = map[string]interface{}{
		"mensaje":    "Inicio de sesion exitoso",
		"id_usuario": idUsuario.ID,
	}
	c.ServeJSON()
}

func (c *MidLoginGoogleController) VincularGoogle() {
	var request models.VincularGoogle

	err := json.NewDecoder(c.Ctx.Request.Body).Decode(&request)
	if err != nil {
		c.Ctx.Output.SetStatus(http.StatusBadRequest)
		c.Data["json"] = map[string]string{
			"mensaje": "No fue posible leer la peticion",
		}
		c.ServeJSON()
		return
	}
	ctx := c.Ctx.Request.Context()

	usuarioGoogle, err := helper.ValidarTokenGoogle(ctx, request.Token)
	if err != nil {
		c.Ctx.Output.SetStatus(http.StatusUnauthorized)
		c.Data["json"] = map[string]string{
			"mensaje": "No fue posible autenticar con Google",
		}
		c.ServeJSON()
		return
	}
	idUsuario, err := helper.ObtenerCorreoUsuario(usuarioGoogle.Correo)
	if err != nil {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]string{
			"mensaje": "No fue posible autenticar el usuasuario con el CRUD",
		}
		c.ServeJSON()
		return
	}
	if idUsuario.ID <= 0 {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]string{
			"mensaje": "El identificador del usuario no es valido",
		}
		c.ServeJSON()
		return
	}
	if idUsuario.Activo == false {
		c.Ctx.Output.SetStatus(http.StatusForbidden)
		c.Data["json"] = map[string]string{
			"mensaje": "El usuario no está activo",
		}
		c.ServeJSON()
		return
	}
	idContrasena, err := helper.ObtenerIdContrasena(idUsuario.ID)
	if idContrasena <= 0 || err != nil {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]string{
			"mensaje": "No fue posible obtener la contraseña del usuario",
		}
		c.ServeJSON()
		return
	}
	hashContrasena, err := helper.ObtenerHashContrasena(idContrasena)
	if hashContrasena == "" || err != nil {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]string{
			"mensaje": "No fue posible obtener la contraseña del usuario",
		}
		c.ServeJSON()
		return
	}
	err = bcrypt.CompareHashAndPassword(
		[]byte(hashContrasena),
		[]byte(request.Contrasena),
	)
	if err != nil {
		c.Ctx.Output.SetStatus(http.StatusUnauthorized)
		c.Data["json"] = map[string]string{
			"mensaje": "La contraseña no es correcta",
		}
		c.ServeJSON()
		return
	}

}
