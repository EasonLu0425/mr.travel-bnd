package repository

import (
	"context"
	"backend/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PlaceRepository interface {
	FindByOsmID(ctx context.Context, osmID string) (*model.Place, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.Place, error)
	Create(ctx context.Context, p *model.Place) error
	Search(ctx context.Context, lat, lng, radiusM float64, q string, limit int) ([]model.Place, error)
	GetRecommendations(ctx context.Context, lat, lng, radiusM float64, category string, limit int) ([]model.Place, error)
	CreateReview(ctx context.Context, r *model.PlaceReview) error
	UpsertStats(ctx context.Context, placeID uuid.UUID) error
}

type placeRepo struct{ db *gorm.DB }

func NewPlaceRepository(db *gorm.DB) PlaceRepository { return &placeRepo{db} }

func (r *placeRepo) FindByOsmID(ctx context.Context, osmID string) (*model.Place, error) {
	var p model.Place
	return &p, r.db.WithContext(ctx).Where("osm_id = ?", osmID).First(&p).Error
}
func (r *placeRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Place, error) {
	var p model.Place
	return &p, r.db.WithContext(ctx).Preload("Stats").First(&p, "id = ?", id).Error
}
func (r *placeRepo) Create(ctx context.Context, p *model.Place) error { return r.db.WithContext(ctx).Create(p).Error }
func (r *placeRepo) Search(ctx context.Context, lat, lng, radiusM float64, q string, limit int) ([]model.Place, error) {
	var places []model.Place
	query := r.db.WithContext(ctx).Preload("Stats")
	if q != "" { query = query.Where("name ILIKE ?", "%"+q+"%") }
	err := query.Where("ST_DWithin(ST_MakePoint(longitude,latitude)::geography, ST_MakePoint(?,?)::geography, ?)", lng, lat, radiusM).
		Limit(limit).Find(&places).Error
	return places, err
}
func (r *placeRepo) GetRecommendations(ctx context.Context, lat, lng, radiusM float64, category string, limit int) ([]model.Place, error) {
	var places []model.Place
	query := r.db.WithContext(ctx).Joins("JOIN place_stats ps ON ps.place_id = places.id").
		Where("ps.review_count > 0").
		Where("ST_DWithin(ST_MakePoint(longitude,latitude)::geography, ST_MakePoint(?,?)::geography, ?)", lng, lat, radiusM).
		Preload("Stats")
	if category != "" { query = query.Where("places.category = ?", category) }
	return places, query.Order("ps.bayesian_score DESC").Limit(limit).Find(&places).Error
}
func (r *placeRepo) CreateReview(ctx context.Context, rv *model.PlaceReview) error { return r.db.WithContext(ctx).Create(rv).Error }
func (r *placeRepo) UpsertStats(ctx context.Context, placeID uuid.UUID) error {
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO place_stats (place_id,avg_rating,review_count,visit_count,bayesian_score,updated_at)
		SELECT place_id, AVG(rating)::decimal(3,2), COUNT(*), COUNT(*),
		       ((5.0*3.5+SUM(rating))/(5.0+COUNT(*)))::decimal(5,4), NOW()
		FROM place_reviews WHERE place_id=?
		GROUP BY place_id
		ON CONFLICT(place_id) DO UPDATE SET
		  avg_rating=EXCLUDED.avg_rating,review_count=EXCLUDED.review_count,
		  bayesian_score=EXCLUDED.bayesian_score,updated_at=NOW()`, placeID).Error
}
