package controllers

import (
	"api_mid_yoplay/services"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	urlCRUDGrupos          = "http://localhost:8082/v1/grupo"
	urlCRUDGrupoEquipo     = "http://localhost:8082/v1/grupo_equipo"
	urlCRUDEncuentros      = "http://localhost:8082/v1/encuentro"
	urlCRUDGrupoEncuentros = "http://localhost:8082/v1/grupo_encuentro"
	urlCRUDEquipos         = "http://localhost:8081/v1/equipo"
	limitePaginaFixture    = 100
)

type TorneoFixtureCRUD struct {
	ID                 int    `json:"Id"`
	FechaInicio        string `json:"FechaInicio"`
	FechaFin           string `json:"FechaFin"`
	FechaFase          string `json:"FechaFase"`
	IdTipoDistribucion int    `json:"IdTipoDistribucion"`
}

type GrupoEquipoFixtureCRUD struct {
	ID       int    `json:"Id"`
	Nombre   string `json:"Grupo"`
	IDTorneo int    `json:"IdTorneo"`
}

type RelacionGrupoEquipoFixtureCRUD struct {
	Grupo    *GrupoEquipoFixtureCRUD `json:"IdGrupo"`
	IDEquipo int                     `json:"IdEquipo"`
}

type EncuentroFixtureCRUD struct {
	ID                 int       `json:"Id"`
	Fecha              time.Time `json:"Fecha"`
	IDTorneo           int       `json:"IdTorneo"`
	IDEquipo1          int       `json:"IdEquipo1"`
	IDEquipo2          int       `json:"IdEquipo2"`
	IdTipoDistribucion int       `json:"IdTipoDistribucion"`
	Fase               string    `json:"FaseTorneo"`
	ResultadoEquipo1   *string   `json:"ResultadoEquipo1"`
	ResultadoEquipo2   *string   `json:"ResultadoEquipo2"`
}

type RelacionGrupoEncuentroFixtureCRUD struct {
	ID        int                     `json:"Id"`
	Grupo     *GrupoEquipoFixtureCRUD `json:"IdGrupo"`
	Encuentro *EncuentroFixtureCRUD   `json:"IdEncuentro"`
}

type equipoFixture struct {
	ID     int    `json:"Id"`
	Nombre string `json:"NombreEquipo"`
}

type equipoTorneoFixtureCRUD struct {
	ID       int    `json:"Id"`
	Nombre   string `json:"NombreEquipo"`
	IDTorneo struct {
		ID int `json:"Id"`
	} `json:"IdTorneo"`
}

type partidoFixtureRespuesta struct {
	IDGrupo int       `json:"IdGrupo,omitempty"`
	Grupo   string    `json:"Grupo,omitempty"`
	ID      int       `json:"Id"`
	Equipo1 int       `json:"IdEquipo1"`
	Equipo2 int       `json:"IdEquipo2"`
	Fecha   time.Time `json:"Fecha"`
	Fase    string    `json:"FaseTorneo"`
}

type resultadoGeneracionFixture struct {
	Fase               string                    `json:"fase"`
	Estado             string                    `json:"estado"`
	Mensaje            string                    `json:"mensaje,omitempty"`
	Encuentros         []partidoFixtureRespuesta `json:"encuentros"`
	EquiposPaseDirecto []equipoFixture           `json:"equipos_pase_directo,omitempty"`
}

type sobreCRUDFixture struct {
	Data    json.RawMessage `json:"Data"`
	Status  int             `json:"status"`
	Success *bool           `json:"success"`
	Succes  *bool           `json:"succes"`
	Message string          `json:"message"`
	Messaje string          `json:"Messaje"`
}

var errCRUDSinRegistros = errors.New("el CRUD no encontró registros")

type peticionFixture struct {
	Fecha              time.Time `json:"Fecha"`
	IDTorneo           int       `json:"IdTorneo"`
	IDTipoDistribucion int       `json:"IdTipoDistribucion"`
	FaseTorneo         string    `json:"FaseTorneo"`
	IDEquipo1          int       `json:"IdEquipo1"`
	ResultadoEquipo1   *string   `json:"ResultadoEquipo1"`
	IDEquipo2          int       `json:"IdEquipo2"`
	ResultadoEquipo2   *string   `json:"ResultadoEquipo2"`
	Activo             bool      `json:"Activo"`
}

type peticionRelacionGrupoEncuentro struct {
	Grupo     map[string]int `json:"IdGrupo"`
	Encuentro map[string]int `json:"IdEncuentro"`
	Activo    bool           `json:"Activo"`
}

