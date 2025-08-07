# CX Command Center - Phase 1: MVP Foundation

## Project Overview
Building a Customer Experience Command Center that demonstrates understanding of enterprise SaaS architecture using open-source technologies. This MVP phase focuses on core functionality with manual data entry.

## Technical Stack
- **Backend**: Go with Gin framework
- **Database**: PostgreSQL (operational data) + Redis (caching)
- **Frontend**: React with TypeScript
- **Infrastructure**: Docker Compose for local development
- **API**: RESTful with JWT authentication

## Core Features
1. Customer Management (CRUD operations)
2. Basic Health Score Calculation
3. User Authentication & Authorization
4. Simple Dashboard with Key Metrics
5. Activity Timeline per Customer
6. Manual Data Entry Forms

## Data Models

### Customer
```sql
CREATE TABLE customers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    company_size VARCHAR(50), -- 'small', 'medium', 'enterprise'
    industry VARCHAR(100),
    mrr DECIMAL(10, 2), -- Monthly Recurring Revenue
    contract_start_date DATE,
    contract_end_date DATE,
    assigned_csm_id UUID,
    health_score INTEGER DEFAULT 50,
    risk_level VARCHAR(20) DEFAULT 'medium', -- 'low', 'medium', 'high'
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE interactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id UUID REFERENCES customers(id),
    type VARCHAR(50), -- 'email', 'call', 'meeting', 'support_ticket'
    channel VARCHAR(50), -- 'email', 'phone', 'in_person', 'video'
    summary TEXT,
    sentiment VARCHAR(20), -- 'positive', 'neutral', 'negative'
    created_by UUID,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE health_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id UUID REFERENCES customers(id),
    metric_name VARCHAR(100), -- 'product_usage', 'support_tickets', 'nps_score'
    metric_value DECIMAL(10, 2),
    recorded_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255),
    role VARCHAR(50) DEFAULT 'csm', -- 'csm', 'manager', 'admin'
    created_at TIMESTAMP DEFAULT NOW()
);
```
```markdown
### API Endpoints
### Authentication

POST /api/auth/register - Register new user
POST /api/auth/login - Login user
POST /api/auth/refresh - Refresh JWT token

### Customers

GET /api/customers - List all customers (paginated)
GET /api/customers/:id - Get customer details
POST /api/customers - Create new customer
PUT /api/customers/:id - Update customer
DELETE /api/customers/:id - Delete customer

### Interactions

GET /api/customers/:id/interactions - Get customer interactions
POST /api/customers/:id/interactions - Log new interaction

### Health Metrics

GET /api/customers/:id/health - Get health score details
POST /api/customers/:id/metrics - Add health metric

### Dashboard

GET /api/dashboard/summary - Overall metrics
GET /api/dashboard/at-risk - At-risk customers

cx-command-center/
├── docker-compose.yml
├── Makefile
├── README.md
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── handlers/
│   │   ├── middleware/
│   │   ├── models/
│   │   ├── repository/
│   │   └── services/
│   ├── migrations/
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── services/
│   │   ├── hooks/
│   │   ├── utils/
│   │   └── types/
│   ├── package.json
│   └── tsconfig.json
└── scripts/
    ├── seed-data.sql
    └── init-db.sh

### Development Setup Commands
```
```bash
# Start all services
docker-compose up -d

# Run database migrations
make migrate-up

# Seed sample data
make seed-data

# Start backend (development)
cd backend && go run cmd/api/main.go

# Start frontend (development)
cd frontend && npm start

# Run tests
make test
```
```env
# Backend (.env)
DATABASE_URL=postgres://admin:secret@localhost:5432/cxcommand?sslmode=disable
REDIS_URL=redis://localhost:6379
JWT_SECRET=your-secret-key-here
PORT=8080

# Frontend (.env)
REACT_APP_API_URL=http://localhost:8080
```
```markdown

### Sample Seed Data
Include 20 customers with varying health scores, 100+ interactions, and metrics showing different patterns (healthy, at-risk, churning).

### Success Criteria

 User can register and login
 CRUD operations for customers work
 Health score is calculated based on metrics
 Dashboard shows key metrics
 Activity timeline displays interactions
 Redis caching improves performance
 Docker Compose setup works smoothly