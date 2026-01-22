#!/bin/bash

# Database seeding script
set -e

DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-ecommerce}
DB_PASSWORD=${DB_PASSWORD:-ecommerce_secret}
MONGO_HOST=${MONGO_HOST:-localhost}
MONGO_PORT=${MONGO_PORT:-27017}
MONGO_USER=${MONGO_USER:-ecommerce}
MONGO_PASSWORD=${MONGO_PASSWORD:-ecommerce_secret}

echo "Seeding databases..."

# Seed PostgreSQL
export PGPASSWORD=$DB_PASSWORD

echo "Seeding PostgreSQL..."
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d ecommerce_events << 'EOF'
-- Insert sample events for testing
INSERT INTO events (aggregate_id, aggregate_type, event_type, event_data, metadata, version) VALUES
    ('550e8400-e29b-41d4-a716-446655440001', 'User', 'UserRegistered', 
     '{"email": "test@example.com", "name": "Test User"}', 
     '{"correlation_id": "test-001"}', 1),
    ('550e8400-e29b-41d4-a716-446655440002', 'Product', 'ProductCreated', 
     '{"name": "Sample Product", "price": 99.99, "category": "Electronics"}', 
     '{"correlation_id": "test-002"}', 1)
ON CONFLICT DO NOTHING;
EOF

echo "Seeding MongoDB..."
mongosh "mongodb://$MONGO_USER:$MONGO_PASSWORD@$MONGO_HOST:$MONGO_PORT/ecommerce_read?authSource=admin" << 'EOF'
// Seed users collection
db.users.insertMany([
    {
        userId: "550e8400-e29b-41d4-a716-446655440001",
        email: "test@example.com",
        name: "Test User",
        createdAt: new Date(),
        updatedAt: new Date()
    }
], { ordered: false });

// Seed products collection
db.products.insertMany([
    {
        productId: "550e8400-e29b-41d4-a716-446655440002",
        name: "Sample Product",
        description: "A sample product for testing",
        price: NumberDecimal("99.99"),
        category: { id: "cat-001", name: "Electronics" },
        images: ["https://example.com/image1.jpg"],
        stockLevel: 100,
        rating: { average: 4.5, count: 10 },
        createdAt: new Date(),
        updatedAt: new Date()
    }
], { ordered: false });

// Create indexes
db.users.createIndex({ userId: 1 }, { unique: true });
db.users.createIndex({ email: 1 }, { unique: true });
db.products.createIndex({ productId: 1 }, { unique: true });
db.products.createIndex({ "category.id": 1 });
db.products.createIndex({ name: "text", description: "text" });

print("MongoDB seeding completed!");
EOF

echo "Database seeding completed successfully!"


