package controllers

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"api_mid_yoplay/helper"
	"api_mid_yoplay/models"

	beego "github.com/beego/beego/v2/server/web"
)
type TorneoPDFController struct {
	beego.Controller
}

type ReglamentoPDFCRUD struct {
	Id               int    `json:"Id"`
	IdTipoReglamento int    `json:"IdTipoReglamento"`
	IdReglas         int    `json:"IdReglas"`
	Idioma           string `json:"Idioma"`
	Activo           bool   `json:"Activo"`
}

type ReglasPDFCRUD struct {
	Id             int    `json:"Id"`
	CantidadReglas int    `json:"CantidadReglas"`
	Descripcion    string `json:"Descripcion"`
	Activo         bool   `json:"Activo"`
}
type TorneoPDFCRUD struct {
	Id                 int    `json:"Id"`
	IdTipoDeporte      int    `json:"IdTipoDeporte"`
	NombreTorneo       string `json:"NombreTorneo"`
	Objetivo           string `json:"Objetivo"`
	Ubicacion          string `json:"Ubicacion"`
	FechaInicio        string `json:"FechaInicio"`
	FechaFin           string `json:"FechaFin"`
	FechaCierre        string `json:"FechaCierre"`
	CantidadEquipo     int    `json:"CantidadEquipo"`
	IdTipoDistribucion int    `json:"IdTipoDistribucion"`
	CantidadGrupos     int    `json:"CantidadGrupos"`
}
type DeportePDFCRUD struct {
	Id            int    `json:"Id"`
	NombreDeporte string `json:"NombreDeporte"`
}

type DistribucionPDFCRUD struct {
	Id       int    `json:"Id"`
	Divicion string `json:"Divicion"`
}
type TipoReglamentoPDFCRUD struct {
	Id          int    `json:"Id"`
	NombreTipo  string `json:"NombreTipo"`
	Activo      bool   `json:"Activo"`
	TipoDeporte struct {
		Id int `json:"Id"`
	} `json:"TipoDeporte"`
}
type PremiacionPDFCRUD struct {
	Id                 int    `json:"Id"`
	CantidadPremiacion int    `json:"CantidadPremiacion"`
	Descripcion        string `json:"Descripcion"`
	Activo             bool   `json:"Activo"`
}

