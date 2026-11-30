package helper

import (
	"api_mid_yoplay/models"
	"context"
	"errors"
	"fmt"
	beego "github.com/beego/beego/v2/server/web"
	"google.golang.org/api/idtoken"
)

func ValidarTokenGoogle(ctx context.Context, token string)(*models.UsuarioGoogle, error){
	if token == ""{
		return nil, errors.New("el token es obligatorio")
	}

	clientID, err := beego.AppConfig.String("google_client_id")
	if err != nil || clientID == "" {
		return nil, errors.New("el cliente id de google no esta configurado")
	}

	payload, err := idtoken.Validate(ctx,token, clientID)
	if err !=nil{
		return nil, fmt.Errorf("No fue posible validar el token de google: %w", err)
	}
	if payload.Issuer != "accounts.google.com" && 
	payload.Issuer != "https://accounts.google.com"{
		return nil, errors.New("el emisor del token no es valido")
	}

	correo, ok := payload.Claims["email"].(string)

	if !ok || correo == ""{
		return nil, errors.New("No fue posible obtener el correo de google")
	}

	correoVerificado, ok := payload.Claims["email.verificado"].(bool)

	if !ok || !correoVerificado{
		return nil, errors.New("el correo de Google no esta verificado")
	}

	subject := payload.Subject
	if subject ==""{
		return nil, errors.New("No fue posible obtener el identificador de Google")
	}

	return &models.UsuarioGoogle{
		Subject: subject,
		Correo: correo,
	}, nil

}