// GenerarEncuentros crea encuentros de grupos o avanza la eliminación directa.
func (c *Info_torneo_midController) GenerarEncuentros() {
	idTorneo, err := strconv.Atoi(c.Ctx.Input.Param(":id"))
	if err != nil || idTorneo <= 0 {
		log.Printf("Error al generar encuentros: el ID del torneo no es válido")
		responderFixture(c, http.StatusBadRequest, map[string]interface{}{
			"ok": false, "mensaje": "El ID del torneo debe ser un entero positivo",
		})
		return
	}

	log.Printf("Iniciando generación de encuentros para el torneo %d", idTorneo)
	ctx := c.Ctx.Request.Context()
	resultado, err := generarEncuentrosPorGrupos(ctx, idTorneo)
	if err != nil {
		log.Printf("Ha sucedido un error en el proceso de generación del torneo %d: %v", idTorneo, err)
		responderFixture(c, http.StatusBadGateway, map[string]interface{}{
			"ok": false, "id_torneo": idTorneo, "mensaje": err.Error(),
		})
		return
	}
	if resultado.Estado == "ESPERANDO_RESULTADOS" || resultado.Estado == "FINALIZADO" {
		log.Printf("Torneo %d: %s", idTorneo, resultado.Mensaje)
		responderFixture(c, http.StatusOK, map[string]interface{}{
			"ok": true, "id_torneo": idTorneo, "fase": resultado.Fase,
			"estado": resultado.Estado, "mensaje": resultado.Mensaje,
			"cantidad_encuentros":  len(resultado.Encuentros),
			"encuentros":           resultado.Encuentros,
			"equipos_pase_directo": resultado.EquiposPaseDirecto,
		})
		return
	}
	log.Printf("Se han generado %d encuentros para el torneo %d", len(resultado.Encuentros), idTorneo)
	responderFixture(c, http.StatusCreated, map[string]interface{}{
		"ok": true, "id_torneo": idTorneo, "fase": resultado.Fase,
		"estado": resultado.Estado, "cantidad_encuentros": len(resultado.Encuentros),
		"encuentros":           resultado.Encuentros,
		"equipos_pase_directo": resultado.EquiposPaseDirecto,
	})
}

