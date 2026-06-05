package model

import (
	"time"
	"github.com/google/uuid"
)

type PlaceCategory string
const ( CatRestaurant PlaceCategory = "restaurant"; CatAttraction PlaceCategory = "attraction"; CatAccommodation PlaceCategory = "accommodation"; CatTransport PlaceCategory = "transport"; CatShopping PlaceCategory = "shopping"; CatOther PlaceCategory = "other" )

type Place struct {
	ID           uuid.UUID     `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	OsmID        *string       `gorm:"uniqueIndex" json:"osm_id"`
	Name         string        `gorm:"not null" json:"name"`
	NameLocal    string        `json:"name_local"`
	Category     PlaceCategory `gorm:"type:varchar(30)" json:"category"`
	Address      string        `json:"address"`
	Latitude     float64       `gorm:"not null" json:"latitude"`
	Longitude    float64       `gorm:"not null" json:"longitude"`
	Website      string        `json:"website"`
	Phone        string        `json:"phone"`
	OpeningHours string        `json:"opening_hours"`
	Tags         []byte        `gorm:"type:jsonb" json:"tags"`
	Stats        *PlaceStat    `gorm:"foreignKey:PlaceID" json:"stats,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

type PlaceStat struct {
	PlaceID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"place_id"`
	AvgRating     float64   `gorm:"type:decimal(3,2)" json:"avg_rating"`
	ReviewCount   int       `json:"review_count"`
	VisitCount    int       `json:"visit_count"`
	BayesianScore float64   `gorm:"type:decimal(5,4)" json:"bayesian_score"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type PlaceReview struct {
	ID              uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	PlaceID         uuid.UUID `gorm:"type:uuid;not null;index" json:"place_id"`
	UserID          uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	ItineraryItemID uuid.UUID `gorm:"type:uuid;not null" json:"itinerary_item_id"`
	Rating          int       `gorm:"not null" json:"rating"`
	Comment         string    `json:"comment"`
	User            User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Photo struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ItemID     uuid.UUID `gorm:"type:uuid;not null;index" json:"item_id"`
	UploaderID uuid.UUID `gorm:"type:uuid;not null" json:"uploader_id"`
	URL        string    `gorm:"not null" json:"url"`
	Caption    string    `json:"caption"`
	Uploader   User      `gorm:"foreignKey:UploaderID" json:"uploader,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
