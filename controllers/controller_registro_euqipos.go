package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/beego/beego/v2/server/web"
)

type Integrante struct {
	Nombre   string `json:"nombre"`
	Posicion string `json:"posicion"`
	Numero   string `json:"numero"`
	Correo   string `json:"correo"`
	Telefono string `json:"telefono"`
}

type Equipos struct {
	IdTorneo     int          `json:"id_torneo"`
	IdUsuario    int          `json:"id_usuario"`
	NombreEquipo string       `json:"nombre_equipo"`
	Categoria    string       `json:"categoria"`
	Region       string       `json:"region"`
	Integrantes  []Integrante `json:"integrantes"`
}

type EquipoMIDController struct {
	web.Controller
}

func solicitudEquipo(metodo, direccion string, datos interface{}) ([]byte, int, error) {
	var cuerpo io.Reader

	if datos != nil {
		contenido, err := json.Marshal(datos)
		if err != nil {
			return nil, 0, err
		}
		cuerpo = bytes.NewReader(contenido)
	}

	solicitud, err := http.NewRequest(metodo, direccion, cuerpo)
	if err != nil {
		return nil, 0, err
	}

	solicitud.Header.Set("Content-Type", "application/json")

	cliente := &http.Client{
		Timeout: 15 * time.Second,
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

	return contenido, respuesta.StatusCode, nil
}

func obtenerIDEquipo(contenido []byte) (int, error) {
	var datos map[string]interface{}

	if err := json.Unmarshal(contenido, &datos); err != nil {
		return 0, err
	}

	for _, clave := range []string{
		"id_equipo", "IdEquipo", "IDEquipo", "id", "Id", "ID",
	} {
		if valor, existe := datos[clave]; existe {
			switch numero := valor.(type) {
			case float64:
				if numero > 0 {
					return int(numero), nil
				}
			case string:
				var id int
				if _, err := fmt.Sscanf(numero, "%d", &id); err == nil && id > 0 {
					return id, nil
				}
			}
		}
	}

	for _, clave := range []string{"data", "Data", "datos", "resultado"} {
		if valor, existe := datos[clave]; existe {
			contenidoInterno, err := json.Marshal(valor)
			if err == nil {
				if id, err := obtenerIDEquipo(contenidoInterno); err == nil {
					return id, nil
				}
			}
		}
	}

	return 0, fmt.Errorf("el CRUD no devolvió un identificador válido para el equipo")
}

func (c *EquipoMIDController) Post() {
	var equipo Equipos

	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &equipo); err != nil {
		c.Ctx.Output.SetStatus(http.StatusBadRequest)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"mensaje": "El formato de los datos no es válido",
		}
		c.ServeJSON()
		return
	}

	equipo.NombreEquipo = strings.TrimSpace(equipo.NombreEquipo)
	equipo.Categoria = strings.TrimSpace(equipo.Categoria)
	equipo.Region = strings.TrimSpace(equipo.Region)

	if equipo.IdTorneo <= 0 {
		c.Ctx.Output.SetStatus(http.StatusBadRequest)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"mensaje": "Debe seleccionar un torneo válido",
		}
		c.ServeJSON()
		return
	}

	if equipo.IdUsuario <= 0 {
		c.Ctx.Output.SetStatus(http.StatusBadRequest)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"mensaje": "El identificador del usuario no es válido",
		}
		c.ServeJSON()
		return
	}

	if equipo.NombreEquipo == "" || equipo.Region == "" {
		c.Ctx.Output.SetStatus(http.StatusBadRequest)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"mensaje": "El nombre del equipo y la región son obligatorios",
		}
		c.ServeJSON()
		return
	}

	if len(equipo.Integrantes) == 0 {
		c.Ctx.Output.SetStatus(http.StatusBadRequest)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"mensaje": "Debe registrar al menos un integrante",
		}
		c.ServeJSON()
		return
	}
	cantidadCapitanes := 0

	for i := range equipo.Integrantes {
		equipo.Integrantes[i].Nombre = strings.TrimSpace(equipo.Integrantes[i].Nombre)
		equipo.Integrantes[i].Posicion = strings.TrimSpace(equipo.Integrantes[i].Posicion)
		equipo.Integrantes[i].Numero = strings.TrimSpace(equipo.Integrantes[i].Numero)
		equipo.Integrantes[i].Correo = strings.TrimSpace(equipo.Integrantes[i].Correo)
		equipo.Integrantes[i].Telefono = strings.TrimSpace(equipo.Integrantes[i].Telefono)

		if equipo.Integrantes[i].Nombre == "" || equipo.Integrantes[i].Posicion == "" || !regexp.MustCompile(`^[0-9]{1,3}$`).MatchString(equipo.Integrantes[i].Numero) {
			c.Ctx.Output.SetStatus(http.StatusBadRequest)
			c.Data["json"] = map[string]interface{}{
				"ok":      false,
				"mensaje": fmt.Sprintf("El integrante %d debe tener nombre, posición y número válido", i+1),
			}
			c.ServeJSON()
			return
		}
		if strings.EqualFold(equipo.Integrantes[i].Posicion, "Capitán") || strings.EqualFold(equipo.Integrantes[i].Posicion, "Capitan") {
			cantidadCapitanes++
			equipo.Integrantes[i].Posicion = "Capitán"

			if !regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`).MatchString(equipo.Integrantes[i].Correo) {
				c.Ctx.Output.SetStatus(http.StatusBadRequest)
				c.Data["json"] = map[string]interface{}{
					"ok":      false,
					"mensaje": "El Capitan debe de tener un correo valido",
					"codigo":  "CorreoCapitanInvalido",
				}
				c.ServeJSON()
				return
			}
			if !regexp.MustCompile(`^[0-9]+$`).MatchString(equipo.Integrantes[i].Telefono) {
				c.Ctx.Output.SetStatus(http.StatusBadRequest)
				c.Data["json"] = map[string]interface{}{
					"ok":      false,
					"mensaje": "El capitán debe tener un teléfono válido",
					"codigo":  "TelefonoCapitanInvalido",
				}
				c.ServeJSON()
				return
			}
		}
	}
	if cantidadCapitanes != 1 {
		c.Ctx.Output.SetStatus(http.StatusBadRequest)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"mensaje": "El equipo debe tener exactamente un capitán",
			"codigo":  "CantidadCapitanesInvalida",
		}
		c.ServeJSON()
		return
	}

	urlEquipos, err := web.AppConfig.String("url_equipos")
	if err != nil || strings.TrimSpace(urlEquipos) == "" {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"mensaje": "No está configurada la URL del CRUD de equipos",
		}
		c.ServeJSON()
		return
	}

	urlIntegrantes, err := web.AppConfig.String("url_integrantes")
	if err != nil || strings.TrimSpace(urlIntegrantes) == "" {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"mensaje": "No está configurada la URL del CRUD de integrantes",
		}
		c.ServeJSON()
		return
	}

	datosEquipo := map[string]interface{}{
		"IdTorneo": map[string]interface{}{
			"Id": equipo.IdTorneo,
		},
		"IdUsuario":         equipo.IdUsuario,
		"NombreEquipo":      equipo.NombreEquipo,
		"Categoria":         equipo.Categoria,
		"Region":            equipo.Region,
		"CantidadJugadores": len(equipo.Integrantes),
		"Activo":            true,
	}

	respuestaEquipo, estado, err := solicitudEquipo(
		http.MethodPost,
		urlEquipos,
		datosEquipo,
	)

	if err != nil || estado < 200 || estado >= 300 {
		c.Ctx.Output.SetStatus(http.StatusBadGateway)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"mensaje": "No se pudo registrar el equipo en el CRUD",
			"detalle": string(respuestaEquipo),
		}
		c.ServeJSON()
		return
	}

	idEquipo, err := obtenerIDEquipo(respuestaEquipo)
	if err != nil {
		c.Ctx.Output.SetStatus(http.StatusBadGateway)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"mensaje": "El equipo se creó, pero no se pudo obtener su identificador",
			"detalle": string(respuestaEquipo),
		}
		c.ServeJSON()
		return
	}

	integrantesCreados := make([]map[string]interface{}, 0, len(equipo.Integrantes))

	for _, integrante := range equipo.Integrantes {
		datosIntegrante := map[string]interface{}{
			"IdEquipo": map[string]interface{}{
				"Id": idEquipo,
			},
			"Nombre":   integrante.Nombre,
			"Posicion": integrante.Posicion,
			"Numero":   integrante.Numero,
			"Activo":   true,
		}
		// Campos opcionales
		if integrante.Correo != "" {
			datosIntegrante["Correo"] = integrante.Correo
		}

		if integrante.Telefono != "" {
			datosIntegrante["Telefono"] = integrante.Telefono
		}

		_, estado, err := solicitudEquipo(
			http.MethodPost,
			urlIntegrantes,
			datosIntegrante,
		)

		if err != nil || estado < 200 || estado >= 300 {
			urlEliminarEquipo := fmt.Sprintf(
				"%s/%d",
				strings.TrimRight(urlEquipos, "/"),
				idEquipo,
			)
			_, estadoEliminar, errEliminar := solicitudEquipo(
				http.MethodDelete,
				urlEliminarEquipo,
				nil,
			)
			if errEliminar != nil ||
				estadoEliminar < 200 ||
				estadoEliminar >= 300 {

				c.Ctx.Output.SetStatus(http.StatusInternalServerError)
				c.Data["json"] = map[string]interface{}{
					"ok":        false,
					"mensaje":   "No fue posible completar ni revertir el registro del equipo",
					"codigo":    "ErrorRollback",
					"id_equipo": idEquipo,
				}
				c.ServeJSON()
				return
			}
			c.Ctx.Output.SetStatus(http.StatusBadGateway)
			c.Data["json"] = map[string]interface{}{
				"ok":        false,
				"mensaje":  "No fue posible completar el registro del equipo",
				"codigo" : "ErrorRegistroEquipo",
			}
			c.ServeJSON()
			return
		}

		integrantesCreados = append(integrantesCreados, map[string]interface{}{
			"nombre":   integrante.Nombre,
			"posicion": integrante.Posicion,
			"numero": integrante.Numero,
			"correo":   integrante.Correo,
			"telefono": integrante.Telefono,
		})
	}

	c.Ctx.Output.SetStatus(http.StatusCreated)
	c.Data["json"] = map[string]interface{}{
		"ok":      true,
		"mensaje": "Equipo e integrantes registrados correctamente",
		"equipo": map[string]interface{}{
			"id_equipo":          idEquipo,
			"id_torneo":          equipo.IdTorneo,
			"id_usuario":         equipo.IdUsuario,
			"nombre_equipo":      equipo.NombreEquipo,
			"categoria":          equipo.Categoria,
			"region":             equipo.Region,
			"cantidad_jugadores": len(equipo.Integrantes),
		},
		"integrantes": integrantesCreados,
	}
	c.ServeJSON()
}
