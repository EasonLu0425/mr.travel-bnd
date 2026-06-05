package model

import (
	"time"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TripStatus string
const ( TripStatusPlanning TripStatus = "planning"; TripStatusInProgress TripStatus = "in_progress"; TripStatusCompleted TripStatus = "completed"; TripStatusArchived TripStatus = "archived" )

type MemberRole string
const ( RoleOwner MemberRole = "owner"; RoleEditor MemberRole = "editor"; RoleViewer MemberRole = "viewer" )

type InvitationStatus string
const ( InvPending InvitationStatus = "pending"; InvAccepted InvitationStatus = "accepted"; InvDeclined InvitationStatus = "declined"; InvExpired InvitationStatus = "expired" )

type Trip struct {
	ID          uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	OwnerID     uuid.UUID      `gorm:"type:uuid;not null" json:"owner_id"`
	Owner       User           `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	Title       string         `gorm:"not null" json:"title"`
	Description string         `json:"description"`
	CoverURL    string         `json:"cover_url"`
	StartDate   time.Time      `json:"start_date"`
	EndDate     time.Time      `json:"end_date"`
	Status      TripStatus     `gorm:"type:varchar(20);default:'planning'" json:"status"`
	Currency    string         `gorm:"type:varchar(3);default:'TWD'" json:"currency"`
	Members     []TripMember   `gorm:"foreignKey:TripID" json:"members,omitempty"`
	Days        []TripDay      `gorm:"foreignKey:TripID" json:"days,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type TripMember struct {
	ID       uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	TripID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"trip_id"`
	UserID   uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	Role     MemberRole `gorm:"type:varchar(20);default:'viewer'" json:"role"`
	JoinedAt time.Time  `json:"joined_at"`
	User     User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type Invitation struct {
	ID        uuid.UUID        `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	TripID    uuid.UUID        `gorm:"type:uuid;not null" json:"trip_id"`
	InviterID uuid.UUID        `gorm:"type:uuid;not null" json:"inviter_id"`
	Email     string           `json:"email"`
	Token     string           `gorm:"uniqueIndex;not null" json:"-"`
	Role      MemberRole       `gorm:"type:varchar(20);default:'viewer'" json:"role"`
	Status    InvitationStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	ExpiresAt time.Time        `json:"expires_at"`
	CreatedAt time.Time        `json:"created_at"`
	Trip      Trip             `gorm:"foreignKey:TripID" json:"trip,omitempty"`
	Inviter   User             `gorm:"foreignKey:InviterID" json:"inviter,omitempty"`
}

type TripDay struct {
	ID        uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	TripID    uuid.UUID       `gorm:"type:uuid;not null;index" json:"trip_id"`
	DayNumber int             `gorm:"not null" json:"day_number"`
	Date      time.Time       `json:"date"`
	Title     string          `json:"title"`
	Notes     string          `json:"notes"`
	Items     []ItineraryItem `gorm:"foreignKey:DayID" json:"items,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type ItineraryItem struct {
	ID              uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	DayID           uuid.UUID  `gorm:"type:uuid;not null;index" json:"day_id"`
	PlaceID         uuid.UUID  `gorm:"type:uuid;not null" json:"place_id"`
	SortOrder       int        `gorm:"default:0" json:"sort_order"`
	Notes           string     `json:"notes"`
	DurationMinutes int        `json:"duration_minutes"`
	CheckedIn       bool       `gorm:"default:false" json:"checked_in"`
	CheckedInAt     *time.Time `json:"checked_in_at"`
	Place           Place      `gorm:"foreignKey:PlaceID" json:"place,omitempty"`
	Photos          []Photo    `gorm:"foreignKey:ItemID" json:"photos,omitempty"`
	Expenses        []Expense  `gorm:"foreignKey:ItemID" json:"expenses,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type Notification struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Data      []byte    `gorm:"type:jsonb" json:"data"`
	Read      bool      `gorm:"default:false" json:"read"`
	CreatedAt time.Time `json:"created_at"`
}
