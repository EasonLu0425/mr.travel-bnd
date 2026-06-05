package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
	"backend/internal/model"
	"backend/internal/repository"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")
var ErrForbidden = errors.New("forbidden")

type TripService interface {
	Create(ctx context.Context, ownerID uuid.UUID, title, description, currency string, start, end time.Time) (*model.Trip, error)
	GetByID(ctx context.Context, tripID uuid.UUID, userID uuid.UUID) (*model.Trip, error)
	ExploreTrips(ctx context.Context, userID uuid.UUID, limit int) ([]model.Trip, error)
	CopyTrip(ctx context.Context, sourceTripID, ownerID uuid.UUID) (*model.Trip, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]model.Trip, error)
	Update(ctx context.Context, tripID, userID uuid.UUID, updates map[string]interface{}) (*model.Trip, error)
	Delete(ctx context.Context, tripID, userID uuid.UUID) error
	Invite(ctx context.Context, tripID, inviterID uuid.UUID, email string, role model.MemberRole) (*model.Invitation, error)
	AcceptInvitation(ctx context.Context, token string, userID uuid.UUID) error
	ListMembers(ctx context.Context, tripID, userID uuid.UUID) ([]model.TripMember, error)
	RemoveMember(ctx context.Context, tripID, requesterID, targetUserID uuid.UUID) error
	ListDays(ctx context.Context, tripID, userID uuid.UUID) ([]model.TripDay, error)
	GetDay(ctx context.Context, dayID, userID uuid.UUID) (*model.TripDay, error)
	UpdateDay(ctx context.Context, dayID, userID uuid.UUID, updates map[string]interface{}) (*model.TripDay, error)
	AddItem(ctx context.Context, dayID, placeID, userID uuid.UUID, notes string, duration int) (*model.ItineraryItem, error)
	UpdateItem(ctx context.Context, itemID, userID uuid.UUID, updates map[string]interface{}) (*model.ItineraryItem, error)
	DeleteItem(ctx context.Context, itemID, userID uuid.UUID) error
	ReorderItems(ctx context.Context, dayID, userID uuid.UUID, order []struct{ ID uuid.UUID; Order int }) error
	CheckIn(ctx context.Context, itemID, userID uuid.UUID) (*model.ItineraryItem, error)
}

type tripService struct{ repo repository.TripRepository }

func NewTripService(r repository.TripRepository) TripService { return &tripService{r} }

func (s *tripService) Create(ctx context.Context, ownerID uuid.UUID, title, description, currency string, start, end time.Time) (*model.Trip, error) {
	trip := &model.Trip{OwnerID: ownerID, Title: title, Description: description, Currency: currency, StartDate: start, EndDate: end, Status: model.TripStatusPlanning}
	if err := s.repo.Create(ctx, trip); err != nil { return nil, err }

	// Auto-join owner as owner-role member
	_ = s.repo.AddMember(ctx, &model.TripMember{TripID: trip.ID, UserID: ownerID, Role: model.RoleOwner, JoinedAt: time.Now()})

	// Generate trip days
	days := int(end.Sub(start).Hours()/24) + 1
	for i := 0; i < days; i++ {
		_ = s.repo.UpdateDay(ctx, &model.TripDay{TripID: trip.ID, DayNumber: i + 1, Date: start.AddDate(0, 0, i)})
	}
	return s.repo.FindByID(ctx, trip.ID)
}

func (s *tripService) GetByID(ctx context.Context, tripID, userID uuid.UUID) (*model.Trip, error) {
	trip, err := s.repo.FindByID(ctx, tripID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) { return nil, ErrNotFound }
		return nil, err
	}
	if _, err := s.repo.FindMember(ctx, tripID, userID); err != nil { return nil, ErrForbidden }
	return trip, nil
}

func (s *tripService) ListByUser(ctx context.Context, userID uuid.UUID) ([]model.Trip, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *tripService) Update(ctx context.Context, tripID, userID uuid.UUID, updates map[string]interface{}) (*model.Trip, error) {
	m, err := s.repo.FindMember(ctx, tripID, userID)
	if err != nil || m.Role == model.RoleViewer { return nil, ErrForbidden }
	trip, err := s.repo.FindByID(ctx, tripID)
	if err != nil { return nil, ErrNotFound }
	if v, ok := updates["title"].(string); ok { trip.Title = v }
	if v, ok := updates["description"].(string); ok { trip.Description = v }
	if v, ok := updates["cover_url"].(string); ok { trip.CoverURL = v }
	return trip, s.repo.Update(ctx, trip)
}

func (s *tripService) Delete(ctx context.Context, tripID, userID uuid.UUID) error {
	m, err := s.repo.FindMember(ctx, tripID, userID)
	if err != nil || m.Role != model.RoleOwner { return ErrForbidden }
	return s.repo.Delete(ctx, tripID)
}

func (s *tripService) Invite(ctx context.Context, tripID, inviterID uuid.UUID, email string, role model.MemberRole) (*model.Invitation, error) {
	m, err := s.repo.FindMember(ctx, tripID, inviterID)
	if err != nil || m.Role == model.RoleViewer { return nil, ErrForbidden }
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	inv := &model.Invitation{TripID: tripID, InviterID: inviterID, Email: email, Token: hex.EncodeToString(b), Role: role, Status: model.InvPending, ExpiresAt: time.Now().Add(24 * time.Hour)}
	return inv, s.repo.CreateInvitation(ctx, inv)
}

