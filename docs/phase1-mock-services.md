### `phase1-mock-services.md`

```markdown
# Mock External Services for Phase 1

## Overview
Since we're building an MVP without real integrations, we'll create mock services that simulate external systems. These will help demonstrate integration patterns.

## Mock Services Setup

### 1. Mock Salesforce API
```
```go
// mock-services/salesforce/main.go
package main

import (
    "encoding/json"
    "log"
    "net/http"
    "github.com/gin-gonic/gin"
)

type Account struct {
    Id            string  `json:"Id"`
    Name          string  `json:"Name"`
    AnnualRevenue float64 `json:"AnnualRevenue"`
    Industry      string  `json:"Industry"`
    Type          string  `json:"Type"`
    CreatedDate   string  `json:"CreatedDate"`
}

type Contact struct {
    Id        string `json:"Id"`
    FirstName string `json:"FirstName"`
    LastName  string `json:"LastName"`
    Email     string `json:"Email"`
    AccountId string `json:"AccountId"`
    Title     string `json:"Title"`
}

func main() {
    r := gin.Default()
    
    // Mock OAuth endpoint
    r.POST("/services/oauth2/token", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "access_token": "mock-sf-token-12345",
            "instance_url": "http://localhost:3001",
            "token_type":   "Bearer",
        })
    })
    
    // Mock Accounts endpoint
    r.GET("/services/data/v58.0/sobjects/Account", func(c *gin.Context) {
        accounts := []Account{
            {
                Id:            "001xx000003DHP1",
                Name:          "Acme Corporation",
                AnnualRevenue: 1000000,
                Industry:      "Technology",
                Type:          "Customer",
                CreatedDate:   "2023-01-15T10:30:00Z",
            },
            {
                Id:            "001xx000003DHP2",
                Name:          "Global Retail Inc",
                AnnualRevenue: 5000000,
                Industry:      "Retail",
                Type:          "Customer",
                CreatedDate:   "2023-03-20T14:45:00Z",
            },
        }
        
        c.JSON(200, gin.H{
            "totalSize": len(accounts),
            "done":      true,
            "records":   accounts,
        })
    })
    
    // Mock Contacts endpoint
    r.GET("/services/data/v58.0/sobjects/Contact", func(c *gin.Context) {
        contacts := []Contact{
            {
                Id:        "003xx000004TMM2",
                FirstName: "John",
                LastName:  "Doe",
                Email:     "john.doe@acme.com",
                AccountId: "001xx000003DHP1",
                Title:     "VP of Engineering",
            },
            {
                Id:        "003xx000004TMM3",
                FirstName: "Jane",
                LastName:  "Smith",
                Email:     "jane.smith@globalretail.com",
                AccountId: "001xx000003DHP2",
                Title:     "Director of IT",
            },
        }
        
        c.JSON(200, gin.H{
            "totalSize": len(contacts),
            "done":      true,
            "records":   contacts,
        })
    })
    
    log.Println("Mock Salesforce API running on :3001")
    r.Run(":3001")
}
```
```markdown
### 2. Mock Zendesk API
```
```go
// mock-services/zendesk/main.go
package main

import (
    "encoding/json"
    "log"
    "math/rand"
    "net/http"
    "time"
    "github.com/gin-gonic/gin"
)

type Ticket struct {
    Id               int      `json:"id"`
    Subject          string   `json:"subject"`
    Description      string   `json:"description"`
    Status           string   `json:"status"`
    Priority         string   `json:"priority"`
    RequesterEmail   string   `json:"requester_email"`
    SatisfactionScore string  `json:"satisfaction_score"`
    CreatedAt        string   `json:"created_at"`
    UpdatedAt        string   `json:"updated_at"`
}

func main() {
    r := gin.Default()
    rand.Seed(time.Now().UnixNano())
    
    // Mock authentication
    r.Use(func(c *gin.Context) {
        auth := c.GetHeader("Authorization")
        if auth == "" {
            c.JSON(401, gin.H{"error": "No authorization header"})
            c.Abort()
            return
        }
        c.Next()
    })
    
    // Mock tickets endpoint
    r.GET("/api/v2/tickets", func(c *gin.Context) {
        tickets := generateMockTickets(50)
        c.JSON(200, gin.H{
            "tickets": tickets,
            "count":   len(tickets),
        })
    })
    
    // Mock ticket metrics
    r.GET("/api/v2/tickets/:id/metrics", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "ticket_metric": gin.H{
                "id":                    rand.Intn(10000),
                "ticket_id":            c.Param("id"),
                "first_resolution_time": rand.Intn(480),
                "reply_time_in_minutes": rand.Intn(60),
                "satisfaction_score":    []string{"good", "bad", "neutral"}[rand.Intn(3)],
            },
        })
    })
    
    log.Println("Mock Zendesk API running on :3002")
    r.Run(":3002")
}

func generateMockTickets(count int) []Ticket {
    subjects := []string{
        "Cannot login to dashboard",
        "Feature request: Export functionality",
        "Billing question",
        "Performance issues",
        "Integration not working",
    }
    
    statuses := []string{"new", "open", "pending", "solved"}
    priorities := []string{"low", "normal", "high", "urgent"}
    satisfactionScores := []string{"good", "bad", "neutral", ""}
    
    tickets := make([]Ticket, count)
    for i := 0; i < count; i++ {
        createdAt := time.Now().AddDate(0, 0, -rand.Intn(90))
        tickets[i] = Ticket{
            Id:               1000 + i,
            Subject:          subjects[rand.Intn(len(subjects))],
            Description:      "Mock ticket description for testing purposes.",
            Status:           statuses[rand.Intn(len(statuses))],
            Priority:         priorities[rand.Intn(len(priorities))],
            RequesterEmail:   generateEmail(),
            SatisfactionScore: satisfactionScores[rand.Intn(len(satisfactionScores))],
            CreatedAt:        createdAt.Format(time.RFC3339),
            UpdatedAt:        createdAt.Add(time.Hour * time.Duration(rand.Intn(48))).Format(time.RFC3339),
        }
    }
    return tickets
}

func generateEmail() string {
    domains := []string{"acme.com", "globalretail.com", "techcorp.io", "enterprise.net"}
    names := []string{"john", "jane", "mike", "sarah", "david", "lisa"}
    return names[rand.Intn(len(names))] + "@" + domains[rand.Intn(len(domains))]
}
```
```markdown
### 3. Mock Product Analytics API
```
```go
// mock-services/analytics/main.go
package main

import (
    "log"
    "math/rand"
    "net/http"
    "time"
    "github.com/gin-gonic/gin"
)

type UsageMetric struct {
    CustomerId   string    `json:"customer_id"`
    Date         string    `json:"date"`
    DailyActive  int       `json:"daily_active_users"`
    SessionCount int       `json:"session_count"`
    FeatureUsage map[string]int `json:"feature_usage"`
    LastActive   time.Time `json:"last_active"`
}

func main() {
    r := gin.Default()
    rand.Seed(time.Now().UnixNano())
    
    // Mock usage endpoint
    r.GET("/api/v1/usage/:customerId", func(c *gin.Context) {
        customerId := c.Param("customerId")
        days := 30
        
        metrics := make([]UsageMetric, days)
        for i := 0; i < days; i++ {
            date := time.Now().AddDate(0, 0, -i)
            metrics[i] = UsageMetric{
                CustomerId:   customerId,
                Date:         date.Format("2006-01-02"),
                DailyActive:  rand.Intn(100) + 20,
                SessionCount: rand.Intn(500) + 100,
                FeatureUsage: map[string]int{
                    "dashboard":   rand.Intn(1000),
                    "reports":     rand.Intn(500),
                    "api_calls":   rand.Intn(2000),
                    "exports":     rand.Intn(100),
                },
                LastActive: date,
            }
        }
        
        c.JSON(200, gin.H{
            "customer_id": customerId,
            "metrics":     metrics,
            "period":      "last_30_days",
        })
    })
    
    // Mock feature adoption endpoint
    r.GET("/api/v1/adoption/:customerId", func(c *gin.Context) {
        features := []string{"dashboard", "reports", "api", "webhooks", "integrations", "analytics"}
        adoption := make(map[string]float64)
        
        for _, feature := range features {
            adoption[feature] = rand.Float64() * 100
        }
        
        c.JSON(200, gin.H{
            "customer_id": c.Param("customerId"),
            "adoption_rates": adoption,
            "overall_adoption": rand.Float64() * 100,
        })
    })
    
    log.Println("Mock Analytics API running on :3003")
    r.Run(":3003")
}
```
```markdown
### Docker Compose Addition for Mock Services
```
```yaml
# Add to docker-compose.yml
  mock-salesforce:
    build: ./mock-services/salesforce
    ports:
      - "3001:3001"
    networks:
      - cx-network

  mock-zendesk:
    build: ./mock-services/zendesk
    ports:
      - "3002:3002"
    networks:
      - cx-network

  mock-analytics:
    build: ./mock-services/analytics
    ports:
      - "3003:3003"
    networks:
      - cx-network
```
```markdown
### Usage in Development
```
```go
// Example: Fetching mock data in your service layer
func (s *CustomerService) EnrichCustomerData(customerId string) error {
    // Fetch from mock Salesforce
    sfResp, err := http.Get("http://localhost:3001/services/data/v58.0/sobjects/Account")
    
    // Fetch from mock Zendesk
    zdResp, err := http.Get("http://localhost:3002/api/v2/tickets")
    
    // Fetch from mock Analytics
    analyticsResp, err := http.Get(fmt.Sprintf("http://localhost:3003/api/v1/usage/%s", customerId))
    
    // Process and store in your database
}
```
```markdown
### Testing Integration Patterns

Authentication Flow: Mock services demonstrate OAuth patterns
Rate Limiting: Add rate limiting to mock services to test handling
Error Scenarios: Mock services can return errors randomly
Latency Simulation: Add delays to test timeout handling
Data Consistency: Test how system handles conflicting data

### Environment Variables for Mock Services
```
```env
# Mock service URLs (add to backend .env)
SALESFORCE_API_URL=http://localhost:3001
ZENDESK_API_URL=http://localhost:3002
ANALYTICS_API_URL=http://localhost:3003

# Mock API tokens
SALESFORCE_TOKEN=mock-sf-token-12345
ZENDESK_TOKEN=mock-zd-token-67890
ANALYTICS_API_KEY=mock-analytics-key
```
```markdown

### Benefits of Mock Services

No External Dependencies: Can develop without real API access
Predictable Data: Consistent test scenarios
Cost-Free Development: No API usage charges
Fast Iteration: Modify mock responses instantly
Error Testing: Easily simulate error conditions
Demo Ready: Perfect for showing integration capabilities