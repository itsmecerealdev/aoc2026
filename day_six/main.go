package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// I am aware this solution is likely best solved with an adj. matrix, but I am more comfortable with adj. lists
type vertex struct {
	// eccentricity uint16
	candidateLocations []point
	setLocation point
	distancesToAnchors []uint16
	id uint16
	edges []uint16
}

type point struct {
	x, y int
}

func (p point)add(x, y int) point {
	return point{
		x: p.x + x,
		y: p.y + y,
	}
}

func (p point)manhattanDistance(target point) int {
	return max(target.x - p.x, -(target.x - p.x)) + max(target.y - p.y, -(target.y - p.y))
}

func intersect(s1, s2 []point) []point {
	if len(s1) == 0 {
		return s2
	}
	if len(s2) == 0 {
		return s1
	}
	seen := make(map[point]bool)
	for _, v := range s1 {
		seen[v] = true
	}
	result := make([]point,0)
	for _, v := range s2 {
		if seen[v] {
			result = append(result, v)
		}
	}
	return result
}

type queue struct {
	items []queueStruct
}

func (q *queue)push(act queueStruct) {
	q.items = append(q.items, act)
}

func (q *queue)pop() (queueStruct, bool) {
	if len(q.items) == 0 {
		return queueStruct{}, false
	}
	item := q.items[0]
	q.items[0] = queueStruct{}
	q.items = q.items[1:]
	return item, true
}

type queueStruct struct {
	depth uint16
	target uint16
}

func (v *vertex)AddEdge(edge uint16) {
	if !slices.Contains(v.edges, edge) {
		v.edges = append(v.edges, edge)
	}
}

func buildGraph(file *os.File) []vertex {
	defer file.Close()
	scanner := bufio.NewScanner(file)
	vertices := make([]vertex, 2000)
	// seen := make(map[uint16]bool)
	for scanner.Scan() {
		line := scanner.Text()
		id, edges, _ := strings.Cut(line, "-")
		idUint16, err := strconv.ParseUint(id, 10, 16)
		if err != nil {
			fmt.Println(err.Error())
			return nil
		}
		edgePieces := strings.Split(edges, ",")
		edgePiecesUint16 := make([]uint16, 0, len(edgePieces))
		for _, edgePiece := range edgePieces {
			pieceUint16, err := strconv.ParseUint(edgePiece, 10, 16)
			if err != nil {
				fmt.Println(err.Error())
				return nil
			}
			edgePiecesUint16 = append(edgePiecesUint16, uint16(pieceUint16))
		}
		vertices[idUint16] =  vertex{
			id: uint16(idUint16),
			edges: edgePiecesUint16,
		}
	}
	for _, vert := range vertices {
		for _, edge := range vert.edges {
			// bidirectional edges since rule states 1-2 === 2-1
			//skip oob edges
			if edge < 0 {
				continue
			}
			if edge >= uint16(len(vertices)) {
				vertices = slices.Grow(vertices, int(edge) - len(vertices) + 1)
				vertices = vertices[:edge+1]
				fmt.Println(len(vertices))
			}
			other := &vertices[edge]
			if len(other.edges) == 0 {
				other.id = edge
				other.AddEdge(vert.id)
			}
			vertices[edge].AddEdge(vert.id)
		}
	}

	lastValid := -1
	for i, vert := range vertices {
		if vert.id != 0 && len(vert.edges) > 0 {
			lastValid = i
		}
	}
	return vertices[:lastValid+1]
}

func main() {
	file, err := os.OpenFile("input.txt", os.O_RDONLY, 0444)
	// file, err := os.OpenFile("input2.txt", os.O_RDONLY, 0444)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	vertices := buildGraph(file)
	vertices[1].setLocation = point{x:47, y:30,}
	vertices[2].setLocation = point{x:29, y:59,}
	vertices[3].setLocation = point{x:56, y:35,}
	anchors := []vertex{ vertices[1], vertices[2], vertices[3], }
	for i := range anchors {
		// maxDist := uint16(0)
		visited := make(map[uint16]bool)
		q := queue{}
		q.push(queueStruct{
			depth: 0,
			target: vertices[i+1].id,
		})
		for {
			// go really should allow this as a for loop structure. i do not see why it doesnt
			if item, popped := q.pop(); popped {
				if visited[item.target] {
					continue
				} else {
					visited[item.target] = true
					vertices[item.target].distancesToAnchors = append(vertices[item.target].distancesToAnchors, item.depth)
					for _, edge := range vertices[item.target].edges {
						q.push(queueStruct{
							target: edge,
							depth: item.depth+1,
						})

					}
					// if maxDist < item.depth + 1 {
						// maxDist = item.depth + 1
					// }
				}
			} else {
				// vertices[i].eccentricity = maxDist
				break
			}
		}
	}
	visited := make(map[uint16]bool)
	q := queue{}
	q.push(queueStruct{
		depth: 0,
		target: 1,
	})
	q.push(queueStruct{
		depth: 0,
		target: 2,
	})
	q.push(queueStruct{
		depth: 0,
		target: 3,
	})
	for {
		if item, popped := q.pop(); popped {
			if visited[item.target] {
				continue
			}
			visited[item.target] = true
			anchor := vertices[item.target].setLocation
			for _, neighbor := range vertices[item.target].edges {
				neighborV := &vertices[neighbor]
				c1 := anchor.add(1,0)
				c2 := anchor.add(-1,0)
				c3 := anchor.add(0,1)
				c4 := anchor.add(0,-1)
				candidates := make([]point, 0, 4)
				if c1.manhattanDistance(anchors[0].setLocation) == int(neighborV.distancesToAnchors[0]) &&
				   c1.manhattanDistance(anchors[1].setLocation) == int(neighborV.distancesToAnchors[1]) &&
				   c1.manhattanDistance(anchors[2].setLocation) == int(neighborV.distancesToAnchors[2]) {
					candidates = append(candidates, c1)
				}
				if c2.manhattanDistance(anchors[0].setLocation) == int(neighborV.distancesToAnchors[0]) &&
				   c2.manhattanDistance(anchors[1].setLocation) == int(neighborV.distancesToAnchors[1]) &&
				   c2.manhattanDistance(anchors[2].setLocation) == int(neighborV.distancesToAnchors[2]) {
					candidates = append(candidates, c2)
				}
				if c3.manhattanDistance(anchors[0].setLocation) == int(neighborV.distancesToAnchors[0]) &&
				   c3.manhattanDistance(anchors[1].setLocation) == int(neighborV.distancesToAnchors[1]) &&
				   c3.manhattanDistance(anchors[2].setLocation) == int(neighborV.distancesToAnchors[2]) {
					candidates = append(candidates, c3)
				}
				if c4.manhattanDistance(anchors[0].setLocation) == int(neighborV.distancesToAnchors[0]) &&
				   c4.manhattanDistance(anchors[1].setLocation) == int(neighborV.distancesToAnchors[1]) &&
				   c4.manhattanDistance(anchors[2].setLocation) == int(neighborV.distancesToAnchors[2]) {
					candidates = append(candidates, c4)
				}
				intersection := intersect(candidates, neighborV.candidateLocations)
				if len(intersection) == 1 {
					vertices[neighbor].setLocation = intersection[0]
					q.push(queueStruct{
						target: neighbor,
					})
				} else {
					vertices[neighbor].candidateLocations = intersection
				}
			}
		} else {
			break
		}
	}
	fmt.Println(vertices[2026].setLocation)
}
