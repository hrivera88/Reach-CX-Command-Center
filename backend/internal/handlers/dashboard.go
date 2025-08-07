package handlers

import (
	"net/http"

	"reach-cx-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	customerService *services.CustomerService
}

func NewDashboardHandler(customerService *services.CustomerService) *DashboardHandler {
	return &DashboardHandler{customerService: customerService}
}

type DashboardMetrics struct {
	TotalCustomers      int            `json:"total_customers"`
	HealthyCustomers    int            `json:"healthy_customers"`
	AtRiskCustomers     int            `json:"at_risk_customers"`
	CriticalCustomers   int            `json:"critical_customers"`
	HealthDistribution  map[string]int `json:"health_distribution"`
	AverageHealthScore  float64        `json:"average_health_score"`
}

func (h *DashboardHandler) GetMetrics(c *gin.Context) {
	customers, err := h.customerService.GetAllCustomers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	distribution, err := h.customerService.GetHealthScoreDistribution()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Calculate metrics
	totalCustomers := len(customers)
	var totalScore float64
	
	for _, customer := range customers {
		totalScore += customer.HealthScore
	}

	averageScore := float64(0)
	if totalCustomers > 0 {
		averageScore = totalScore / float64(totalCustomers)
	}

	metrics := DashboardMetrics{
		TotalCustomers:     totalCustomers,
		HealthyCustomers:   distribution["healthy"],
		AtRiskCustomers:    distribution["at_risk"],
		CriticalCustomers:  distribution["critical"],
		HealthDistribution: distribution,
		AverageHealthScore: averageScore,
	}

	c.JSON(http.StatusOK, metrics)
}

func (h *DashboardHandler) GetHealthScores(c *gin.Context) {
	customers, err := h.customerService.GetAllCustomers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Extract health scores with customer info
	type customerHealthScore struct {
		ID          int     `json:"id"`
		Name        string  `json:"name"`
		Company     string  `json:"company"`
		HealthScore float64 `json:"health_score"`
		Status      string  `json:"status"`
	}

	var healthScores []customerHealthScore
	for _, customer := range customers {
		healthScores = append(healthScores, customerHealthScore{
			ID:          customer.ID,
			Name:        customer.Name,
			Company:     customer.Company,
			HealthScore: customer.HealthScore,
			Status:      customer.Status,
		})
	}

	c.JSON(http.StatusOK, gin.H{"health_scores": healthScores})
}