func generarEncuentrosPorGrupos(ctx context.Context, idTorneo int) (resultadoGeneracionFixture, error) {
	var torneo TorneoFixtureCRUD
	if err := consultarCRUD(
		ctx,
		fmt.Sprintf("http://localhost:8081/v1/torneo/%d", idTorneo),
		&torneo,
	); err != nil {
		return resultadoGeneracionFixture{}, fmt.Errorf("consultando el torneo: %w", err)
	}
	if torneo.ID != idTorneo {
		return resultadoGeneracionFixture{}, fmt.Errorf("el torneo %d no existe", idTorneo)
	}
	log.Printf("Torneo %d consultado correctamente", idTorneo)

	inicio, fin, err := ventanaFixture(torneo.FechaInicio, torneo.FechaFin, torneo.FechaFase)
	if err != nil {
		return resultadoGeneracionFixture{}, err
	}

	grupos, err := consultarPaginasCRUD[GrupoEquipoFixtureCRUD](
		ctx,
		urlCRUDGrupos,
		map[string]string{"query": fmt.Sprintf("IdTorneo:%d", idTorneo)},
	)
	if err != nil {
		return resultadoGeneracionFixture{}, fmt.Errorf("consultando los grupos del torneo: %w", err)
	}
	log.Printf("Se consultaron %d grupos para el torneo %d", len(grupos), idTorneo)
	gruposVigentes := make([]GrupoEquipoFixtureCRUD, 0, len(grupos))
	gruposPorID := make(map[int]GrupoEquipoFixtureCRUD, len(grupos))
	for _, grupo := range grupos {
		if grupo.ID <= 0 || grupo.IDTorneo != idTorneo {
			continue
		}
		if _, existe := gruposPorID[grupo.ID]; existe {
			continue
		}
		gruposVigentes = append(gruposVigentes, grupo)
		gruposPorID[grupo.ID] = grupo
	}
	sort.Slice(gruposVigentes, func(i, j int) bool {
		return gruposVigentes[i].ID < gruposVigentes[j].ID
	})
	if len(gruposVigentes) == 0 {
		return generarEliminacionDirecta(ctx, torneo, inicio, fin)
	}

	type fixtureGrupo struct {
		grupo  GrupoEquipoFixtureCRUD
		rondas [][]services.PartidoGrupo
		fase   string
	}
	fixtures := make([]fixtureGrupo, 0, len(gruposVigentes))
	maxRondas := 0
	equiposCache := make(map[int]equipoFixture)
	relacionesEquipos, err := consultarPaginasCRUD[RelacionGrupoEquipoFixtureCRUD](
		ctx, urlCRUDGrupoEquipo, nil,
	)
	if err != nil {
		return resultadoGeneracionFixture{}, fmt.Errorf("consultando las asignaciones de equipos: %w", err)
	}
	log.Printf("Se consultaron %d asignaciones de equipos a grupos", len(relacionesEquipos))
	equiposPorGrupo := make(map[int]map[int]struct{}, len(gruposVigentes))
	for _, relacion := range relacionesEquipos {
		if relacion.Grupo == nil || relacion.IDEquipo <= 0 {
			continue
		}
		if _, existe := gruposPorID[relacion.Grupo.ID]; !existe {
			continue
		}
		if equiposPorGrupo[relacion.Grupo.ID] == nil {
			equiposPorGrupo[relacion.Grupo.ID] = make(map[int]struct{})
		}
		equiposPorGrupo[relacion.Grupo.ID][relacion.IDEquipo] = struct{}{}
	}

	for _, grupo := range gruposVigentes {
		equipoIDs := make([]int, 0, len(equiposPorGrupo[grupo.ID]))
		for idEquipo := range equiposPorGrupo[grupo.ID] {
			equipoIDs = append(equipoIDs, idEquipo)
		}
		rondas, err := services.GenerarTodosContraTodos(equipoIDs)
		if err != nil {
			return resultadoGeneracionFixture{}, fmt.Errorf("grupo %q (ID %d): %w", grupo.Nombre, grupo.ID, err)
		}
		for _, idEquipo := range equipoIDs {
			if _, existe := equiposCache[idEquipo]; existe {
				continue
			}
			var equipo equipoFixture
			if err := consultarCRUD(ctx, fmt.Sprintf("%s/%d", urlCRUDEquipos, idEquipo), &equipo); err != nil {
				return resultadoGeneracionFixture{}, fmt.Errorf("consultando el equipo %d: %w", idEquipo, err)
			}
			if equipo.ID != idEquipo || strings.TrimSpace(equipo.Nombre) == "" {
				return resultadoGeneracionFixture{}, fmt.Errorf("el CRUD no devolvió un equipo válido para el ID %d", idEquipo)
			}
			equiposCache[idEquipo] = equipo
		}
		fixtures = append(fixtures, fixtureGrupo{
			grupo: grupo, rondas: rondas, fase: "Grupos",
		})
		log.Printf(
			"Estructura de encuentros generada para %s (ID %d): %d equipos, %d rondas",
			grupo.Nombre, grupo.ID, len(equipoIDs), len(rondas),
		)
		if len(rondas) > maxRondas {
			maxRondas = len(rondas)
		}
	}

	horarios, err := services.ProgramarRondas(inicio, fin, maxRondas)
	if err != nil {
		return resultadoGeneracionFixture{}, fmt.Errorf("programando las rondas: %w", err)
	}
	log.Printf("Se programaron %d rondas entre %s y %s", len(horarios), inicio.Format(time.RFC3339), fin.Format(time.RFC3339))

	relacionesAnteriores, err := consultarPaginasCRUD[RelacionGrupoEncuentroFixtureCRUD](
		ctx, urlCRUDGrupoEncuentros, nil,
	)
	if err != nil {
		return resultadoGeneracionFixture{}, fmt.Errorf("consultando encuentros de grupo existentes: %w", err)
	}
	log.Printf("Se revisaron %d relaciones de encuentros existentes", len(relacionesAnteriores))
	gruposDestino := make(map[int]struct{}, len(gruposVigentes))
	for _, grupo := range gruposVigentes {
		gruposDestino[grupo.ID] = struct{}{}
	}

	type relacionAnterior struct {
		idRelacion  int
		idEncuentro int
	}
	var anteriores []relacionAnterior
	encuentrosAnteriores := make(map[int]struct{})
	encuentrosEnOtrosGrupos := make(map[int]struct{})
	for _, relacion := range relacionesAnteriores {
		if relacion.Grupo == nil || relacion.Encuentro == nil || relacion.Encuentro.ID <= 0 {
			continue
		}
		if _, esGrupoDestino := gruposDestino[relacion.Grupo.ID]; !esGrupoDestino {
			encuentrosEnOtrosGrupos[relacion.Encuentro.ID] = struct{}{}
			continue
		}
		if relacion.ID <= 0 {
			continue
		}
		anteriores = append(anteriores, relacionAnterior{
			idRelacion:  relacion.ID,
			idEncuentro: relacion.Encuentro.ID,
		})
		if relacion.Encuentro.ID > 0 {
			encuentrosAnteriores[relacion.Encuentro.ID] = struct{}{}
		}
	}

	creados := make([]partidoFixtureRespuesta, 0)
	for ronda := 0; ronda < maxRondas; ronda++ {
		for _, fixture := range fixtures {
			if ronda >= len(fixture.rondas) {
				continue
			}
			for _, partido := range fixture.rondas[ronda] {
				datos := peticionFixture{
					Fecha:              horarios[ronda],
					IDTorneo:           idTorneo,
					IDTipoDistribucion: torneo.IdTipoDistribucion,
					FaseTorneo:         fixture.fase,
					IDEquipo1:          partido.Equipo1,
					IDEquipo2:          partido.Equipo2,
					Activo:             true,
				}
				respuesta, err := solicitudFixture(ctx, http.MethodPost, urlCRUDEncuentros, datos)
				if err != nil {
					return resultadoGeneracionFixture{}, rollbackFixture(ctx, creados, err)
				}
				idEncuentro := torneoObtenerID(respuesta)
				if idEncuentro <= 0 {
					return resultadoGeneracionFixture{}, rollbackFixture(
						ctx, creados,
						fmt.Errorf("el CRUD creó un encuentro sin devolver un ID válido: %s", string(respuesta)),
					)
				}

				if fixture.grupo.ID > 0 {
					relacion := peticionRelacionGrupoEncuentro{
						Grupo:     map[string]int{"Id": fixture.grupo.ID},
						Encuentro: map[string]int{"Id": idEncuentro},
						Activo:    true,
					}
					respuestaRelacion, err := solicitudFixture(
						ctx, http.MethodPost, urlCRUDGrupoEncuentros, relacion,
					)
					if err != nil {
						return resultadoGeneracionFixture{}, rollbackFixture(
							ctx,
							creados,
							rollbackEncuentroFixture(ctx, idEncuentro, err),
						)
					}
					if torneoObtenerID(respuestaRelacion) <= 0 {
						return resultadoGeneracionFixture{}, rollbackFixture(
							ctx,
							creados,
							rollbackEncuentroFixture(
								ctx,
								idEncuentro,
								fmt.Errorf("el CRUD creó la relación sin devolver un ID válido: %s", string(respuestaRelacion)),
							),
						)
					}
				}
				creados = append(creados, partidoFixtureRespuesta{
					IDGrupo: fixture.grupo.ID,
					Grupo:   fixture.grupo.Nombre,
					ID:      idEncuentro,
					Equipo1: partido.Equipo1,
					Equipo2: partido.Equipo2,
					Fecha:   horarios[ronda],
					Fase:    "Grupos",
				})
				nombreGrupo := fixture.grupo.Nombre
				if nombreGrupo == "" {
					nombreGrupo = fmt.Sprintf("torneo %d", idTorneo)
				}
				log.Printf(
					"Encuentro %d creado correctamente para %s: equipos %d vs %d, fecha %s",
					idEncuentro, nombreGrupo, partido.Equipo1, partido.Equipo2,
					horarios[ronda].Format(time.RFC3339),
				)
			}
		}
	}

	log.Printf("Se crearon %d encuentros nuevos; eliminando los encuentros anteriores de estos grupos", len(creados))
	for _, relacion := range anteriores {
		if err := eliminarFixtureID(ctx, urlCRUDGrupoEncuentros, relacion.idRelacion); err != nil {
			return resultadoGeneracionFixture{}, rollbackFixture(ctx, creados, fmt.Errorf(
				"eliminando una relación de encuentros anterior (ID %d): %w",
				relacion.idRelacion, err,
			))
		}
		log.Printf("Relación anterior de encuentro %d eliminada correctamente", relacion.idRelacion)
	}
	for idEncuentro := range encuentrosAnteriores {
		if _, vinculadoEnOtroGrupo := encuentrosEnOtrosGrupos[idEncuentro]; vinculadoEnOtroGrupo {
			continue
		}
		if err := eliminarFixtureID(ctx, urlCRUDEncuentros, idEncuentro); err != nil {
			return resultadoGeneracionFixture{}, rollbackFixture(ctx, creados, fmt.Errorf(
				"eliminando un encuentro anterior (ID %d): %w",
				idEncuentro, err,
			))
		}
		log.Printf("Encuentro anterior %d eliminado correctamente", idEncuentro)
	}

	return resultadoGeneracionFixture{
		Fase:       "Grupos",
		Estado:     "GENERADA",
		Encuentros: creados,
	}, nil
}

