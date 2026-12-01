package controllers

import (
	"api_mid_yoplay/helper"
	"api_mid_yoplay/models"
	"encoding/json"
	"net/http"

	beego "github.com/beego/beego/v2/server/web"
)

type MidLoginGoogleController struct{
	beego.Controller
}


func (c *MidLoginGoogleController) IniciarSesionGoogle(){
	var request models.LoginGoogle

	err:= json.NewDecoder(c.Ctx.Request.Body).Decode(&request)
	if err != nil{
		c.Ctx.Output.SetStatus(http.StatusBadRequest)
		c.Data["json"] = map[string]string{
			"mensaje":"No fue posible leer la peticion",
		}
		c.ServeJSON()
		return
	}
	ctx := c.Ctx.Request.Context()

	usuarioGoogle, err := helper.ValidarTokenGoogle(ctx, request.Token)
	if err != nil{
		c.Ctx.Output.SetStatus(http.StatusUnauthorized)
		c.Data["json"] = map[string]string{
			"mensaje":"No fue posible autenticar co Google",
		}
		c.ServeJSON()
		return
	}
	idUsuario, err := helper.ObtenerCorreoUsuario(usuarioGoogle.Correo)
	if err != nil{
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]string{
			"mensaje":"No fue posible autenticar el usuasuario con el CRUD",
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
	if idUsuario.Activo == false{
		c.Ctx.Output.SetStatus(http.StatusForbidden)
		c.Data["json"] = map[string]string{
			"mensaje": "El usuario no está activo",
		}
		c.ServeJSON()
		return
	}
}