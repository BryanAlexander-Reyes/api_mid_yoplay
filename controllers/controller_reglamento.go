
package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	beego "github.com/beego/beego/v2/server/web"
)

type ReglaEntrada struct {
    Regla string `json:"regla"`
}

type ReglamentoEntrada struct {
    IDTorneo         int            `json:"id_torneo"`
    IDTipoReglamento int            `json:"id_tipo_reglamento"`
    IDTipoDeporte    int            `json:"id_tipo_deporte"`
    Idioma           string         `json:"idioma"`
    Reglas           []ReglaEntrada `json:"reglas"`
}
type ReglamentoMIDController struct {
	beego.Controller
}

func solicitudReglamento(
	metodo string,
	direccion string,
	datos interface{},
) ([]byte, int, error) {
	var cuerpo io.Reader

	if datos != nil {
		contenido, err := json.Marshal(datos)
		if err != nil {
			return nil, 0, err
		}
		cuerpo = bytes.NewBuffer(contenido)
	}

	solicitud, err := http.NewRequest(metodo, direccion, cuerpo)
	if err != nil {
		return nil, 0, err
	}

	solicitud.Header.Set("Content-Type", "application/json")

	cliente := &http.Client{
		Timeout: 10 * time.Second,
	}

	respuesta, err := cliente.Do(solicitud)
	if err != nil {
		return nil, 0, err
	}
	defer respuesta.Body.Close()

	contenido, err := io.ReadAll(respuesta.Body)
	if err != nil {
		return nil, respuesta.StatusCode, err
	}

	if respuesta.StatusCode < 200 || respuesta.StatusCode >= 300 {
		return contenido, respuesta.StatusCode,
			fmt.Errorf("el CRUD respondió con estado %d: %s",
				respuesta.StatusCode, string(contenido))
	}

	return contenido, respuesta.StatusCode, nil
}
func consultarDatosReglamento(
    metodo string,
    direccion string,
    datos interface{},
    destino interface{},
) error {

    contenido, _, err := solicitudReglamento(
        metodo,
        direccion,
        datos,
    )

    if err != nil {
        return err
    }

    var respuesta struct {
        Success bool            `json:"success"`
        Status  int             `json:"status"`
        Data    json.RawMessage `json:"Data"`
    }

    if err := json.Unmarshal(contenido, &respuesta); err != nil {
        return err
    }

    if !respuesta.Success ||
        (respuesta.Status != 200 && respuesta.Status != 201) {
        return fmt.Errorf("el CRUD rechazó la solicitud")
    }

    if len(respuesta.Data) == 0 {
        return fmt.Errorf("el CRUD no devolvió datos")
    }

    return json.Unmarshal(respuesta.Data, destino)
}


