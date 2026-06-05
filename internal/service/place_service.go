package service

import (
	"context"
	"backend/internal/model"
	"backend/internal/repository"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PlaceService interface {
	Search(ctx context.Context, q string, lat, lng, radiusM float64) ([]model.Place, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Place, error)
	Create(ctx context.Context, place *model.Place) (*model.Place, error)
	GetRecommendations(ctx context.Context, lat, lng, radiusM float64, category string, limit int) ([]model.Place, error)
	AddReview(ctx context.Context, review *model.PlaceReview) error
}

type placeService struct {
	repo repository.PlaceRepository
	osm  OSMService
}

func NewPlaceService(r repository.PlaceRepository, osm OSMService) PlaceService {
	return &placeService{repo: r, osm: osm}
}

func (s *placeService) Search(ctx context.Context, q string, lat, lng, radiusM float64) ([]model.Place, error) {
	// Try local DB first
	local, err := s.repo.Search(ctx, lat, lng, radiusM, q, 20)
	if err == nil && len(local) >= 5 { return local, nil }

	// Fallback to OSM Nominatim
	osmResults, err := s.osm.Search(ctx, q, lat, lng)
	if err != nil { return local, nil }

	for _, osm := range osmResults {
		if osm.OsmID == "" { continue }
		if _, err := s.repo.FindByOsmID(ctx, osm.OsmID); err == gorm.ErrRecordNotFound {
			_ = s.repo.Create(ctx, s.osm.ToPlace(osm))
		}
	}
	return s.repo.Search(ctx, lat, lng, radiusM, q, 20)
}

func (s *placeService) GetByID(ctx context.Context, id uuid.UUID) (*model.Place, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *placeService) Create(ctx context.Context, place *model.Place) (*model.Place, error) {
	return place, s.repo.Create(ctx, place)
}

func (s *placeService) GetRecommendations(ctx context.Context, lat, lng, radiusM float64, category string, limit int) ([]model.Place, error) {
	if limit == 0 { limit = 20 }
	return s.repo.GetRecommendations(ctx, lat, lng, radiusM, category, limit)
}

func (s *placeService) AddReview(ctx context.Context, review *model.PlaceReview) error {
	if err := s.repo.CreateReview(ctx, review); err != nil { return err }
	return s.repo.UpsertStats(ctx, review.PlaceID)
}