func generarEliminacionDirecta(
	ctx context.Context,
	torneo TorneoFixtureCRUD,
	inicio time.Time,
	fin time.Time,
) (resultadoGeneracionFixture, error) {
	equipos, err := consultarPaginasCRUD[equipoTorneoFixtureCRUD](
		ctx,
		urlCRUDEquipos,
		map[string]string{"query": fmt.Sprintf("IdTorneo:%d", torneo.ID)},
	)
	if err != nil {
		return resultadoGeneracionFixture{}, fmt.Errorf("consultando los equipos del torneo: %w", err)
	}

	equiposPorID := make(map[int]equipoFixture, len(equipos))
	equipoIDs := make([]int, 0, len(equipos))
	for _, equipo := range equipos {
		if equipo.IDTorneo.ID != torneo.ID || equipo.ID <= 0 {
			continue
		}
		if strings.TrimSpace(equipo.Nombre) == "" {
			return resultadoGeneracionFixture{}, fmt.Errorf("el equipo %d no tiene un nombre válido", equipo.ID)
		}
		if _, existe := equiposPorID[equipo.ID]; existe {
			continue
		}
		equiposPorID[equipo.ID] = equipoFixture{ID: equipo.ID, Nombre: equipo.Nombre}
		equipoIDs = append(equipoIDs, equipo.ID)
	}
	sort.Ints(equipoIDs)
	log.Printf("Se consultaron %d equipos vinculados directamente al torneo %d", len(equipoIDs), torneo.ID)

	encuentros, err := consultarPaginasCRUD[EncuentroFixtureCRUD](
		ctx,
		urlCRUDEncuentros,
		map[string]string{"query": fmt.Sprintf("IdTorneo:%d", torneo.ID)},
	)
	if err != nil {
		return resultadoGeneracionFixture{}, fmt.Errorf("consultando encuentros de eliminación directa: %w", err)
	}

	encuentrosDelTorneo := make([]EncuentroFixtureCRUD, 0, len(encuentros))
	for _, encuentro := range encuentros {
		if encuentro.IDTorneo != torneo.ID || encuentro.ID <= 0 {
			continue
		}
		if _, existe := equiposPorID[encuentro.IDEquipo1]; !existe {
			return resultadoGeneracionFixture{}, fmt.Errorf(
				"el encuentro %d contiene un equipo que no pertenece al torneo %d",
				encuentro.ID, torneo.ID,
			)
		}
		if _, existe := equiposPorID[encuentro.IDEquipo2]; !existe {
			return resultadoGeneracionFixture{}, fmt.Errorf(
				"el encuentro %d contiene un equipo que no pertenece al torneo %d",
				encuentro.ID, torneo.ID,
			)
		}
		encuentrosDelTorneo = append(encuentrosDelTorneo, encuentro)
	}

	var faseActual string
	rangoFaseActual := 0
	for _, encuentro := range encuentrosDelTorneo {
		rango, err := rangoFaseEliminacion(encuentro.Fase)
		if err != nil {
			return resultadoGeneracionFixture{}, fmt.Errorf("encuentro %d: %w", encuentro.ID, err)
		}
		if rango > rangoFaseActual {
			rangoFaseActual = rango
			faseActual = encuentro.Fase
		}
	}

	if rangoFaseActual > 0 {
		encuentrosFaseActual := make([]EncuentroFixtureCRUD, 0)
		participaronEnFase := make(map[int]struct{})
		for _, encuentro := range encuentrosDelTorneo {
			rango, _ := rangoFaseEliminacion(encuentro.Fase)
			if rango != rangoFaseActual {
				continue
			}
			encuentrosFaseActual = append(encuentrosFaseActual, encuentro)
			participaronEnFase[encuentro.IDEquipo1] = struct{}{}
			participaronEnFase[encuentro.IDEquipo2] = struct{}{}
		}
		sort.Slice(encuentrosFaseActual, func(i, j int) bool {
			return encuentrosFaseActual[i].ID < encuentrosFaseActual[j].ID
		})

		for _, encuentro := range encuentrosDelTorneo {
			rango, _ := rangoFaseEliminacion(encuentro.Fase)
			if rango < rangoFaseActual {
				if encuentro.ResultadoEquipo1 == nil || encuentro.ResultadoEquipo2 == nil {
					return resultadoGeneracionFixture{}, fmt.Errorf(
						"el encuentro anterior %d no tiene resultados completos",
						encuentro.ID,
					)
				}
				if err := validarResultadoEliminacion(encuentro); err != nil {
					return resultadoGeneracionFixture{}, err
				}
			}
		}

		fasePendiente := false
		for _, encuentro := range encuentrosFaseActual {
			if encuentro.ResultadoEquipo1 == nil || encuentro.ResultadoEquipo2 == nil {
				fasePendiente = true
			}
		}
		if fasePendiente {
			equiposActivos, err := equiposActivosEliminacion(equipoIDs, encuentrosDelTorneo, rangoFaseActual-1)
			if err != nil {
				return resultadoGeneracionFixture{}, err
			}
			pasesDirectos := make([]equipoFixture, 0)
			for _, idEquipo := range equiposActivos {
				if _, jugo := participaronEnFase[idEquipo]; !jugo {
					pasesDirectos = append(pasesDirectos, equiposPorID[idEquipo])
				}
			}
			return resultadoGeneracionFixture{
				Fase:               faseActual,
				Estado:             "ESPERANDO_RESULTADOS",
				Mensaje:            "La fase actual ya tiene encuentros; registra sus resultados antes de generar la siguiente.",
				Encuentros:         detallesEncuentrosEliminacion(encuentrosFaseActual),
				EquiposPaseDirecto: pasesDirectos,
			}, nil
		}
	}

	equiposActivos, err := equiposActivosEliminacion(equipoIDs, encuentrosDelTorneo, 4)
	if err != nil {
		return resultadoGeneracionFixture{}, err
	}
	if len(encuentrosDelTorneo) > 0 && rangoFaseActual == 4 {
		if len(equiposActivos) != 1 {
			return resultadoGeneracionFixture{}, fmt.Errorf(
				"la final del torneo %d debe dejar exactamente un ganador; quedan %d equipos activos",
				torneo.ID, len(equiposActivos),
			)
		}
		return resultadoGeneracionFixture{
			Fase:       "Final",
			Estado:     "FINALIZADO",
			Mensaje:    fmt.Sprintf("El torneo finalizó. Ganador: %s.", equiposPorID[equiposActivos[0]].Nombre),
			Encuentros: detallesEncuentrosEliminacion(encuentrosDelTorneo),
		}, nil
	}

	rondas, pasesDirectosIDs, fase, err := services.GenerarPrimeraRondaEliminacion(equiposActivos)
	if err != nil {
		return resultadoGeneracionFixture{}, fmt.Errorf("generando la siguiente fase de eliminación directa: %w", err)
	}
	inicioFase, err := inicioSiguienteFase(inicio, fin, encuentrosDelTorneo, time.Now())
	if err != nil {
		return resultadoGeneracionFixture{}, err
	}
	horarios, err := services.ProgramarRondas(inicioFase, fin, 1)
	if err != nil {
		return resultadoGeneracionFixture{}, fmt.Errorf("programando la fase %s: %w", fase, err)
	}

	partidos := rondas[0]
	log.Printf(
		"Fase %s sorteada para el torneo %d: %d encuentros y %d pases directos",
		fase, torneo.ID, len(partidos), len(pasesDirectosIDs),
	)
	creados := make([]partidoFixtureRespuesta, 0, len(partidos))
	for _, partido := range partidos {
		payload := peticionFixture{
			Fecha:              horarios[0],
			IDTorneo:           torneo.ID,
			IDTipoDistribucion: torneo.IdTipoDistribucion,
			FaseTorneo:         fase,
			IDEquipo1:          partido.Equipo1,
			IDEquipo2:          partido.Equipo2,
			Activo:             true,
		}
		respuesta, err := solicitudFixture(ctx, http.MethodPost, urlCRUDEncuentros, payload)
		if err != nil {
			return resultadoGeneracionFixture{}, rollbackFixture(ctx, creados, err)
		}
		idEncuentro := torneoObtenerID(respuesta)
		if idEncuentro <= 0 {
			return resultadoGeneracionFixture{}, rollbackFixture(
				ctx,
				creados,
				fmt.Errorf("el CRUD creó un encuentro sin devolver un ID válido: %s", string(respuesta)),
			)
		}
		creados = append(creados, partidoFixtureRespuesta{
			ID:      idEncuentro,
			Equipo1: partido.Equipo1,
			Equipo2: partido.Equipo2,
			Fecha:   horarios[0],
			Fase:    fase,
		})
		log.Printf(
			"Encuentro %d creado en fase %s para el torneo %d: equipos %d vs %d",
			idEncuentro, fase, torneo.ID, partido.Equipo1, partido.Equipo2,
		)
	}

	pasesDirectos := make([]equipoFixture, 0, len(pasesDirectosIDs))
	for _, idEquipo := range pasesDirectosIDs {
		pasesDirectos = append(pasesDirectos, equiposPorID[idEquipo])
	}
	return resultadoGeneracionFixture{
		Fase:               fase,
		Estado:             "GENERADA",
		Encuentros:         creados,
		EquiposPaseDirecto: pasesDirectos,
	}, nil
}

