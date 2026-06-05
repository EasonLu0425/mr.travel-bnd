package repository

import (
	"context"
	"time"
	"backend/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ExpenseRepository interface {
	Create(ctx context.Context, e *model.Expense) error
	FindByTripID(ctx context.Context, tripID uuid.UUID) ([]model.Expense, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.Expense, error)
	Update(ctx context.Context, e *model.Expense) error
	Delete(ctx context.Context, id uuid.UUID) error
	SettleSplit(ctx context.Context, splitID uuid.UUID) error
}

type expRepo struct{ db *gorm.DB }

func NewExpenseRepository(db *gorm.DB) ExpenseRepository { return &expRepo{db} }

func (r *expRepo) Create(ctx context.Context, e *model.Expense) error { return r.db.WithContext(ctx).Create(e).Error }
func (r *expRepo) FindByTripID(ctx context.Context, tripID uuid.UUID) ([]model.Expense, error) {
	var es []model.Expense
	return es, r.db.WithContext(ctx).Where("trip_id = ?", tripID).Preload("PaidBy").Preload("Splits.User").Find(&es).Error
}
func (r *expRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Expense, error) {
	var e model.Expense
	return &e, r.db.WithContext(ctx).Preload("PaidBy").Preload("Splits.User").First(&e, "id = ?", id).Error
}
func (r *expRepo) Update(ctx context.Context, e *model.Expense) error { return r.db.WithContext(ctx).Save(e).Error }
func (r *expRepo) Delete(ctx context.Context, id uuid.UUID) error     { return r.db.WithContext(ctx).Delete(&model.Expense{}, "id = ?", id).Error }
func (r *expRepo) SettleSplit(ctx context.Context, splitID uuid.UUID) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&model.ExpenseSplit{}).Where("id = ?", splitID).
		Updates(map[string]interface{}{"settled": true, "settled_at": now}).Error
}
