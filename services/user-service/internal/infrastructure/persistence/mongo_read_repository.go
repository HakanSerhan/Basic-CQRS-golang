package persistence

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/ecommerce-cqrs/pkg/cqrs"
	"github.com/ecommerce-cqrs/pkg/database"
	"github.com/ecommerce-cqrs/pkg/logger"
	"github.com/ecommerce-cqrs/services/user-service/internal/domain"
)

const usersCollection = "users"

// MongoUserReadRepository implements UserReadRepository using MongoDB
type MongoUserReadRepository struct {
	db     *database.MongoDB
	logger *logger.Logger
}

// NewMongoUserReadRepository creates a new MongoUserReadRepository
func NewMongoUserReadRepository(db *database.MongoDB, log *logger.Logger) *MongoUserReadRepository {
	return &MongoUserReadRepository{
		db:     db,
		logger: log,
	}
}

// InitIndexes creates necessary indexes
func (r *MongoUserReadRepository) InitIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "user_id", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{
				{Key: "first_name", Value: "text"},
				{Key: "last_name", Value: "text"},
				{Key: "email", Value: "text"},
			},
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "roles", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "created_at", Value: -1}},
		},
	}

	return r.db.CreateIndexes(ctx, usersCollection, indexes)
}

// GetByID gets a user read model by ID
func (r *MongoUserReadRepository) GetByID(ctx context.Context, id string) (*domain.UserReadModel, error) {
	var user domain.UserReadModel
	
	err := r.db.FindOne(ctx, usersCollection, bson.M{"user_id": id}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

// GetByEmail gets a user read model by email
func (r *MongoUserReadRepository) GetByEmail(ctx context.Context, email string) (*domain.UserReadModel, error) {
	var user domain.UserReadModel
	
	err := r.db.FindOne(ctx, usersCollection, bson.M{"email": email}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

// List lists users with pagination
func (r *MongoUserReadRepository) List(ctx context.Context, pagination cqrs.Pagination, filters domain.UserFilters) (*cqrs.PaginatedResult[domain.UserReadModel], error) {
	filter := r.buildFilter(filters)

	// Count total
	total, err := r.db.CountDocuments(ctx, usersCollection, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	// Build sort
	sortField := pagination.GetSortBy()
	if sortField == "" {
		sortField = "created_at"
	}
	sortOrder := -1
	if pagination.GetSortOrder() == "asc" {
		sortOrder = 1
	}

	opts := options.Find().
		SetSkip(int64(pagination.Offset())).
		SetLimit(int64(pagination.Limit())).
		SetSort(bson.D{{Key: sortField, Value: sortOrder}})

	cursor, err := r.db.Find(ctx, usersCollection, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find users: %w", err)
	}
	defer cursor.Close(ctx)

	var users []domain.UserReadModel
	if err := cursor.All(ctx, &users); err != nil {
		return nil, fmt.Errorf("failed to decode users: %w", err)
	}

	return cqrs.NewPaginatedResult(users, total, pagination.GetPage(), pagination.GetPageSize()), nil
}

// Search searches users
func (r *MongoUserReadRepository) Search(ctx context.Context, query string, pagination cqrs.Pagination) (*cqrs.PaginatedResult[domain.UserReadModel], error) {
	filter := bson.M{
		"$text": bson.M{
			"$search": query,
		},
	}

	// Count total
	total, err := r.db.CountDocuments(ctx, usersCollection, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	opts := options.Find().
		SetSkip(int64(pagination.Offset())).
		SetLimit(int64(pagination.Limit())).
		SetProjection(bson.M{"score": bson.M{"$meta": "textScore"}}).
		SetSort(bson.M{"score": bson.M{"$meta": "textScore"}})

	cursor, err := r.db.Find(ctx, usersCollection, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to search users: %w", err)
	}
	defer cursor.Close(ctx)

	var users []domain.UserReadModel
	if err := cursor.All(ctx, &users); err != nil {
		return nil, fmt.Errorf("failed to decode users: %w", err)
	}

	return cqrs.NewPaginatedResult(users, total, pagination.GetPage(), pagination.GetPageSize()), nil
}

// Save saves a user read model
func (r *MongoUserReadRepository) Save(ctx context.Context, user *domain.UserReadModel) error {
	opts := options.Update().SetUpsert(true)
	
	_, err := r.db.Collection(usersCollection).UpdateOne(
		ctx,
		bson.M{"user_id": user.UserID},
		bson.M{"$set": user},
		opts,
	)

	if err != nil {
		return fmt.Errorf("failed to save user: %w", err)
	}

	return nil
}

// Update updates a user read model
func (r *MongoUserReadRepository) Update(ctx context.Context, userID string, updates map[string]interface{}) error {
	_, err := r.db.UpdateOne(ctx, usersCollection, bson.M{"user_id": userID}, bson.M{"$set": updates})
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

// Delete deletes a user read model
func (r *MongoUserReadRepository) Delete(ctx context.Context, userID string) error {
	_, err := r.db.DeleteOne(ctx, usersCollection, bson.M{"user_id": userID})
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// buildFilter builds MongoDB filter from UserFilters
func (r *MongoUserReadRepository) buildFilter(filters domain.UserFilters) bson.M {
	filter := bson.M{}

	if filters.Status != "" {
		filter["status"] = filters.Status
	}

	if len(filters.Roles) > 0 {
		filter["roles"] = bson.M{"$in": filters.Roles}
	}

	if filters.FromDate != "" || filters.ToDate != "" {
		dateFilter := bson.M{}
		if filters.FromDate != "" {
			if t, err := time.Parse(time.RFC3339, filters.FromDate); err == nil {
				dateFilter["$gte"] = t
			}
		}
		if filters.ToDate != "" {
			if t, err := time.Parse(time.RFC3339, filters.ToDate); err == nil {
				dateFilter["$lte"] = t
			}
		}
		if len(dateFilter) > 0 {
			filter["created_at"] = dateFilter
		}
	}

	return filter
}