func rangoFaseEliminacion(fase string) (int, error) {
	switch strings.ToLower(strings.TrimSpace(fase)) {
	case "octavos":
		return 1, nil
	case "cuartos":
		return 2, nil
	case "semifinal":
		return 3, nil
	case "final":
		return 4, nil
	default:
		return 0, fmt.Errorf("la fase %q no corresponde a eliminación directa", fase)
	}
}

func resultadoGanador(encuentro EncuentroFixtureCRUD) (int, error) {
	resultado1 := ""
	resultado2 := ""
	if encuentro.ResultadoEquipo1 != nil {
		resultado1 = strings.ToLower(strings.TrimSpace(*encuentro.ResultadoEquipo1))
	}
	if encuentro.ResultadoEquipo2 != nil {
		resultado2 = strings.ToLower(strings.TrimSpace(*encuentro.ResultadoEquipo2))
	}
	switch {
	case resultado1 == "ganador" && resultado2 == "perdedor":
		return encuentro.IDEquipo1, nil
	case resultado1 == "perdedor" && resultado2 == "ganador":
		return encuentro.IDEquipo2, nil
	default:
		return 0, fmt.Errorf("el encuentro %d no tiene un resultado válido de Ganador/Perdedor para avanzar", encuentro.ID)
	}
}

