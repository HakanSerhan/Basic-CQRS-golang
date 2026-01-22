# E-Commerce CQRS Platform

A production-ready e-commerce platform built with **CQRS (Command Query Responsibility Segregation)** and **Event Sourcing** patterns using **Go**.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                         Client Applications                          │
│                    (Web App, Mobile App, Admin)                     │
└─────────────────────────────┬───────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────────┐
│                          API Gateway                                 │
│              (Authentication, Rate Limiting, Routing)               │
└─────────────────────────────┬───────────────────────────────────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
        ▼                     ▼                     ▼
┌───────────────┐   ┌───────────────┐   ┌───────────────┐
│ User Service  │   │Product Service│   │Order Service  │
│               │   │               │   │    (Saga)     │
└───────┬───────┘   └───────┬───────┘   └───────┬───────┘
        │                   │                   │
        └─────────────┬─────┴─────┬─────────────┘
                      │           │
              ┌───────▼───────┐   │
              │   RabbitMQ    │◄──┘
              │ (Event Bus)   │
              └───────┬───────┘
                      │
        ┌─────────────┼─────────────┐
        ▼             ▼             ▼
┌───────────┐  ┌───────────┐  ┌───────────┐
│PostgreSQL │  │  MongoDB  │  │   Redis   │
│(Write DB) │  │ (Read DB) │  │  (Cache)  │
└───────────┘  └───────────┘  └───────────┘
```

## Features

- **CQRS Pattern**: Separate read and write models for optimized performance
- **Event Sourcing**: Complete audit trail of all state changes
- **Saga Pattern**: Distributed transaction management for order processing
- **Microservices**: Independently deployable services
- **Event-Driven**: Asynchronous communication via RabbitMQ
- **Outbox Pattern**: Reliable event publishing

## Services

| Service | Port | Description |
|---------|------|-------------|
| API Gateway | 8080 | Request routing, auth, rate limiting |
| User Service | 8081 | Authentication, user management |
| Product Service | 8082 | Product catalog, categories |
| Inventory Service | 8083 | Stock management, reservations |
| Cart Service | 8084 | Shopping cart management |
| Order Service | 8085 | Order processing, saga orchestration |
| Payment Service | 8086 | Payment processing, refunds |
| Shipping Service | 8087 | Shipment tracking |
| Notification Service | 8088 | Email, SMS, push notifications |

## Tech Stack

- **Language**: Go 1.22
- **Web Framework**: Chi
- **Message Broker**: RabbitMQ
- **Databases**: PostgreSQL (write), MongoDB (read), Redis (cache)
- **Authentication**: JWT
- **Observability**: OpenTelemetry, Jaeger
- **Container**: Docker, Kubernetes

## Quick Start

### Prerequisites

- Go 1.22+
- Docker & Docker Compose
- Make

### Development Setup

```bash
# Clone the repository
git clone https://github.com/your-org/ecommerce-cqrs.git
cd ecommerce-cqrs

# Start infrastructure services
make docker-up

# Run a specific service
make run-user-service

# Run all tests
make test
```

### Docker Compose

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all services
docker-compose down
```

## Project Structure

```
ecommerce-cqrs/
├── pkg/                    # Shared packages
│   ├── cqrs/              # CQRS interfaces (Command, Query, Event)
│   ├── eventstore/        # Event store implementation
│   ├── messaging/         # RabbitMQ client
│   ├── database/          # Database connections
│   ├── middleware/        # HTTP middleware
│   └── errors/            # Error handling
├── services/
│   ├── user-service/      # User & Auth service
│   ├── product-service/   # Product catalog
│   ├── inventory-service/ # Stock management
│   ├── cart-service/      # Shopping cart
│   ├── order-service/     # Order management
│   ├── payment-service/   # Payments
│   ├── shipping-service/  # Shipping
│   └── notification-service/
├── api-gateway/           # API Gateway
├── deployments/           # Kubernetes manifests
└── docker-compose.yml
```

## API Endpoints

### Authentication
```
POST /api/v1/auth/register   - Register new user
POST /api/v1/auth/login      - User login
POST /api/v1/auth/refresh    - Refresh token
```

### Users
```
GET  /api/v1/users/me        - Get current user
PATCH /api/v1/users/me       - Update profile
POST /api/v1/users/me/addresses - Add address
```

### Products
```
GET  /api/v1/products        - List products
GET  /api/v1/products/:id    - Get product
POST /api/v1/products        - Create product (admin)
```

### Cart
```
GET  /api/v1/cart            - Get cart
POST /api/v1/cart/items      - Add to cart
DELETE /api/v1/cart/items/:id - Remove from cart
```

### Orders
```
POST /api/v1/orders          - Create order
GET  /api/v1/orders          - List orders
GET  /api/v1/orders/:id      - Get order
POST /api/v1/orders/:id/cancel - Cancel order
```

## Configuration

Environment variables:

```env
# Database
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=ecommerce
DATABASE_PASSWORD=secret

# MongoDB
MONGODB_URI=mongodb://localhost:27017

# RabbitMQ
RABBITMQ_URL=amqp://guest:guest@localhost:5672/

# JWT
JWT_SECRET=your-secret-key
JWT_ACCESS_TOKEN_TTL=15m
JWT_REFRESH_TOKEN_TTL=168h
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

MIT License - see [LICENSE](LICENSE) for details.


