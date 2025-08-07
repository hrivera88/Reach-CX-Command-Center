package models

import (
	"time"
)

type Customer struct {
	ID                int       `json:"id" db:"id"`
	Name              string    `json:"name" db:"name"`
	Email             string    `json:"email" db:"email"`
	Company           string    `json:"company" db:"company"`
	HealthScore       float64   `json:"health_score" db:"health_score"`
	LastInteraction   time.Time `json:"last_interaction" db:"last_interaction"`
	TotalInteractions int       `json:"total_interactions" db:"total_interactions"`
	Status            string    `json:"status" db:"status"`
	SalesforceID      string    `json:"salesforce_id" db:"salesforce_id"`
	ZendeskID         string    `json:"zendesk_id" db:"zendesk_id"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

type CustomerMetrics struct {
	CustomerID        int     `json:"customer_id" db:"customer_id"`
	SupportTickets    int     `json:"support_tickets" db:"support_tickets"`
	ResolvedTickets   int     `json:"resolved_tickets" db:"resolved_tickets"`
	AvgResponseTime   float64 `json:"avg_response_time" db:"avg_response_time"`
	SatisfactionScore float64 `json:"satisfaction_score" db:"satisfaction_score"`
	Revenue           float64 `json:"revenue" db:"revenue"`
	LastLoginDays     int     `json:"last_login_days" db:"last_login_days"`
}

type HealthScoreComponents struct {
	SupportHealth      float64 `json:"support_health"`
	EngagementHealth   float64 `json:"engagement_health"`
	SatisfactionHealth float64 `json:"satisfaction_health"`
	RevenueHealth      float64 `json:"revenue_health"`
}