package service

import (
	"context"
	"backend/internal/model"
	"backend/internal/repository"
	"github.com/google/uuid"
)

type ExpenseService interface {
	Create(ctx context.Context, e *model.Expense) (*model.Expense, error)
	ListByTrip(ctx context.Context, tripID uuid.UUID) ([]model.Expense, error)
	Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (*model.Expense, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Settlement(ctx context.Context, tripID uuid.UUID) ([]model.SettlementEntry, error)
	SettleSplit(ctx context.Context, splitID uuid.UUID) error
}

type expenseService struct {
	repo     repository.ExpenseRepository
	tripRepo repository.TripRepository
}

func NewExpenseService(r repository.ExpenseRepository, t repository.TripRepository) ExpenseService {
	return &expenseService{r, t}
}

func (s *expenseService) Create(ctx context.Context, e *model.Expense) (*model.Expense, error) {
	return e, s.repo.Create(ctx, e)
}

func (s *expenseService) ListByTrip(ctx context.Context, tripID uuid.UUID) ([]model.Expense, error) {
	return s.repo.FindByTripID(ctx, tripID)
}

func (s *expenseService) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (*model.Expense, error) {
	e, err := s.repo.FindByID(ctx, id)
	if err != nil { return nil, err }
	if v, ok := updates["title"].(string); ok { e.Title = v }
	if v, ok := updates["notes"].(string); ok { e.Notes = v }
	return e, s.repo.Update(ctx, e)
}

func (s *expenseService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

// Settlement uses the minimum-transfers greedy algorithm
func (s *expenseService) Settlement(ctx context.Context, tripID uuid.UUID) ([]model.SettlementEntry, error) {
	expenses, err := s.repo.FindByTripID(ctx, tripID)
	if err != nil { return nil, err }

	balances := map[uuid.UUID]int64{} // positive = creditor, negative = debtor
	userMap := map[uuid.UUID]model.User{}

	for _, exp := range expenses {
		userMap[exp.PaidByID] = exp.PaidBy
		balances[exp.PaidByID] += exp.Amount
		for _, split := range exp.Splits {
			userMap[split.UserID] = split.User
			if !split.Settled { balances[split.UserID] -= split.Amount }
		}
	}

	type balance struct{ id uuid.UUID; amt int64 }
	var creditors, debtors []balance
	for id, amt := range balances {
		if amt > 0 { creditors = append(creditors, balance{id, amt}) } else if amt < 0 { debtors = append(debtors, balance{id, -amt}) }
	}

	var entries []model.SettlementEntry
	ci, di := 0, 0
	for ci < len(creditors) && di < len(debtors) {
		c, d := &creditors[ci], &debtors[di]
		transfer := c.amt
		if d.amt < transfer { transfer = d.amt }
		entries = append(entries, model.SettlementEntry{
			FromUserID: d.id, FromUser: userMap[d.id],
			ToUserID: c.id, ToUser: userMap[c.id],
			Amount: transfer, Currency: "TWD",
		})
		c.amt -= transfer; d.amt -= transfer
		if c.amt == 0 { ci++ }
		if d.amt == 0 { di++ }
	}
	return entries, nil
}

func (s *expenseService) SettleSplit(ctx context.Context, splitID uuid.UUID) error {
	return s.repo.SettleSplit(ctx, splitID)
}
