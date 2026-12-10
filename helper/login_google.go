package helper

import (
	"api_mid_yoplay/models"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	"google.golang.org/api/idtoken"
)

func ValidarTokenGoogle(ctx context.Context, token string) (*models.UsuarioGoogle, error) {
	if token == "" {
		return nil, errors.New("el token es obligatorio")
	}

	clientID, err := beego.AppConfig.String("googleClientID")
	if err != nil || clientID == "" {
		return nil, errors.New("el cliente id de google no esta configurado")
	}

	payload, err := idtoken.Validate(ctx, token, clientID)
	if err != nil {
		return nil, fmt.Errorf("No fue posible validar el token de google: %w", err)
	}
	if payload.Issuer != "accounts.google.com" &&
		payload.Issuer != "https://accounts.google.com" {
		return nil, errors.New("el emisor del token no es valido")
	}

	correo, ok := payload.Claims["email"].(string)

	if !ok || correo == "" {
		return nil, errors.New("No fue posible obtener el correo de google")
	}

	correoVerificado, ok := payload.Claims["email_verified"].(bool)

	if !ok || !correoVerificado {
		return nil, errors.New("el correo de Google no esta verificado")
	}

	validarDominio := strings.HasSuffix(correo, "@gmail.com")
	if !validarDominio {
		return nil, errors.New("el correo no pertenece al dominio de Gmail")
	}

	subject := payload.Subject
	if subject == "" {
		return nil, errors.New("No fue posible obtener el identificador de Google")
	}

	return &models.UsuarioGoogle{
		Subject: subject,
		Correo:  correo,
	}, nil

}

func VincularIdGoogle(idUsuario int, IdGoogle string) error {
	urlUsuario, err := beego.AppConfig.String("url_usuario")
	if err != nil || urlUsuario == "" {
		return errors.New("No fue posible obtner la Url del usuario")
	}
	urlConsulta := urlUsuario + "/" + strconv.Itoa(idUsuario) + "/google"

	solicitud := map[string]string{
		"id_google": IdGoogle,
	}
	cuerpo, err := json.Marshal(solicitud)
	if err != nil {
		return fmt.Errorf("No fue posible convertir la solicitud a JSON: %w", err)
	}

	peticion, err := http.NewRequest(http.MethodPut, urlConsulta, bytes.NewBuffer(cuerpo))
	if err != nil {
		return fmt.Errorf("No fue posible crear la solicitud: %w", err)
	}
	peticion.Header.Set("Content-Type", "application/json")

	cliente := &http.Client{
		Timeout: 10 * time.Second,
	}

	respuesta, err := cliente.Do(peticion)
	if err != nil {
		return fmt.Errorf("No fue posible ejecutar la solicitud: %w", err)
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		return fmt.Errorf("El crud respondio con el estao: %d", respuesta.StatusCode)
	}

	return nil
}
