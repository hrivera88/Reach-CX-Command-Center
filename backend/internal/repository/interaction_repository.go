package repository

import (
	"reach-cx-backend/internal/models"

	"github.com/jmoiron/sqlx"
)

type InteractionRepository struct {
	db *sqlx.DB
}

func NewInteractionRepository(db *sqlx.DB) *InteractionRepository {
	return &InteractionRepository{db: db}
}

func (r *InteractionRepository) GetByCustomerID(customerID int) ([]models.Interaction, error) {
	interactions := []models.Interaction{}
	query := `
		SELECT id, customer_id, type, channel, subject, description, status, 
			   priority, created_at, updated_at, resolved_at
		FROM interactions
		WHERE customer_id = $1
		ORDER BY created_at DESC`

	err := r.db.Select(&interactions, query, customerID)
	return interactions, err
}

func (r *InteractionRepository) GetSummary() (*models.InteractionSummary, error) {
	summary := &models.InteractionSummary{}
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(CASE WHEN status = 'open' THEN 1 END) as open,
			COUNT(CASE WHEN status = 'in_progress' THEN 1 END) as in_progress,
			COUNT(CASE WHEN status = 'resolved' THEN 1 END) as resolved,
			COUNT(CASE WHEN status = 'closed' THEN 1 END) as closed
		FROM interactions`

	err := r.db.Get(summary, query)
	return summary, err
}

func (r *InteractionRepository) GetRecentInteractions(limit int) ([]models.Interaction, error) {
	interactions := []models.Interaction{}
	query := `
		SELECT id, customer_id, type, channel, subject, description, status, 
			   priority, created_at, updated_at, resolved_at
		FROM interactions
		ORDER BY created_at DESC
		LIMIT $1`

	err := r.db.Select(&interactions, query, limit)
	return interactions, err
}