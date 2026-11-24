package controllers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	beego "github.com/beego/beego/v2/server/web"
)

// TorneosInscritosMIDController obtiene los torneos a los que el usuario está
// inscrito a través de la relación integrante -> equipo -> torneo del CRUD.
type TorneosInscritosMIDController struct {
	beego.Controller
}

func (c *TorneosInscritosMIDController) GetAll() {
	correo := strings.TrimSpace(c.GetString("correo"))
	if correo == "" {
		c.Ctx.Output.SetStatus(http.StatusBadRequest)
		c.Data["json"] = map[string]string{"error": "El correo del usuario es obligatorio."}
		c.ServeJSON()
		return
	}

	baseURL, err := beego.AppConfig.String("url_integrantes")
	if err != nil || strings.TrimSpace(baseURL) == "" {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]string{"error": "No está configurada la URL del servicio de integrantes."}
		c.ServeJSON()
		return
	}

	query := url.Values{}
	query.Set("query", "Correo:"+correo)
	targetURL := strings.TrimRight(baseURL, "/") + "?" + query.Encode()
	body, status, _, err := getServiceResponse(c.Ctx.Request.Context(), &http.Client{}, targetURL, c.Ctx.Request)
	if err != nil || status < http.StatusOK || status >= http.StatusMultipleChoices {
		c.Ctx.Output.SetStatus(http.StatusBadGateway)
		c.Data["json"] = map[string]string{"error": "No fue posible consultar las inscripciones del usuario."}
		c.ServeJSON()
		return
	}

	var respuesta struct {
		Data []map[string]interface{} `json:"Data"`
	}
	if err := json.Unmarshal(body, &respuesta); err != nil {
		c.Ctx.Output.SetStatus(http.StatusBadGateway)
		c.Data["json"] = map[string]string{"error": "El CRUD de integrantes devolvió una respuesta inválida."}
		c.ServeJSON()
		return
	}

	ids := make([]int, 0)
	vistos := make(map[int]struct{})
	for _, integrante := range respuesta.Data {
		id := idTorneoDelIntegrante(integrante)
		if id > 0 {
			if _, existe := vistos[id]; !existe {
				vistos[id] = struct{}{}
				ids = append(ids, id)
			}
		}
	}

	// Un usuario sin inscripciones recibe una colección vacía, nunca torneos de otro usuario.
	c.Data["json"] = ids
	c.ServeJSON()
}

func idTorneoDelIntegrante(integrante map[string]interface{}) int {
	equipo, ok := integrante["IdEquipo"].(map[string]interface{})
	if !ok {
		return 0
	}
	torneo, ok := equipo["IdTorneo"].(map[string]interface{})
	if !ok {
		return 0
	}
	valor, existe := torneo["Id"]
	if !existe {
		return 0
	}
	switch id := valor.(type) {
	case float64:
		return int(id)
	case string:
		resultado, _ := strconv.Atoi(id)
		return resultado
	default:
		return 0
	}
}
