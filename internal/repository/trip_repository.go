package repository

import (
	"context"
	"backend/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TripRepository interface {
	Create(ctx context.Context, t *model.Trip) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Trip, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]model.Trip, error)
	ExploreTrips(ctx context.Context, excludeUserID uuid.UUID, limit int) ([]model.Trip, error)
	CopyDays(ctx context.Context, sourceDays []model.TripDay, newTripID uuid.UUID) error
	Update(ctx context.Context, t *model.Trip) error
	Delete(ctx context.Context, id uuid.UUID) error
	AddMember(ctx context.Context, m *model.TripMember) error
	FindMember(ctx context.Context, tripID, userID uuid.UUID) (*model.TripMember, error)
	RemoveMember(ctx context.Context, tripID, userID uuid.UUID) error
	ListMembers(ctx context.Context, tripID uuid.UUID) ([]model.TripMember, error)
	CreateInvitation(ctx context.Context, inv *model.Invitation) error
	FindInvitationByToken(ctx context.Context, token string) (*model.Invitation, error)
	UpdateInvitation(ctx context.Context, inv *model.Invitation) error
	FindDays(ctx context.Context, tripID uuid.UUID) ([]model.TripDay, error)
	FindDay(ctx context.Context, dayID uuid.UUID) (*model.TripDay, error)
	UpdateDay(ctx context.Context, d *model.TripDay) error
	FindItems(ctx context.Context, dayID uuid.UUID) ([]model.ItineraryItem, error)
	FindItem(ctx context.Context, itemID uuid.UUID) (*model.ItineraryItem, error)
	CreateItem(ctx context.Context, item *model.ItineraryItem) error
	UpdateItem(ctx context.Context, item *model.ItineraryItem) error
	DeleteItem(ctx context.Context, itemID uuid.UUID) error
	UpdateItemsOrder(ctx context.Context, updates []struct{ ID uuid.UUID; Order int }) error
}

type tripRepo struct{ db *gorm.DB }

func NewTripRepository(db *gorm.DB) TripRepository { return &tripRepo{db} }