func consultarDatosTorneoPDF(
	ctx context.Context,
	idTorneo int,
) (models.TorneoPDF, error) {
	var datosPDF models.TorneoPDF
	var torneo TorneoPDFCRUD

	if idTorneo <= 0 {
		return datosPDF, fmt.Errorf("el ID del torneo no es válido")
	}

	direccion, err := beego.AppConfig.String("url_torneos")

	if err != nil || strings.TrimSpace(direccion) == "" {
		return datosPDF, fmt.Errorf("no está configurada la URL de torneos")
	}

	direccion = strings.TrimRight(
		strings.TrimSpace(direccion), "/",
	)

	err = consultarCRUD(
		ctx,
		fmt.Sprintf("%s/%d", direccion, idTorneo),
		&torneo,
	)

	if err != nil {
		return datosPDF, fmt.Errorf(
			"no fue posible consultar el torneo: %w", err,
		)
	}
	if torneo.Id != idTorneo {
		return datosPDF, fmt.Errorf("no se encontró el torneo solicitado")
	}
	datosPDF.IdTorneo = torneo.Id
	datosPDF.NombreTorneo = torneo.NombreTorneo
	datosPDF.Ubicacion = torneo.Ubicacion
	datosPDF.Objetivo = torneo.Objetivo
	datosPDF.FechaInicio = torneo.FechaInicio
	datosPDF.FechaFin = torneo.FechaFin
	datosPDF.CantidadEquipo = torneo.CantidadEquipo
	datosPDF.CantidadGrupos = torneo.CantidadGrupos
	if strings.TrimSpace(datosPDF.FechaFin) == "" {
		datosPDF.FechaFin = torneo.FechaCierre
	}

	// Consultar el deporte.

	urlDeporte, err := obtenerURLPDF("url_tipo_deporte")
	if err != nil {
		return datosPDF, err
	}
	var deporte DeportePDFCRUD
	err = consultarCRUD(
		ctx,
		fmt.Sprintf("%s/%d", urlDeporte, torneo.IdTipoDeporte),
		&deporte,
	)
	if err != nil {
		return datosPDF, fmt.Errorf(
			"no fue posible consultar el deporte: %w", err,
		)
	}
	if deporte.Id != torneo.IdTipoDeporte || deporte.Id <= 0 {
		return datosPDF, fmt.Errorf("no se encontró el deporte")
	}
	datosPDF.Deporte = deporte.NombreDeporte

	// Consultar el tipo de distribución.

	urlDistribucion, err := obtenerURLPDF("url_tipo_distribucion")
	if err != nil {
		return datosPDF, err
	}
	var distribucion DistribucionPDFCRUD
	err = consultarCRUD(
		ctx,
		fmt.Sprintf("%s/%d", urlDistribucion, torneo.IdTipoDistribucion),
		&distribucion,
	)
	if err != nil {
		return datosPDF, fmt.Errorf(
			"no fue posible consultar la distribución: %w", err,
		)
	}
	if distribucion.Id != torneo.IdTipoDistribucion || distribucion.Id <= 0 {
		return datosPDF, fmt.Errorf("no se encontró la distribución")
	}
	datosPDF.TipoDistribucion = distribucion.Divicion

	// Consultar el reglamento del torneo.

	urlReglamento, err := obtenerURLPDF("url_reglamentos")
	if err != nil {
		return datosPDF, err
	}
	reglamentos, err := consultarListaCRUD[ReglamentoPDFCRUD](
		ctx,
		fmt.Sprintf(
			"%s?query=IdTorneo__Id:%d",
			urlReglamento,
			idTorneo,
		),
	)
	if err != nil {
		return datosPDF, fmt.Errorf(
			"no fue posible consultar el reglamento: %w", err,
		)
	}
	if len(reglamentos) == 0 {
		return datosPDF, fmt.Errorf(
			"el torneo no tiene un reglamento registrado",
		)
	}
	if len(reglamentos) > 1 {
		return datosPDF, fmt.Errorf(
			"el torneo tiene más de un reglamento registrado",
		)
	}
	reglamento := reglamentos[0]
	if reglamento.Id <= 0 || !reglamento.Activo {
		return datosPDF, fmt.Errorf(
			"el reglamento no es válido o está inactivo",
		)
	}
	datosPDF.Idioma = reglamento.Idioma

	// Consultar las reglas del reglamento.

	if reglamento.IdReglas <= 0 {
		return datosPDF, fmt.Errorf(
			"el reglamento no tiene reglas asociadas",
		)
	}

	urlReglas, err := obtenerURLPDF("url_reglas")

	if err != nil {
		return datosPDF, err
	}

	var reglas ReglasPDFCRUD

	err = consultarCRUD(
		ctx,
		fmt.Sprintf("%s/%d", urlReglas, reglamento.IdReglas),
		&reglas,
	)

	if err != nil {
		return datosPDF, fmt.Errorf(
			"no fue posible consultar las reglas: %w", err,
		)
	}

	if reglas.Id != reglamento.IdReglas || !reglas.Activo {
		return datosPDF, fmt.Errorf(
			"las reglas no existen o están inactivas",
		)
	}
	for _, regla := range strings.Split(reglas.Descripcion, "\n") {

		regla = strings.TrimSpace(regla)

		if regla != "" {
			datosPDF.Reglas = append(datosPDF.Reglas, regla)
		}
	}

	datosPDF.CantidadReglas = len(datosPDF.Reglas)

	if datosPDF.CantidadReglas == 0 {
		return datosPDF, fmt.Errorf(
			"el reglamento no contiene reglas",
		)
	}
	// Consultar el tipo de reglamento.

	if reglamento.IdTipoReglamento <= 0 {
		return datosPDF, fmt.Errorf(
			"no existe un tipo de reglamento asociado",
		)
	}

	urlTipoReglamento, err := obtenerURLPDF("url_tipo_reglamento")

	if err != nil {
		return datosPDF, err
	}

	var tipoReglamento TipoReglamentoPDFCRUD

	err = consultarCRUD(
		ctx,
		fmt.Sprintf(
			"%s/%d",
			urlTipoReglamento,
			reglamento.IdTipoReglamento,
		),
		&tipoReglamento,
	)

	if err != nil {
		return datosPDF, fmt.Errorf(
			"no fue posible consultar el tipo de reglamento: %w", err,
		)
	}

	if tipoReglamento.Id != reglamento.IdTipoReglamento ||
		!tipoReglamento.Activo {

		return datosPDF, fmt.Errorf(
			"el tipo de reglamento no existe o está inactivo",
		)
	}

	if tipoReglamento.TipoDeporte.Id != torneo.IdTipoDeporte {
		return datosPDF, fmt.Errorf(
			"el tipo de reglamento no corresponde al deporte",
		)
	}

	datosPDF.TipoReglamento = tipoReglamento.NombreTipo
	// Consultar las premiaciones del torneo.

	urlPremiaciones, err := obtenerURLPDF("url_premiaciones")

	if err != nil {
		return datosPDF, err
	}

	premiaciones, err := consultarListaCRUD[PremiacionPDFCRUD](
		ctx,
		fmt.Sprintf(
			"%s?query=IdTorneo__Id:%d,Activo:true&limit=-1",
			urlPremiaciones,
			idTorneo,
		),
	)

	if err != nil {
		return datosPDF, fmt.Errorf(
			"no fue posible consultar las premiaciones: %w", err,
		)
	}

	for _, premiacion := range premiaciones {

		if premiacion.Id <= 0 || !premiacion.Activo {
			continue
		}

		datosPDF.Premiaciones = append(
			datosPDF.Premiaciones,
			models.PremiacionPDF{
				CantidadPremiacion: premiacion.CantidadPremiacion,
				Descripcion:        premiacion.Descripcion,
			},
		)
	}

	return datosPDF, nil
}