func (s *tripService) AcceptInvitation(ctx context.Context, token string, userID uuid.UUID) error {
	inv, err := s.repo.FindInvitationByToken(ctx, token)
	if err != nil || inv.Status != model.InvPending || time.Now().After(inv.ExpiresAt) { return errors.New("invalid invitation") }
	inv.Status = model.InvAccepted
	_ = s.repo.UpdateInvitation(ctx, inv)
	return s.repo.AddMember(ctx, &model.TripMember{TripID: inv.TripID, UserID: userID, Role: inv.Role, JoinedAt: time.Now()})
}

func (s *tripService) ListMembers(ctx context.Context, tripID, userID uuid.UUID) ([]model.TripMember, error) {
	if _, err := s.repo.FindMember(ctx, tripID, userID); err != nil { return nil, ErrForbidden }
	return s.repo.ListMembers(ctx, tripID)
}

func (s *tripService) RemoveMember(ctx context.Context, tripID, requesterID, targetUserID uuid.UUID) error {
	m, err := s.repo.FindMember(ctx, tripID, requesterID)
	if err != nil || m.Role == model.RoleViewer { return ErrForbidden }
	return s.repo.RemoveMember(ctx, tripID, targetUserID)
}

func (s *tripService) ListDays(ctx context.Context, tripID, userID uuid.UUID) ([]model.TripDay, error) {
	if _, err := s.repo.FindMember(ctx, tripID, userID); err != nil { return nil, ErrForbidden }
	return s.repo.FindDays(ctx, tripID)
}

func (s *tripService) GetDay(ctx context.Context, dayID, userID uuid.UUID) (*model.TripDay, error) {
	return s.repo.FindDay(ctx, dayID)
}

func (s *tripService) UpdateDay(ctx context.Context, dayID, userID uuid.UUID, updates map[string]interface{}) (*model.TripDay, error) {
	day, err := s.repo.FindDay(ctx, dayID)
	if err != nil { return nil, ErrNotFound }
	if v, ok := updates["title"].(string); ok { day.Title = v }
	if v, ok := updates["notes"].(string); ok { day.Notes = v }
	return day, s.repo.UpdateDay(ctx, day)
}

func (s *tripService) AddItem(ctx context.Context, dayID, placeID, userID uuid.UUID, notes string, duration int) (*model.ItineraryItem, error) {
	items, _ := s.repo.FindItems(ctx, dayID)
	item := &model.ItineraryItem{DayID: dayID, PlaceID: placeID, Notes: notes, DurationMinutes: duration, SortOrder: len(items)}
	return item, s.repo.CreateItem(ctx, item)
}

func (s *tripService) UpdateItem(ctx context.Context, itemID, userID uuid.UUID, updates map[string]interface{}) (*model.ItineraryItem, error) {
	item, err := s.repo.FindItem(ctx, itemID)
	if err != nil { return nil, ErrNotFound }
	if v, ok := updates["notes"].(string); ok { item.Notes = v }
	if v, ok := updates["duration_minutes"].(float64); ok { item.DurationMinutes = int(v) }
	return item, s.repo.UpdateItem(ctx, item)
}

func (s *tripService) DeleteItem(ctx context.Context, itemID, userID uuid.UUID) error {
	return s.repo.DeleteItem(ctx, itemID)
}

func (s *tripService) ReorderItems(ctx context.Context, dayID, userID uuid.UUID, order []struct{ ID uuid.UUID; Order int }) error {
	return s.repo.UpdateItemsOrder(ctx, order)
}

func (s *tripService) CheckIn(ctx context.Context, itemID, userID uuid.UUID) (*model.ItineraryItem, error) {
	item, err := s.repo.FindItem(ctx, itemID)
	if err != nil { return nil, ErrNotFound }
	now := time.Now()
	item.CheckedIn = true
	item.CheckedInAt = &now
	return item, s.repo.UpdateItem(ctx, item)
}

func (s *tripService) ExploreTrips(ctx context.Context, userID uuid.UUID, limit int) ([]model.Trip, error) {
	return s.repo.ExploreTrips(ctx, userID, limit)
}

func (s *tripService) CopyTrip(ctx context.Context, sourceTripID, ownerID uuid.UUID) (*model.Trip, error) {
	source, err := s.repo.FindByID(ctx, sourceTripID)
	if err != nil { return nil, ErrNotFound }

	newTrip := &model.Trip{
		OwnerID:     ownerID,
		Title:       source.Title + " (Copy)",
		Description: source.Description,
		CoverURL:    source.CoverURL,
		StartDate:   source.StartDate,
		EndDate:     source.EndDate,
		Status:      model.TripStatusPlanning,
		Currency:    source.Currency,
	}
	if err := s.repo.Create(ctx, newTrip); err != nil { return nil, err }
	_ = s.repo.AddMember(ctx, &model.TripMember{TripID: newTrip.ID, UserID: ownerID, Role: model.RoleOwner, JoinedAt: time.Now()})
	if len(source.Days) > 0 {
		_ = s.repo.CopyDays(ctx, source.Days, newTrip.ID)
	}
	return s.repo.FindByID(ctx, newTrip.ID)
}