func validarResultadoEliminacion(encuentro EncuentroFixtureCRUD) error {
	_, err := resultadoGanador(encuentro)
	return err
}

func equiposActivosEliminacion(
	equipoIDs []int,
	encuentros []EncuentroFixtureCRUD,
	rangoMaximo int,
) ([]int, error) {
	eliminados := make(map[int]struct{})
	for _, encuentro := range encuentros {
		rango, err := rangoFaseEliminacion(encuentro.Fase)
		if err != nil || rango > rangoMaximo {
			continue
		}
		if encuentro.ResultadoEquipo1 == nil || encuentro.ResultadoEquipo2 == nil {
			return nil, fmt.Errorf("el encuentro %d todavía no tiene resultados completos", encuentro.ID)
		}
		ganador, err := resultadoGanador(encuentro)
		if err != nil {
			return nil, err
		}
		perdedor := encuentro.IDEquipo1
		if ganador == encuentro.IDEquipo1 {
			perdedor = encuentro.IDEquipo2
		}
		eliminados[perdedor] = struct{}{}
	}

	activos := make([]int, 0, len(equipoIDs))
	for _, idEquipo := range equipoIDs {
		if _, eliminado := eliminados[idEquipo]; !eliminado {
			activos = append(activos, idEquipo)
		}
	}
	return activos, nil
}

