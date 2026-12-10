package six

import (
	"aoc2026/internal/util"
	"log"
	"math"
	"slices"
	"strconv"
	"strings"
)

type Light struct {
	Lamp        int64
	Connections []int64
}

func NewLight(input string) Light {
	split := strings.Split(input, "-")
	lamp, err := strconv.ParseInt(split[0], 10, 64)
	if err != nil {
		panic(err)
	}
	connectionsStr := strings.Split(split[1], ",")
	connections := make([]int64, len(connectionsStr))
	for i, connection := range connectionsStr {
		num, err := strconv.ParseInt(connection, 10, 64)
		if err != nil {
			panic(err)
		}
		connections[i] = num
	}

	return Light{
		Lamp:        lamp,
		Connections: connections,
	}
}

type LightGrid [][]Light

func Run() {
	RunOne()
}

func RunOne() {
	b := util.GetInputForDay(6, false)
	lights := initLights(strings.Fields(string(b)))
	lights = append(lights, findUncalledLights(lights)...)
	connectedLights := connectLights(lights)
	gridSize := math.Sqrt(float64(len(lights)))
	grid := initGrid(int(gridSize))
	// set initial
	grid[0][0], connectedLights = getFirstCornerPiece(connectedLights)
	for y := range grid {
		for x := range grid[y] {
			// find amount of neighbours\
			neighborsToCheck := make([]Light, 0)
			if x != 0 {
				neighborsToCheck = append(neighborsToCheck, grid[y][x-1])
			}
			if x != len(grid)-1 {
				neighborsToCheck = append(neighborsToCheck, grid[y][x+1])
			}
			if y != 0 {
				neighborsToCheck = append(neighborsToCheck, grid[y-1][x])
			}
			if y != len(grid)-1 {
				neighborsToCheck = append(neighborsToCheck, grid[y+1][x])
			}
			options := make([]int64, 0)
			for _, nb := range neighborsToCheck {
				options = slices.Concat(nb.Connections, options)
			}
			// so we're looking for lights connected to the current light with nb amount of connections
			for _, option := range options {
				// we validate the neighbors to see if it checks out
				// if not at the left bound, we check x - 1
				possible := slices.IndexFunc(neighborsToCheck, func(nb Light) bool {
					return !lampsCanBeNeighbors(option, nb)
				}) < 0
				if !possible {
					continue
				} else {
					idx := slices.IndexFunc(connectedLights, func(l Light) bool {
						return l.Lamp == option
					})
					if idx >= 0 && len(connectedLights[idx].Connections) == len(neighborsToCheck) {
						grid[y][x] = connectedLights[idx]
						connectedLights = slices.Delete(connectedLights, idx, idx+1)
						break
					}
				}
			}

		}
	}

	// We have the grid, now let's look for the correct orientation
	RunTwo(grid)
	log.Printf("D6A1: %d", grid[len(grid)/2][len(grid)/2].Lamp)

}

func RunTwo(lg LightGrid) {
	correct := false
	for !correct {
		correct = orientationIsCorrect(lg)
		if !correct {
			lg = transpose(lg)
			correct = orientationIsCorrect(lg)
		}
		if !correct {
			slices.Reverse(lg)
			correct = orientationIsCorrect(lg)
		}
	}
	searchID := int64(2026)
	x := -1
	y := -1
	for i, lightRow := range lg {
		x = slices.IndexFunc(lightRow, func(l Light) bool {
			return l.Lamp == searchID
		})
		if x >= 0 {
			y = i
			break
		}
	}
	one := findLight(lg, 1)
	log.Printf("D6A2: %d,%d", x+47-one.x, y+30-one.y)
}

type lightCoordinate struct {
	x int
	y int
}

func orientationIsCorrect(grid LightGrid) bool {
	coords := []lightCoordinate{
		{47, 30},
		{29, 59},
		{56, 35},
	}

	one := findLight(grid, 1)
	for i, coord := range coords {
		c := findLight(grid, int64(i+1))
		// needs the offset since coords don't match grid
		if c.x-one.x != coord.x-47 || c.y-one.y != coord.y-30 {
			return false
		}
	}
	return true
}

func transpose(lg LightGrid) LightGrid {
	size := len(lg)
	transposed := initGrid(size)

	for i := range size {
		for j := range size {
			transposed[j][i] = lg[i][j]
		}
	}
	return transposed
}

func lampsCanBeNeighbors(lamp int64, neighbor Light) bool {
	return neighbor.Lamp <= 0 || slices.Index(neighbor.Connections, lamp) >= 0
}

func initGrid(gs int) LightGrid {
	lg := make([][]Light, gs)

	for i := range lg {
		lg[i] = make([]Light, gs)
	}

	return lg
}

func initLights(lines []string) []Light {
	lights := make([]Light, len(lines))
	for i, line := range lines {
		lights[i] = NewLight(line)
	}

	return lights
}

func connectLights(lights []Light) []Light {
	for i, light := range lights {
		connections := findConnectionIntsForLight(lights[i], lights)
		connectionsToAdd := append(light.Connections, connections...)

		lights[i].Connections = util.RemoveDuplicateValues(connectionsToAdd)
	}

	return lights
}

func findUncalledLights(lights []Light) []Light {
	newLights := make([]Light, 0)
	for _, light := range lights {
		for _, connection := range light.Connections {
			idx := slices.IndexFunc(slices.Concat(lights, newLights), func(l Light) bool {
				return l.Lamp == connection
			})
			if idx < 0 {
				// light doesn't exist, create it
				newLights = append(newLights, Light{
					Lamp:        connection,
					Connections: []int64{light.Lamp},
				})
			}
		}
	}
	return newLights
}

func getFirstCornerPiece(lights []Light) (Light, []Light) {
	idx := slices.IndexFunc(lights, func(l Light) bool {
		return len(l.Connections) <= 2
	})
	light := lights[idx]
	lights = slices.Delete(lights, idx, idx+1)
	return light, lights
}

func findConnectionIntsForLight(searchLight Light, lights []Light) []int64 {
	connections := make([]int64, 0)
	for _, light := range lights {
		if light.Lamp == searchLight.Lamp {
			continue
		}
		i := slices.Index(light.Connections, searchLight.Lamp)
		if i >= 0 {
			connections = append(connections, light.Lamp)
		}
	}
	return connections
}

func findLight(grid LightGrid, id int64) lightCoordinate {
	for y, row := range grid {
		x := slices.IndexFunc(row, func(l Light) bool { return l.Lamp == id })
		if x >= 0 {
			return lightCoordinate{x, y}
		}
	}
	return lightCoordinate{}
}