func (c *ReglamentoMIDController) CrearReglamento() {

    responder := func(status int, mensaje string) {
        c.Ctx.Output.SetStatus(status)
        c.Data["json"] = map[string]interface{}{
            "ok":      status >= 200 && status < 300,
            "Mensaje": mensaje,
        }
        c.ServeJSON()
    }

    var request ReglamentoEntrada

    if err := json.Unmarshal(
        c.Ctx.Input.RequestBody,
        &request,
    ); err != nil {
        responder(400, "El JSON del reglamento no es válido")
        return
    }

    // 1. Validar los identificadores.

    if request.IDTorneo <= 0 {
        responder(400, "El torneo es obligatorio")
        return
    }

    if request.IDTipoReglamento <= 0 {
        responder(400, "El tipo de reglamento es obligatorio")
        return
    }

    if request.IDTipoDeporte <= 0 {
        responder(400, "El tipo de deporte es obligatorio")
        return
    }

    request.Idioma = strings.TrimSpace(request.Idioma)

    if request.Idioma == "" {
        responder(400, "El idioma es obligatorio")
        return
    }

    // 2. Validar las reglas.

    if len(request.Reglas) == 0 {
        responder(400, "Debe registrar mínimo una regla")
        return
    }

    descripciones := make([]string, 0)

    for i, regla := range request.Reglas {

        descripcion := strings.TrimSpace(regla.Regla)

        if descripcion == "" {
            responder(400, fmt.Sprintf(
                "La regla %d no puede estar vacía", i+1,
            ))
            return
        }

        descripciones = append(descripciones, descripcion)
    }

    // 3. Obtener las URLs de los CRUD.

    urls := make(map[string]string)

    for _, clave := range []string{
        "url_torneos",
        "url_reglamentos",
        "url_reglas",
        "url_tipo_reglamento",
    } {
        direccion, err := beego.AppConfig.String(clave)

        if err != nil || strings.TrimSpace(direccion) == "" {
            responder(500, "No está configurada: "+clave)
            return
        }

        urls[clave] = strings.TrimRight(
            strings.TrimSpace(direccion), "/",
        )
    }

    // 4. Verificar el torneo.

    var torneo struct {
        Id            int
        IdTipoDeporte int
        Activo        bool
    }

    err := consultarDatosReglamento(
        http.MethodGet,
        fmt.Sprintf("%s/%d",
            urls["url_torneos"],
            request.IDTorneo,
        ),
        nil,
        &torneo,
    )

    if err != nil {
        responder(502, "No se pudo verificar el torneo")
        return
    }

    if torneo.Id != request.IDTorneo || !torneo.Activo {
        responder(400, "El torneo no existe o está inactivo")
        return
    }

    if torneo.IdTipoDeporte != request.IDTipoDeporte {
        responder(400, "El deporte no corresponde al torneo")
        return
    }

    // 5. Verificar el tipo de reglamento.

    var tipoReglamento struct {
        Id          int
        Activo      bool
        TipoDeporte struct {
            Id int
        }
    }

    err = consultarDatosReglamento(
        http.MethodGet,
        fmt.Sprintf("%s/%d",
            urls["url_tipo_reglamento"],
            request.IDTipoReglamento,
        ),
        nil,
        &tipoReglamento,
    )

    if err != nil {
        responder(502, "No se pudo consultar el tipo de reglamento")
        return
    }

    if tipoReglamento.Id != request.IDTipoReglamento ||
        !tipoReglamento.Activo ||
        tipoReglamento.TipoDeporte.Id != torneo.IdTipoDeporte {

        responder(400, "El tipo de reglamento no corresponde al deporte")
        return
    }

    // 6. Verificar que el torneo no tenga otro reglamento.

    var existentes []struct {
        Id int
    }

    err = consultarDatosReglamento(
        http.MethodGet,
        fmt.Sprintf("%s?query=IdTorneo__Id:%d",
            urls["url_reglamentos"],
            request.IDTorneo,
        ),
        nil,
        &existentes,
    )

    if err != nil {
        responder(502, "No se pudieron consultar los reglamentos existentes")
        return
    }

    if len(existentes) > 0 {
        responder(409, "El torneo ya tiene un reglamento registrado")
        return
    }

    // 7. Crear las reglas en el CRUD Clase.

    datosReglas := map[string]interface{}{
        "CantidadReglas": len(descripciones),
        "Descripcion":    strings.Join(descripciones, "\n"),
        "Activo":         true,
    }

    var reglasCreadas struct {
        Id int
    }

    err = consultarDatosReglamento(
        http.MethodPost,
        urls["url_reglas"],
        datosReglas,
        &reglasCreadas,
    )

    if err != nil || reglasCreadas.Id <= 0 {
        responder(502, "No se pudo confirmar la creación de las reglas")
        return
    }

    // 8. Crear el reglamento.

    datosReglamento := map[string]interface{}{
        "IdTorneo": map[string]interface{}{
            "Id": torneo.Id,
        },
        "IdTipoReglamento": request.IDTipoReglamento,
        "IdTipoDeporte":    torneo.IdTipoDeporte,
        "IdReglas":         reglasCreadas.Id,
        "Idioma":           request.Idioma,
        "Activo":           true,
    }

    var reglamentoCreado struct {
        Id int
    }

    err = consultarDatosReglamento(
        http.MethodPost,
        urls["url_reglamentos"],
        datosReglamento,
        &reglamentoCreado,
    )

    if err != nil || reglamentoCreado.Id <= 0 {

        c.Ctx.Output.SetStatus(http.StatusBadGateway)

        c.Data["json"] = map[string]interface{}{
            "ok":        false,
            "Mensaje":   "Las reglas se crearon, pero no se pudo confirmar la creación del reglamento",
            "id_reglas": reglasCreadas.Id,
            "id_torneo": torneo.Id,
        }

        c.ServeJSON()
        return
    }

    // 9. Confirmar la creación.

    c.Ctx.Output.SetStatus(http.StatusCreated)

    c.Data["json"] = map[string]interface{}{
        "ok":            true,
        "Mensaje":       "Reglamento y reglas creados correctamente",
        "id_reglamento": reglamentoCreado.Id,
        "id_torneo":     torneo.Id,
        "id_reglas":     reglasCreadas.Id,
        "cantidad_reglas": len(descripciones),
    }

    c.ServeJSON()
}