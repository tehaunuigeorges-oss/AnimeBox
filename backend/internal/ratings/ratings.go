package ratings

import (
	"errors"
	"time"

	"backend/internal/models"
)

const MaxReview = 2000

var ErrInvalid = errors.New("note invalide")
type Entry struct {
	Item      models.Anime `json:"item"`
	Rating    float64      `json:"rating"` 
	Review    string       `json:"review"`
	UpdatedAt time.Time    `json:"updated_at"`
}

func Valid(rating float64, review string) bool {
	return rating >= 0.5 && rating <= 5 && rating*2 == float64(int(rating*2)) && len(review) <= MaxReview
}
