package repository

import (
	"reach-cx-backend/internal/models"

	"github.com/jmoiron/sqlx"
)

type CustomerRepository struct {
	db *sqlx.DB
}

func NewCustomerRepository(db *sqlx.DB) *CustomerRepository {
	return &CustomerRepository{db: db}
}

func (r *CustomerRepository) GetAll() ([]models.Customer, error) {
	customers := []models.Customer{}
	query := `
		SELECT c.*, 
			   COALESCE(MAX(i.created_at), c.created_at) as last_interaction,
			   COUNT(i.id) as total_interactions
		FROM customers c
		LEFT JOIN interactions i ON c.id = i.customer_id
		GROUP BY c.id, c.name, c.email, c.company, c.health_score, c.status, 
				 c.salesforce_id, c.zendesk_id, c.created_at, c.updated_at
		ORDER BY c.health_score DESC`

	err := r.db.Select(&customers, query)
	return customers, err
}

func (r *CustomerRepository) GetByID(id int) (*models.Customer, error) {
	customer := &models.Customer{}
	query := `
		SELECT c.*, 
			   COALESCE(MAX(i.created_at), c.created_at) as last_interaction,
			   COUNT(i.id) as total_interactions
		FROM customers c
		LEFT JOIN interactions i ON c.id = i.customer_id
		WHERE c.id = $1
		GROUP BY c.id, c.name, c.email, c.company, c.health_score, c.status, 
				 c.salesforce_id, c.zendesk_id, c.created_at, c.updated_at`

	err := r.db.Get(customer, query, id)
	return customer, err
}

func (r *CustomerRepository) Update(customer *models.Customer) error {
	query := `
		UPDATE customers 
		SET name = $2, email = $3, company = $4, health_score = $5, 
			status = $6, updated_at = NOW()
		WHERE id = $1`

	_, err := r.db.Exec(query, customer.ID, customer.Name, customer.Email, 
		customer.Company, customer.HealthScore, customer.Status)
	return err
}

func (r *CustomerRepository) GetHealthScoreDistribution() (map[string]int, error) {
	type scoreRange struct {
		Range string `db:"range"`
		Count int    `db:"count"`
	}

	results := []scoreRange{}
	query := `
		SELECT 
			CASE 
				WHEN health_score >= 80 THEN 'healthy'
				WHEN health_score >= 60 THEN 'at_risk'
				ELSE 'critical'
			END as range,
			COUNT(*) as count
		FROM customers
		GROUP BY range`

	err := r.db.Select(&results, query)
	if err != nil {
		return nil, err
	}

	distribution := make(map[string]int)
	for _, result := range results {
		distribution[result.Range] = result.Count
	}

	return distribution, nil
}