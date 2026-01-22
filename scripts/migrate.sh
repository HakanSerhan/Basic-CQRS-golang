#!/bin/bash

# Database migration script
set -e

DIRECTION=${1:-up}
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-ecommerce}
DB_PASSWORD=${DB_PASSWORD:-ecommerce_secret}

SERVICES=("user-service" "product-service" "inventory-service" "cart-service" "order-service" "payment-service" "shipping-service" "notification-service")

echo "Running migrations ($DIRECTION)..."

for service in "${SERVICES[@]}"; do
    if [ -d "services/$service/migrations" ]; then
        echo "Migrating $service..."
        
        # Extract database name from service name
        DB_NAME=$(echo "$service" | tr '-' '_')
        
        # Run migrations using golang-migrate
        migrate -path "services/$service/migrations" \
                -database "postgres://$DB_USER:$DB_PASSWORD@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=disable" \
                "$DIRECTION"
        
        echo "$service migrations completed."
    fi
done

echo "All migrations completed successfully!"