func detallesEncuentrosEliminacion(encuentros []EncuentroFixtureCRUD) []partidoFixtureRespuesta {
	detalles := make([]partidoFixtureRespuesta, 0, len(encuentros))
	for _, encuentro := range encuentros {
		detalles = append(detalles, partidoFixtureRespuesta{
			ID:      encuentro.ID,
			Equipo1: encuentro.IDEquipo1,
			Equipo2: encuentro.IDEquipo2,
			Fecha:   encuentro.Fecha,
			Fase:    encuentro.Fase,
		})
	}
	return detalles
}

func inicioSiguienteFase(
	inicio time.Time,
	fin time.Time,
	encuentros []EncuentroFixtureCRUD,
	ahora time.Time,
) (time.Time, error) {
	inicioFase := inicio
	ultimaFecha := time.Time{}
	for _, encuentro := range encuentros {
		if encuentro.Fecha.After(ultimaFecha) {
			ultimaFecha = encuentro.Fecha
		}
	}
	if !ultimaFecha.IsZero() {
		ultimaFechaLocal := ultimaFecha.In(inicio.Location())
		fechaPosterior := time.Date(
			ultimaFechaLocal.Year(), ultimaFechaLocal.Month(), ultimaFechaLocal.Day()+1,
			8, 0, 0, 0, inicio.Location(),
		)
		if fechaPosterior.After(inicioFase) {
			inicioFase = fechaPosterior
		}
	}

	ahoraLocal := ahora.In(inicio.Location())
	inicioHoy := time.Date(
		ahoraLocal.Year(), ahoraLocal.Month(), ahoraLocal.Day(),
		8, 0, 0, 0, inicio.Location(),
	)
	if !ahoraLocal.Before(inicioHoy) {
		inicioHoy = inicioHoy.AddDate(0, 0, 1)
	}
	if inicioHoy.After(inicioFase) {
		inicioFase = inicioHoy
	}
	if inicioFase.After(fin) {
		return time.Time{}, fmt.Errorf("no queda una fecha futura disponible para programar la siguiente fase")
	}
	return inicioFase, nil
}

func ventanaFixture(fechaInicio, fechaFin, fechaFase string) (time.Time, time.Time, error) {
	loc, err := time.LoadLocation("America/Bogota")
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("cargando la zona horaria de Colombia: %w", err)
	}
	inicioDia, err := parseFechaFixture(fechaInicio, loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("la fecha de inicio del torneo no es válida: %w", err)
	}
	finDia, err := parseFechaFixture(fechaFin, loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("la fecha de fin del torneo no es válida: %w", err)
	}
	inicio := time.Date(inicioDia.Year(), inicioDia.Month(), inicioDia.Day(), 8, 0, 0, 0, loc)
	fin := time.Date(finDia.Year(), finDia.Month(), finDia.Day(), 20, 0, 0, 0, loc)

	if strings.TrimSpace(fechaFase) != "" {
		faseDia, err := parseFechaFixture(fechaFase, loc)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("la fecha de la siguiente fase no es válida: %w", err)
		}
		finFase := time.Date(
			faseDia.Year(), faseDia.Month(), faseDia.Day()-1,
			20, 0, 0, 0, loc,
		)
		if finFase.Before(fin) {
			fin = finFase
		}
	}
	if fin.Before(inicio) {
		return time.Time{}, time.Time{}, fmt.Errorf(
			"no hay una ventana de tiempo válida entre el inicio del torneo y el límite de la fase",
		)
	}
	return inicio, fin, nil
}

func parseFechaFixture(value string, loc *time.Location) (time.Time, error) {
	value = strings.TrimSpace(value)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.In(loc), nil
		}
	}
	for _, layout := range []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if parsed, err := time.ParseInLocation(layout, value, loc); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("formato de fecha no válido: %q", value)
}

func consultarPaginasCRUD[T any](
	ctx context.Context,
	baseURL string,
	filtros map[string]string,
) ([]T, error) {
	var resultados []T
	for offset := 0; ; offset += limitePaginaFixture {
		query := url.Values{}
		for key, value := range filtros {
			query.Set(key, value)
		}
		query.Set("limit", strconv.Itoa(limitePaginaFixture))
		query.Set("offset", strconv.Itoa(offset))
		endpoint := baseURL + "?" + query.Encode()

		body, err := solicitudFixture(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			if errors.Is(err, errCRUDSinRegistros) {
				return resultados, nil
			}
			return nil, err
		}
		pagina, err := decodeListResponse[T](body)
		if err != nil {
			return nil, fmt.Errorf("respuesta JSON inválida de %s: %w", endpoint, err)
		}
		resultados = append(resultados, pagina...)
		if len(pagina) < limitePaginaFixture {
			break
		}
	}
	return resultados, nil
}