func (r *tripRepo) Create(ctx context.Context, t *model.Trip) error { return r.db.WithContext(ctx).Create(t).Error }
func (r *tripRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Trip, error) {
	var t model.Trip
	err := r.db.WithContext(ctx).Preload("Owner").Preload("Members.User").Preload("Days").First(&t, "id = ? AND deleted_at IS NULL", id).Error
	return &t, err
}
func (r *tripRepo) FindByUserID(ctx context.Context, userID uuid.UUID) ([]model.Trip, error) {
	var trips []model.Trip
	err := r.db.WithContext(ctx).
		Joins("JOIN trip_members ON trip_members.trip_id = trips.id").
		Where("trip_members.user_id = ? AND trips.deleted_at IS NULL", userID).
		Preload("Owner").Find(&trips).Error
	return trips, err
}
func (r *tripRepo) Update(ctx context.Context, t *model.Trip) error { return r.db.WithContext(ctx).Save(t).Error }
func (r *tripRepo) Delete(ctx context.Context, id uuid.UUID) error  { return r.db.WithContext(ctx).Delete(&model.Trip{}, "id = ?", id).Error }
func (r *tripRepo) AddMember(ctx context.Context, m *model.TripMember) error { return r.db.WithContext(ctx).Create(m).Error }
func (r *tripRepo) FindMember(ctx context.Context, tripID, userID uuid.UUID) (*model.TripMember, error) {
	var m model.TripMember
	return &m, r.db.WithContext(ctx).Where("trip_id = ? AND user_id = ?", tripID, userID).First(&m).Error
}
func (r *tripRepo) RemoveMember(ctx context.Context, tripID, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.TripMember{}, "trip_id = ? AND user_id = ?", tripID, userID).Error
}
func (r *tripRepo) ListMembers(ctx context.Context, tripID uuid.UUID) ([]model.TripMember, error) {
	var ms []model.TripMember
	return ms, r.db.WithContext(ctx).Where("trip_id = ?", tripID).Preload("User").Find(&ms).Error
}
func (r *tripRepo) CreateInvitation(ctx context.Context, inv *model.Invitation) error { return r.db.WithContext(ctx).Create(inv).Error }
func (r *tripRepo) FindInvitationByToken(ctx context.Context, token string) (*model.Invitation, error) {
	var inv model.Invitation
	return &inv, r.db.WithContext(ctx).Preload("Trip").Preload("Inviter").Where("token = ?", token).First(&inv).Error
}
func (r *tripRepo) UpdateInvitation(ctx context.Context, inv *model.Invitation) error { return r.db.WithContext(ctx).Save(inv).Error }
func (r *tripRepo) FindDays(ctx context.Context, tripID uuid.UUID) ([]model.TripDay, error) {
	var days []model.TripDay
	return days, r.db.WithContext(ctx).Where("trip_id = ?", tripID).Order("day_number ASC").Find(&days).Error
}
func (r *tripRepo) FindDay(ctx context.Context, dayID uuid.UUID) (*model.TripDay, error) {
	var d model.TripDay
	return &d, r.db.WithContext(ctx).Preload("Items.Place").Preload("Items.Photos").First(&d, "id = ?", dayID).Error
}
func (r *tripRepo) UpdateDay(ctx context.Context, d *model.TripDay) error { return r.db.WithContext(ctx).Save(d).Error }
func (r *tripRepo) FindItems(ctx context.Context, dayID uuid.UUID) ([]model.ItineraryItem, error) {
	var items []model.ItineraryItem
	return items, r.db.WithContext(ctx).Where("day_id = ?", dayID).Order("sort_order ASC").Preload("Place").Preload("Photos").Find(&items).Error
}
func (r *tripRepo) FindItem(ctx context.Context, itemID uuid.UUID) (*model.ItineraryItem, error) {
	var item model.ItineraryItem
	return &item, r.db.WithContext(ctx).Preload("Place").First(&item, "id = ?", itemID).Error
}
func (r *tripRepo) CreateItem(ctx context.Context, item *model.ItineraryItem) error { return r.db.WithContext(ctx).Create(item).Error }
func (r *tripRepo) UpdateItem(ctx context.Context, item *model.ItineraryItem) error { return r.db.WithContext(ctx).Save(item).Error }
func (r *tripRepo) DeleteItem(ctx context.Context, itemID uuid.UUID) error { return r.db.WithContext(ctx).Delete(&model.ItineraryItem{}, "id = ?", itemID).Error }
func (r *tripRepo) UpdateItemsOrder(ctx context.Context, updates []struct{ ID uuid.UUID; Order int }) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, u := range updates {
			if err := tx.Model(&model.ItineraryItem{}).Where("id = ?", u.ID).Update("sort_order", u.Order).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *tripRepo) ExploreTrips(ctx context.Context, excludeUserID uuid.UUID, limit int) ([]model.Trip, error) {
	var trips []model.Trip
	if limit == 0 { limit = 20 }
	err := r.db.WithContext(ctx).
		Where("owner_id != ? AND deleted_at IS NULL", excludeUserID).
		Preload("Owner").Preload("Days").
		Order("created_at DESC").Limit(limit).Find(&trips).Error
	return trips, err
}

func (r *tripRepo) CopyDays(ctx context.Context, sourceDays []model.TripDay, newTripID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, day := range sourceDays {
			var items []model.ItineraryItem
			tx.Where("day_id = ?", day.ID).Order("sort_order ASC").Find(&items)
			newDay := model.TripDay{TripID: newTripID, DayNumber: day.DayNumber, Date: day.Date, Title: day.Title, Notes: day.Notes}
			if err := tx.Create(&newDay).Error; err != nil { return err }
			for _, item := range items {
				newItem := model.ItineraryItem{DayID: newDay.ID, PlaceID: item.PlaceID, SortOrder: item.SortOrder, Notes: item.Notes, DurationMinutes: item.DurationMinutes}
				if err := tx.Create(&newItem).Error; err != nil { return err }
			}
		}
		return nil
	})
}

