package catalog

import (
	"slices"

	"backend/internal/models"
)

var Sizes = []int{10, 20, 30}

type Page struct {
	Items  []models.Anime
	Number int
	Size   int
	Total  int 
}

func Paginate(animes []models.Anime, number, size int) Page {
	if !slices.Contains(Sizes, size) {
		size = Sizes[0]
	}
	total := max(1, (len(animes)+size-1)/size)
	number = min(max(number, 1), total)

	start := (number - 1) * size
	end := min(start+size, len(animes))

	return Page{Items: animes[start:end], Number: number, Size: size, Total: total}
}