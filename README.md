# AI Vacation Planner

A powerful backend service built with Go and LangChain that provides intelligent vacation planning capabilities using AI.

## 🚀 Features

- **AI-Powered Recommendations**: Leverages LangChain to provide personalized vacation suggestions
- **Destination Analysis**: Intelligent analysis of travel destinations based on preferences
- **Itinerary Generation**: Automated creation of detailed travel itineraries
- **Weather Integration**: Real-time weather data for optimal travel planning
- **Budget Planning**: Smart budget estimation and cost optimization
- **RESTful API**: Clean and well-documented REST API endpoints
- **Scalable Architecture**: Microservices-ready with Docker and Kubernetes support

## 🏗️ Architecture

```
├── api/                    # API documentation and OpenAPI specs
├── cmd/                    # Application entry points
│   └── api/               # Main API server
├── internal/              # Private application code
│   ├── handlers/          # HTTP request handlers
│   ├── middleware/        # HTTP middleware
│   ├── models/           # Data models and DTOs
│   ├── repository/       # Data access layer
│   └── services/         # Business logic and AI services
├── pkg/                   # Public packages
│   ├── config/           # Configuration management
│   ├── database/         # Database connections
│   └── utils/            # Utility functions
├── deployments/          # Deployment configurations
│   ├── docker/           # Docker configurations
│   └── kubernetes/       # K8s manifests
├── scripts/              # Build and deployment scripts
└── tests/                # Test suites
    ├── integration/      # Integration tests
    └── unit/             # Unit tests
```

## 🛠️ Tech Stack

- **Language**: Go 1.21+
- **AI Framework**: LangChain
- **Web Framework**: Gin/Echo (TBD)
- **Database**: PostgreSQL
- **Cache**: Redis
- **Message Queue**: RabbitMQ/Kafka
- **Containerization**: Docker
- **Orchestration**: Kubernetes
- **Monitoring**: Prometheus + Grafana
- **Documentation**: OpenAPI/Swagger

## 📋 Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- PostgreSQL 14+
- Redis 6+
- Git

## 🚀 Quick Start

### 1. Clone the Repository

```bash
git clone <repository-url>
cd go-vacation-planner
```

### 2. Environment Setup

Create a `.env` file in the root directory:

```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=vacation_planner
DB_USER=postgres
DB_PASSWORD=your_password

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# API
API_PORT=8080
API_HOST=localhost

# LangChain
OPENAI_API_KEY=your_openai_api_key
LANGCHAIN_API_KEY=your_langchain_api_key

# External APIs
WEATHER_API_KEY=your_weather_api_key
```

### 3. Start Dependencies

```bash
# Using Docker Compose
docker-compose up -d postgres redis

# Or start manually
docker run -d --name postgres -p 5432:5432 -e POSTGRES_PASSWORD=your_password postgres:14
docker run -d --name redis -p 6379:6379 redis:6-alpine
```

### 4. Install Dependencies

```bash
go mod download
```

### 5. Run Database Migrations

```bash
go run scripts/migrate.go up
```

### 6. Start the Application

```bash
# Development mode
go run cmd/api/main.go

# Or with hot reload
air
```

## 📚 API Documentation

Once the server is running, you can access:

- **API Documentation**: http://localhost:8080/docs
- **Health Check**: http://localhost:8080/health
- **Metrics**: http://localhost:8080/metrics

### Key Endpoints

```
POST   /api/v1/vacations/plan          # Create vacation plan
GET    /api/v1/vacations/{id}          # Get vacation details
PUT    /api/v1/vacations/{id}          # Update vacation plan
DELETE /api/v1/vacations/{id}          # Delete vacation plan
GET    /api/v1/destinations/search     # Search destinations
GET    /api/v1/weather/{location}      # Get weather info
```

## 🧪 Testing

```bash
# Run unit tests
go test ./...

# Run integration tests
go test ./tests/integration/...

# Run with coverage
go test -cover ./...

# Run specific test
go test -run TestVacationPlanning ./internal/services/
```

## 🐳 Docker

### Build Image

```bash
docker build -t vacation-planner:latest .
```

### Run Container

```bash
docker run -p 8080:8080 --env-file .env vacation-planner:latest
```

### Docker Compose

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f api

# Stop services
docker-compose down
```

## ☸️ Kubernetes Deployment

```bash
# Apply configurations
kubectl apply -f deployments/kubernetes/

# Check deployment status
kubectl get pods -l app=vacation-planner

# View logs
kubectl logs -l app=vacation-planner
```

## 🔧 Configuration

The application supports configuration through:

1. Environment variables
2. Configuration files (`config.yaml`)
3. Command-line flags

### Key Configuration Options

```yaml
server:
  port: 8080
  host: "0.0.0.0"
  read_timeout: "30s"
  write_timeout: "30s"

database:
  host: "localhost"
  port: 5432
  name: "vacation_planner"
  ssl_mode: "disable"

ai:
  openai_api_key: "${OPENAI_API_KEY}"
  model: "gpt-3.5-turbo"
  max_tokens: 2000
  temperature: 0.7

cache:
  redis_url: "redis://localhost:6379"
  ttl: "1h"
```

## 📊 Monitoring

The application includes built-in monitoring with:

- Health check endpoints
- Prometheus metrics
- Structured logging
- Request tracing

Access monitoring at:
- Health: `/health`
- Metrics: `/metrics`
- Logs: Check application logs

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines

- Follow Go best practices and conventions
- Write tests for new features
- Update documentation as needed
- Use conventional commits for commit messages

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

If you have any questions or need help:

- Create an issue on GitHub
- Check the documentation in `/api/docs`
- Review the API specifications in `/api/openapi`

## 🗺️ Roadmap

- [ ] User authentication and authorization
- [ ] Advanced AI model integration
- [ ] Real-time notifications
- [ ] Mobile app support
- [ ] Social features and sharing
- [ ] Multi-language support
- [ ] Advanced analytics and insights

---

**Happy Planning! 🏖️✈️**
