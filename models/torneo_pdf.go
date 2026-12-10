package models

type TorneoPDF struct {
	IdTorneo         int
	NombreTorneo     string
	Deporte          string
	FechaInicio      string
	FechaFin         string
	Ubicacion        string
	Objetivo         string
	CantidadEquipo   int
	TipoDistribucion string
	CantidadGrupos   int
	TipoReglamento   string
	Idioma           string
	CantidadReglas   int
	Reglas           []string
	Premiaciones     []PremiacionPDF
}

type PremiacionPDF struct {
	CantidadPremiacion int
	Descripcion        string
}