func obtenerURLPDF(clave string) (string, error) {

	direccion, err := beego.AppConfig.String(clave)
	if err != nil || strings.TrimSpace(direccion) == "" {
		return "", fmt.Errorf("no está configurada: %s", clave)
	}
	return strings.TrimRight(
		strings.TrimSpace(direccion), "/",
	), nil
}

func (c *TorneoPDFController) DescargarPDF() {

	responderError := func(status int, mensaje string) {
		c.Ctx.Output.SetStatus(status)
		c.Data["json"] = map[string]interface{}{
			"ok":      false,
			"Mensaje": mensaje,
		}
		c.ServeJSON()
	}

	// 1. Obtener el ID del torneo.

	idTorneo, err := strconv.Atoi(
		c.Ctx.Input.Param(":id"),
	)

	if err != nil || idTorneo <= 0 {
		responderError(
			http.StatusBadRequest,
			"El ID del torneo no es válido",
		)
		return
	}

	// 2. Consultar los datos del torneo.

	ctx := c.Ctx.Request.Context()

	datosPDF, err := consultarDatosTorneoPDF(
		ctx,
		idTorneo,
	)

	if err != nil {
		responderError(
			http.StatusBadGateway,
			"No fue posible consultar los datos del torneo",
		)
		return
	}

	// 3. Generar el documento PDF.

	documento, err := helper.GenerarPDFTorneo(datosPDF)

	if err != nil {
		responderError(
			http.StatusInternalServerError,
			"No fue posible generar el PDF",
		)
		return
	}

	// 4. Definir el nombre del archivo.

	nombreArchivo := fmt.Sprintf(
		"reglamento-torneo-%d.pdf",
		idTorneo,
	)

	// 5. Configurar la respuesta HTTP.

	c.Ctx.Output.Header(
		"Content-Type",
		"application/pdf",
	)

	c.Ctx.Output.Header(
		"Content-Disposition",
		fmt.Sprintf("attachment; filename=\"%s\"", nombreArchivo),
	)

	c.Ctx.Output.SetStatus(http.StatusOK)

	// 6. Enviar el documento al cliente.

	_ = c.Ctx.Output.Body(documento)
}