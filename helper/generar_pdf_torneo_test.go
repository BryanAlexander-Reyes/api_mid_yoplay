package helper

import (
	"api_mid_yoplay/models"
	"os"
	"testing"
)

func TestGenerarPDFTorneo(t *testing.T) {

	torneo := models.TorneoPDF{
		IdTorneo:         1,
		NombreTorneo:     "Copa YoPLAY 2026",
		Deporte:          "Fútbol",
		FechaInicio:      "10/12/2026",
		FechaFin:         "20/12/2026",
		Ubicacion:        "Yopal, Casanare",
		Objetivo:         "Promover la participación deportiva y la sana competencia.",
		CantidadEquipo:   16,
		TipoDistribucion: "Grupos",
		CantidadGrupos:   4,
		TipoReglamento:   "Reglamento de fútbol",
		Idioma:           "Español",
		CantidadReglas:   4,

		Reglas: []string{
			"Respetar las decisiones del árbitro.",
			"Cumplir con los horarios establecidos.",
			"Utilizar la indumentaria deportiva correspondiente.",
			"Mantener una conducta respetuosa.",
			"Cumplir las condiciones de la organización.",
		},

		Premiaciones: []models.PremiacionPDF{
			{
				CantidadPremiacion: 1,
				Descripcion:        "Trofeo para el campeón",
			},
			{
				CantidadPremiacion: 16,
				Descripcion:        "Medallas de primer lugar",
			},
			{
				CantidadPremiacion: 1,
				Descripcion:        "Trofeo para el subcampeón",
			},
		},
	}

	documento, err := GenerarPDFTorneo(torneo)

	if err != nil {
		t.Fatalf("Error al generar el PDF: %v", err)
	}

	if len(documento) == 0 {
		t.Fatal("El documento PDF está vacío")
	}

	err = os.WriteFile("torneo_prueba.pdf", documento, 0644)

	if err != nil {
		t.Fatalf("Error al guardar el PDF: %v", err)
	}

	t.Log("PDF generado correctamente")
}