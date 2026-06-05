package model

import (
	"time"
	"github.com/google/uuid"
)

type ExpenseCategory string
const ( ExpFood ExpenseCategory = "food"; ExpAccom ExpenseCategory = "accommodation"; ExpTransport ExpenseCategory = "transport"; ExpTicket ExpenseCategory = "ticket"; ExpShopping ExpenseCategory = "shopping"; ExpOther ExpenseCategory = "other" )

type SplitType string
const ( SplitEqual SplitType = "equal"; SplitPct SplitType = "percentage"; SplitCustom SplitType = "custom" )

type Expense struct {
	ID         uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ItemID     uuid.UUID       `gorm:"type:uuid;not null;index" json:"item_id"`
	TripID     uuid.UUID       `gorm:"type:uuid;not null;index" json:"trip_id"`
	Title      string          `gorm:"not null" json:"title"`
	Amount     int64           `gorm:"not null" json:"amount"`
	Currency   string          `gorm:"type:varchar(3);default:'TWD'" json:"currency"`
	Category   ExpenseCategory `gorm:"type:varchar(30)" json:"category"`
	PaidByID   uuid.UUID       `gorm:"type:uuid;not null" json:"paid_by_id"`
	PaidBy     User            `gorm:"foreignKey:PaidByID" json:"paid_by,omitempty"`
	SplitType  SplitType       `gorm:"type:varchar(20);default:'equal'" json:"split_type"`
	Splits     []ExpenseSplit  `gorm:"foreignKey:ExpenseID" json:"splits,omitempty"`
	ReceiptURL string          `json:"receipt_url"`
	Notes      string          `json:"notes"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

type ExpenseSplit struct {
	ID         uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ExpenseID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"expense_id"`
	UserID     uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	Amount     int64      `gorm:"not null" json:"amount"`
	Percentage float64    `gorm:"type:decimal(5,2)" json:"percentage"`
	Settled    bool       `gorm:"default:false" json:"settled"`
	SettledAt  *time.Time `json:"settled_at"`
	User       User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type SettlementEntry struct {
	FromUserID uuid.UUID `json:"from_user_id"`
	FromUser   User      `json:"from_user"`
	ToUserID   uuid.UUID `json:"to_user_id"`
	ToUser     User      `json:"to_user"`
	Amount     int64     `json:"amount"`
	Currency   string    `json:"currency"`
}
