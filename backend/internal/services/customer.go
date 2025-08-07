package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"reach-cx-backend/internal/models"
	"reach-cx-backend/internal/repository"

	"github.com/redis/go-redis/v9"
)

type CustomerService struct {
	customerRepo    *repository.CustomerRepository
	interactionRepo *repository.InteractionRepository
	redisClient     *redis.Client
}

func NewCustomerService(customerRepo *repository.CustomerRepository, interactionRepo *repository.InteractionRepository, redisClient *redis.Client) *CustomerService {
	return &CustomerService{
		customerRepo:    customerRepo,
		interactionRepo: interactionRepo,
		redisClient:     redisClient,
	}
}

func (s *CustomerService) GetAllCustomers() ([]models.Customer, error) {
	ctx := context.Background()
	cacheKey := "customers:all"

	// Try to get from cache first
	cachedData, err := s.redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		var customers []models.Customer
		if err := json.Unmarshal([]byte(cachedData), &customers); err == nil {
			return customers, nil
		}
	}

	// Get from database
	customers, err := s.customerRepo.GetAll()
	if err != nil {
		return nil, err
	}

	// Cache the result for 5 minutes
	customerData, _ := json.Marshal(customers)
	s.redisClient.Set(ctx, cacheKey, customerData, 5*time.Minute)

	return customers, nil
}

func (s *CustomerService) GetCustomerByID(id int) (*models.Customer, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("customer:%d", id)

	// Try to get from cache first
	cachedData, err := s.redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		var customer models.Customer
		if err := json.Unmarshal([]byte(cachedData), &customer); err == nil {
			return &customer, nil
		}
	}

	// Get from database
	customer, err := s.customerRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Cache the result for 10 minutes
	customerData, _ := json.Marshal(customer)
	s.redisClient.Set(ctx, cacheKey, customerData, 10*time.Minute)

	return customer, nil
}

func (s *CustomerService) UpdateCustomer(customer *models.Customer) error {
	err := s.customerRepo.Update(customer)
	if err != nil {
		return err
	}

	// Invalidate cache
	ctx := context.Background()
	s.redisClient.Del(ctx, fmt.Sprintf("customer:%d", customer.ID))
	s.redisClient.Del(ctx, "customers:all")

	return nil
}

func (s *CustomerService) GetCustomerInteractions(customerID int) ([]models.Interaction, error) {
	return s.interactionRepo.GetByCustomerID(customerID)
}

func (s *CustomerService) GetHealthScoreDistribution() (map[string]int, error) {
	ctx := context.Background()
	cacheKey := "health_scores:distribution"

	// Try to get from cache first
	cachedData, err := s.redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		var distribution map[string]int
		if err := json.Unmarshal([]byte(cachedData), &distribution); err == nil {
			return distribution, nil
		}
	}

	// Get from database
	distribution, err := s.customerRepo.GetHealthScoreDistribution()
	if err != nil {
		return nil, err
	}

	// Cache the result for 15 minutes
	distributionData, _ := json.Marshal(distribution)
	s.redisClient.Set(ctx, cacheKey, distributionData, 15*time.Minute)

	return distribution, nil
}

func (s *CustomerService) CalculateHealthScore(customerID int) (float64, error) {
	// This is a simplified health score calculation
	// In a real application, this would be more sophisticated
	
	customer, err := s.customerRepo.GetByID(customerID)
	if err != nil {
		return 0, err
	}

	interactions, err := s.interactionRepo.GetByCustomerID(customerID)
	if err != nil {
		return 0, err
	}

	// Simple scoring algorithm
	score := 100.0

	// Deduct points for open tickets
	openTickets := 0
	for _, interaction := range interactions {
		if interaction.Status == "open" {
			openTickets++
		}
	}
	score -= float64(openTickets) * 10

	// Deduct points for days since last interaction
	daysSinceLastInteraction := int(time.Since(customer.LastInteraction).Hours() / 24)
	if daysSinceLastInteraction > 30 {
		score -= float64(daysSinceLastInteraction-30) * 2
	}

	// Ensure score is between 0 and 100
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score, nil
}