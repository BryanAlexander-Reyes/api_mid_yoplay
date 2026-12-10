package helper

import (
	"api_mid_yoplay/models"
	"bytes"
	"fmt"

	"github.com/go-pdf/fpdf"
)

func GenerarPDFTorneo(torneo models.TorneoPDF) ([]byte, error) {

	// Configuración del documento.
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("Reglamento - "+torneo.NombreTorneo, true)
	pdf.SetAuthor("YoPLAY", true)
	pdf.SetMargins(15, 20, 15)
	pdf.SetAutoPageBreak(true, 20)
	pdf.AliasNbPages("")

	// Encabezado.
	pdf.SetHeaderFunc(func() {
		pdf.SetFont("Arial", "B", 24)
		pdf.SetTextColor(22, 131, 255)
		pdf.CellFormat(
			0, 12, "YoPLAY", "",
			1, "L", false, 0, "",
		)
		pdf.SetFont("Arial", "", 10)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(
			0, 6, "REGLAMENTO DEPORTIVO", "",
			1, "L", false, 0, "",
		)
		pdf.SetDrawColor(22, 131, 255)
		pdf.SetLineWidth(0.6)
		pdf.Line(15, pdf.GetY(), 195, pdf.GetY())
		pdf.Ln(8)
	})

	// Pie de página.
	pdf.SetFooterFunc(func() {

		pdf.SetY(-15)
		pdf.SetDrawColor(22, 131, 255)
		pdf.SetLineWidth(0.3)
		pdf.Line(15, pdf.GetY(), 195, pdf.GetY())
		pdf.Ln(3)
		pdf.SetFont("Arial", "", 9)
		pdf.SetTextColor(100, 116, 139)

		pdf.CellFormat(
			90,
			6,
			"Generado por YoPLAY",
			"",
			0,
			"L",
			false,
			0,
			"",
		)
		pdf.CellFormat(
			90,
			6,
			fmt.Sprintf("Pagina %d de {nb}", pdf.PageNo()),
			"",
			0,
			"R",
			false,
			0,
			"",
		)
	})

	// Crear la primera página.
	pdf.AddPage()
	traducir := pdf.UnicodeTranslatorFromDescriptor("")

	// Nombre del torneo.
	pdf.SetTextColor(30, 41, 59)
	pdf.SetFont("Arial", "B", 22)

	pdf.MultiCell(
		0,
		10,
		traducir(torneo.NombreTorneo),
		"",
		"L",
		false,
	)

	pdf.Ln(5)

	// Sección de información general.
	agregarSeccion := func(titulo string) {
		pdf.SetFillColor(237, 245, 255)
		pdf.SetTextColor(22, 131, 255)
		pdf.SetFont("Arial", "B", 12)
		pdf.CellFormat(
			0,
			10,
			traducir(titulo),
			"",
			1,
			"L",
			true,
			0,
			"",
		)

		pdf.Ln(4)

	}
	agregarSeccion("01. Información general")
	// Función reutilizable para mostrar los datos.
	agregarDato := func(titulo string, valor string) {

		pdf.SetFont("Arial", "B", 11)
		pdf.SetTextColor(30, 41, 59)
		pdf.MultiCell(
			0,
			6,
			traducir(titulo),
			"",
			"L",
			false,
		)

		pdf.SetFont("Arial", "", 11)
		pdf.SetTextColor(71, 85, 105)
		pdf.MultiCell(
			0,
			7,
			traducir(valor),
			"",
			"L",
			false,
		)

		pdf.Ln(2)
	}

	// Información general del torneo.
	agregarDato("Deporte", torneo.Deporte)
	agregarDato("Ubicación", torneo.Ubicacion)
	agregarDato("Fecha de inicio", torneo.FechaInicio)
	agregarDato("Fecha de finalización", torneo.FechaFin)
	agregarDato(
		"Cantidad de equipos",
		fmt.Sprintf("%d", torneo.CantidadEquipo),
	)

	agregarDato(
		"Tipo de distribución",
		torneo.TipoDistribucion,
	)

	if torneo.CantidadGrupos > 0 {
		agregarDato(
			"Cantidad de grupos",
			fmt.Sprintf("%d", torneo.CantidadGrupos),
		)
	}

	// objetivo del torneo
	agregarSeccion("02. Objetivo del torneo")

	pdf.SetFont("Arial", "", 11)
	pdf.SetTextColor(71, 85, 105)
	pdf.MultiCell(
		0, 7, traducir(torneo.Objetivo), "", "L", false,
	)

	// REGLAMENTO DEL TORNEO
	agregarSeccion("03. Reglamento del torneo")
	agregarDato("Tipo de reglamento", torneo.TipoReglamento)
	agregarDato("Idioma", torneo.Idioma)
	agregarDato("Cantidad de reglas", fmt.Sprintf("%d", len(torneo.Reglas)))

	// reglas del torneo
	pdf.SetFont("Arial", "", 11)
	pdf.SetTextColor(71, 85, 105)
	for indice, regla := range torneo.Reglas {
		pdf.MultiCell(
			0, 7, traducir(fmt.Sprintf("%d. %s", indice+1, regla)), "", "L", false,
		)
		pdf.Ln(2)
	}
	// Premiaciones del torneo.
	agregarSeccion("04. Premiaciones")

	pdf.SetFont("Arial", "B", 11)
	pdf.SetFillColor(30, 41, 59)
	pdf.SetTextColor(255, 255, 255)

	pdf.CellFormat(
		140, 10, traducir("Descripción"),
		"", 0, "L", true, 0, "",
	)

	pdf.CellFormat(
		40, 10, "Cantidad",
		"", 1, "C", true, 0, "",
	)

	pdf.SetFont("Arial", "", 11)
	pdf.SetTextColor(71, 85, 105)
	pdf.SetDrawColor(226, 232, 240)

	for indice, premiacion := range torneo.Premiaciones {
		if indice%2 == 0 {
			pdf.SetFillColor(248, 250, 252)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}

		descripcion := traducir(premiacion.Descripcion)
		lineas := pdf.SplitLines([]byte(descripcion), 138)
		altura := float64(len(lineas)) * 7
		if altura < 10 {
			altura = 10
		}
		if pdf.GetY()+altura > 277 {
			pdf.AddPage()
		}
		x := pdf.GetX()
		y := pdf.GetY()
		pdf.Rect(x, y, 140, altura, "FD")
		pdf.MultiCell(
			140, 7, descripcion,
			"", "L", false,
		)
		pdf.SetXY(x+140, y)
		pdf.CellFormat(
			40,
			altura,
			fmt.Sprintf("%d", premiacion.CantidadPremiacion),
			"1",
			0,
			"C",
			true,
			0,
			"",
		)
		pdf.SetXY(x, y+altura)
	}

	if len(torneo.Premiaciones) == 0 {

		pdf.SetFont("Arial", "I", 11)
		pdf.SetTextColor(100, 116, 139)
		pdf.MultiCell(
			0,
			8,
			traducir("No se registraron premiaciones."),
			"",
			"L",
			false,
		)
	}
	// Generar el PDF en memoria.
	var buffer bytes.Buffer

	err := pdf.Output(&buffer)
	if err != nil {
		return nil, fmt.Errorf(
			"no fue posible generar el PDF: %w", err,
		)
	}

	return buffer.Bytes(), nil
}
