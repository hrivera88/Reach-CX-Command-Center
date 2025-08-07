# Reach - CX Command Center

A comprehensive Customer Experience Command Center built with Go, React, and PostgreSQL. This application provides real-time customer health scoring, interaction tracking, and analytics dashboards for customer success teams.

## Features

- **Real-time Customer Health Scoring** - Monitor customer health with dynamic scoring algorithms
- **Unified Customer View** - Aggregate data from Salesforce, Zendesk, and analytics platforms
- **Interactive Dashboards** - Responsive React frontend with real-time updates
- **REST API** - Comprehensive Go backend with JWT authentication
- **Mock Services** - Simulated external services for development and testing
- **Containerized Architecture** - Full Docker Compose setup for easy deployment

## Tech Stack

### Backend
- **Go** with Gin framework
- **PostgreSQL** for primary data storage
- **Redis** for caching and session management
- **JWT** authentication
- **Docker** containerization

### Frontend
- **React** with TypeScript
- **Material-UI** component library
- **Axios** for API communication
- **React Router** for navigation
- **Responsive design** with Reach branding

### Infrastructure
- **Docker Compose** for orchestration
- **PostgreSQL** database with migrations
- **Redis** for caching
- **Mock services** for external API simulation

## Quick Start

### Prerequisites
- Docker and Docker Compose
- Make (optional, for convenience commands)

### Setup

1. **Clone and navigate to the project:**
   ```bash
   git clone <repository-url>
   cd reach-cx-command-center
   ```

2. **Copy environment configuration:**
   ```bash
   cp .env.example .env
   ```

3. **Build and start all services:**
   ```bash
   make up
   # or
   docker-compose up -d
   ```

4. **Access the application:**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - Mock Salesforce: http://localhost:8081
   - Mock Zendesk: http://localhost:8082
   - Mock Analytics: http://localhost:8083

## Development

### Available Commands

```bash
make help          # Show all available commands
make build         # Build all Docker images
make up            # Start all services
make down          # Stop all services
make logs          # Show service logs
make clean         # Remove containers and volumes
make test          # Run all tests
make lint          # Run code linting
make seed          # Seed database with test data
```

### Running Services Individually

**Backend Development:**
```bash
make dev-backend
# or
cd backend && go run cmd/api/main.go
```

**Frontend Development:**
```bash
make dev-frontend
# or
cd frontend && npm start
```

### Database Management

```bash
make db-migrate    # Run database migrations
make db-reset      # Reset database and reseed
make seed          # Seed with test data
```

## API Documentation

### Authentication
All protected endpoints require a JWT token in the Authorization header:
```
Authorization: Bearer <your-jwt-token>
```

### Key Endpoints

- `POST /auth/login` - User authentication
- `GET /customers` - List customers with health scores
- `GET /customers/:id` - Get customer details
- `GET /dashboard/metrics` - Dashboard metrics
- `GET /health` - Service health check

## Architecture

### Services Architecture
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Frontend      │    │    Backend      │    │   PostgreSQL    │
│   (React)       │◄──►│     (Go)        │◄──►│   Database      │
│   Port: 3000    │    │   Port: 8080    │    │   Port: 5432    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                              │
                              ▼
                       ┌─────────────────┐
                       │     Redis       │
                       │   (Caching)     │
                       │   Port: 6379    │
                       └─────────────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
        ▼                     ▼                     ▼
┌───────────────┐    ┌───────────────┐    ┌───────────────┐
│ Mock Salesforce│    │ Mock Zendesk  │    │Mock Analytics │
│  Port: 8081   │    │  Port: 8082   │    │  Port: 8083   │
└───────────────┘    └───────────────┘    └───────────────┘
```

### Data Flow
1. **Frontend** sends API requests to **Backend**
2. **Backend** authenticates requests via JWT
3. **Backend** queries **PostgreSQL** for persistent data
4. **Backend** uses **Redis** for caching frequently accessed data
5. **Backend** fetches external data from **Mock Services**
6. **Backend** calculates customer health scores and returns aggregated data

## Brand Guidelines

### Colors
- Primary Blue: `#1e7cf8`
- Light Blue: `#65e2fc`
- Dark Blue: `#171776`
- Accent Blue: `#59c1fe`
- Light Accent: `#a1fef3`
- Neutral Gray: `#6c757e`
- Light Gray: `#adb7c1`
- Background: `#e5eef7`

### Typography
- Font Family: Lato Regular

## Testing

### Backend Tests
```bash
cd backend && go test ./...
```

### Frontend Tests
```bash
cd frontend && npm test
```

### Integration Tests
```bash
make test
```

## Performance Targets

- API Response Time: < 200ms
- Dashboard Load Time: < 2 seconds
- Health Score Calculation: < 5 seconds for 1000 customers
- Concurrent Users: 50+ without degradation

## Security Features

- JWT token authentication with expiration
- Password hashing with bcrypt
- SQL injection prevention with parameterized queries
- CORS configuration
- Input validation on all endpoints
- Environment variable configuration for secrets
- Rate limiting (planned for Phase 2)

## Contributing

1. Follow the existing code structure and conventions
2. Write tests for new features
3. Update documentation for API changes
4. Ensure Docker builds pass
5. Run linting before submitting changes

## License

This project is built for portfolio demonstration purposes.

---

**Reach CX Command Center** - Empowering customer success teams with real-time insights and comprehensive customer health monitoring.