package services

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

type PartidoGrupo struct {
	Equipo1 int
	Equipo2 int
}

func GenerarTodosContraTodos(equipos []int) ([][]PartidoGrupo, error) {
	if len(equipos) == 0 {
		return nil, fmt.Errorf("cada grupo debe tener al menos un equipo")
	}

	ordenados := append([]int(nil), equipos...)
	sort.Ints(ordenados)
	for i, id := range ordenados {
		if id <= 0 {
			return nil, fmt.Errorf("los IDs de equipo deben ser positivos")
		}
		if i > 0 && id == ordenados[i-1] {
			return nil, fmt.Errorf("el equipo %d está duplicado en el grupo", id)
		}
	}
	if len(ordenados) == 1 {
		return [][]PartidoGrupo{}, nil
	}

	if len(ordenados)%2 != 0 {
		ordenados = append(ordenados, 0)
	}

	rondas := make([][]PartidoGrupo, 0, len(ordenados)-1)
	for ronda := 0; ronda < len(ordenados)-1; ronda++ {
		partidos := make([]PartidoGrupo, 0, len(ordenados)/2)
		for i := 0; i < len(ordenados)/2; i++ {
			equipo1 := ordenados[i]
			equipo2 := ordenados[len(ordenados)-1-i]
			if equipo1 == 0 || equipo2 == 0 {
				continue
			}
			partidos = append(partidos, PartidoGrupo{
				Equipo1: equipo1,
				Equipo2: equipo2,
			})
		}
		rondas = append(rondas, partidos)

		ultimo := ordenados[len(ordenados)-1]
		copy(ordenados[2:], ordenados[1:len(ordenados)-1])
		ordenados[1] = ultimo
	}

	return rondas, nil
}

func GenerarPrimeraRondaEliminacion(equipos []int) ([][]PartidoGrupo, []int, string, error) {
	if len(equipos) < 2 {
		return nil, nil, "", fmt.Errorf("se necesitan al menos dos equipos para una eliminación directa")
	}

	ordenados := append([]int(nil), equipos...)
	sort.Ints(ordenados)
	for i, id := range ordenados {
		if id <= 0 {
			return nil, nil, "", fmt.Errorf("los IDs de equipo deben ser positivos")
		}
		if i > 0 && id == ordenados[i-1] {
			return nil, nil, "", fmt.Errorf("el equipo %d está duplicado", id)
		}
	}

	potenciaInferior := 1
	for potenciaInferior*2 < len(ordenados) {
		potenciaInferior *= 2
	}
	cantidadPartidos := len(ordenados) - potenciaInferior
	cantidadPases := len(ordenados) - 2*cantidadPartidos

	fase := ""
	switch {
	case len(ordenados) <= 2:
		fase = "Final"
	case len(ordenados) <= 4:
		fase = "Semifinal"
	case len(ordenados) <= 8:
		fase = "Cuartos"
	case len(ordenados) <= 16:
		fase = "Octavos"
	default:
		return nil, nil, "", fmt.Errorf("la eliminación directa admite hasta 16 equipos")
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rng.Shuffle(len(ordenados), func(i, j int) {
		ordenados[i], ordenados[j] = ordenados[j], ordenados[i]
	})

	pasesDirectos := append([]int(nil), ordenados[:cantidadPases]...)
	equiposEnRonda := ordenados[cantidadPases:]
	partidos := make([]PartidoGrupo, 0, cantidadPartidos)
	for i := 0; i < len(equiposEnRonda); i += 2 {
		partidos = append(partidos, PartidoGrupo{
			Equipo1: equiposEnRonda[i],
			Equipo2: equiposEnRonda[i+1],
		})
	}

	return [][]PartidoGrupo{partidos}, pasesDirectos, fase, nil
}

func ProgramarRondas(inicio, fin time.Time, cantidad int) ([]time.Time, error) {
	if cantidad < 0 {
		return nil, fmt.Errorf("la cantidad de rondas no puede ser negativa")
	}
	if cantidad == 0 {
		return []time.Time{}, nil
	}
	if fin.Before(inicio) {
		return nil, fmt.Errorf("el fin de la programación es anterior al inicio")
	}
	if cantidad == 1 {
		return []time.Time{inicio}, nil
	}

	intervalo := fin.Sub(inicio)
	paso := intervalo / time.Duration(cantidad-1)
	resto := intervalo % time.Duration(cantidad-1)
	horarios := make([]time.Time, cantidad)
	for ronda := 0; ronda < cantidad; ronda++ {
		desplazamiento := paso*time.Duration(ronda) +
			resto*time.Duration(ronda)/time.Duration(cantidad-1)
		horarios[ronda] = inicio.Add(desplazamiento)
	}
	return horarios, nil
}