func solicitudFixture(
	ctx context.Context,
	method string,
	endpoint string,
	payload interface{},
) ([]byte, error) {
	var body *strings.Reader
	if payload == nil {
		body = strings.NewReader("")
	} else {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("codificando la solicitud a %s: %w", endpoint, err)
		}
		body = strings.NewReader(string(encoded))
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("preparando la solicitud a %s: %w", endpoint, err)
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("solicitud a %s falló: %w", endpoint, err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("leyendo la respuesta de %s: %w", endpoint, err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"el CRUD de %s respondió HTTP %d: %s",
			endpoint, response.StatusCode, strings.TrimSpace(string(responseBody)),
		)
	}
	if err := validarRespuestaFixture(responseBody); err != nil {
		return nil, fmt.Errorf("el CRUD de %s rechazó la solicitud: %w", endpoint, err)
	}
	return responseBody, nil
}

func validarRespuestaFixture(body []byte) error {
	var respuesta sobreCRUDFixture
	if err := json.Unmarshal(body, &respuesta); err != nil {
		return fmt.Errorf("respuesta JSON inválida: %w", err)
	}
	if respuesta.Status >= http.StatusBadRequest {
		mensaje := respuesta.Message
		if mensaje == "" {
			mensaje = respuesta.Messaje
		}
		mensajeMayusculas := strings.ToUpper(mensaje)
		if respuesta.Status == http.StatusBadRequest &&
			strings.Contains(mensajeMayusculas, "ERROR EN EL SERVICIO GETONE") &&
			strings.Contains(mensajeMayusculas, "NO EXISTE NINGUN REGISTRO") {
			return fmt.Errorf("%w: %s", errCRUDSinRegistros, mensaje)
		}
		return fmt.Errorf("estado %d: %s", respuesta.Status, mensaje)
	}
	if respuesta.Success != nil && !*respuesta.Success {
		return fmt.Errorf("%s", respuesta.Message)
	}
	if respuesta.Succes != nil && !*respuesta.Succes {
		return fmt.Errorf("%s", respuesta.Messaje)
	}
	return nil
}

func eliminarFixtureID(ctx context.Context, baseURL string, id int) error {
	if id <= 0 {
		return fmt.Errorf("el ID que se va a eliminar debe ser positivo")
	}
	_, err := solicitudFixture(ctx, http.MethodDelete, fmt.Sprintf("%s/%d", baseURL, id), nil)
	return err
}

func eliminarRelacionesEncuentroFixture(ctx context.Context, idEncuentro int) error {
	relaciones, err := consultarPaginasCRUD[RelacionGrupoEncuentroFixtureCRUD](
		ctx, urlCRUDGrupoEncuentros, nil,
	)
	if err != nil {
		return err
	}
	for _, relacion := range relaciones {
		if relacion.Encuentro != nil &&
			relacion.Encuentro.ID == idEncuentro &&
			relacion.ID > 0 {
			if err := eliminarFixtureID(ctx, urlCRUDGrupoEncuentros, relacion.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func rollbackEncuentroFixture(ctx context.Context, idEncuentro int, causa error) error {
	log.Printf("Ha sucedido un error en el proceso de generación. Realizando rollback del encuentro %d...", idEncuentro)
	var errores []string
	if err := eliminarRelacionesEncuentroFixture(ctx, idEncuentro); err != nil {
		errores = append(errores, fmt.Sprintf("relaciones del encuentro %d: %v", idEncuentro, err))
	}
	if err := eliminarFixtureID(ctx, urlCRUDEncuentros, idEncuentro); err != nil {
		errores = append(errores, fmt.Sprintf("encuentro %d: %v", idEncuentro, err))
	}
	if len(errores) > 0 {
		log.Printf("El rollback del encuentro %d terminó con errores: %s", idEncuentro, strings.Join(errores, "; "))
		return fmt.Errorf("%w; el rollback también tuvo errores: %s", causa, strings.Join(errores, "; "))
	}
	log.Printf("Rollback del encuentro %d finalizado correctamente", idEncuentro)
	return causa
}

func rollbackFixture(
	ctx context.Context,
	creados []partidoFixtureRespuesta,
	causa error,
) error {
	log.Printf(
		"Ha sucedido un error en el proceso de generación. Realizando rollback del proceso; se revertirán %d encuentros nuevos...",
		len(creados),
	)
	var errores []string
	for i := len(creados) - 1; i >= 0; i-- {
		partido := creados[i]
		if err := eliminarRelacionesEncuentroFixture(ctx, partido.ID); err != nil {
			errores = append(errores, fmt.Sprintf("relaciones del encuentro %d: %v", partido.ID, err))
		}
		if err := eliminarFixtureID(ctx, urlCRUDEncuentros, partido.ID); err != nil {
			errores = append(errores, fmt.Sprintf("encuentro %d: %v", partido.ID, err))
		}
	}
	if len(errores) > 0 {
		log.Printf("El rollback del proceso terminó con errores: %s", strings.Join(errores, "; "))
		return fmt.Errorf("%w; el rollback también tuvo errores: %s", causa, strings.Join(errores, "; "))
	}
	log.Printf("Rollback del proceso finalizado correctamente")
	return causa
}

func responderFixture(c *Info_torneo_midController, status int, datos map[string]interface{}) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = datos
	c.ServeJSON()
}
