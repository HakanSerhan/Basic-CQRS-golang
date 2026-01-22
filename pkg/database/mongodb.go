package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	"github.com/ecommerce-cqrs/pkg/config"
	"github.com/ecommerce-cqrs/pkg/logger"
)

// MongoDB wraps mongo.Client with additional functionality
type MongoDB struct {
	client   *mongo.Client
	database *mongo.Database
	logger   *logger.Logger
}

// NewMongoDB creates a new MongoDB connection
func NewMongoDB(ctx context.Context, cfg config.MongoDBConfig, log *logger.Logger) (*MongoDB, error) {
	clientOptions := options.Client().
		ApplyURI(cfg.URI).
		SetMaxPoolSize(cfg.MaxPoolSize).
		SetMinPoolSize(cfg.MinPoolSize).
		SetConnectTimeout(cfg.ConnectTimeout).
		SetServerSelectionTimeout(10 * time.Second)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	// Ping the database
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping mongodb: %w", err)
	}

	database := client.Database(cfg.Database)

	log.Info().
		Str("database", cfg.Database).
		Msg("Connected to MongoDB")

	return &MongoDB{
		client:   client,
		database: database,
		logger:   log,
	}, nil
}

// Client returns the underlying mongo client
func (db *MongoDB) Client() *mongo.Client {
	return db.client
}

// Database returns the database instance
func (db *MongoDB) Database() *mongo.Database {
	return db.database
}

// Collection returns a collection by name
func (db *MongoDB) Collection(name string) *mongo.Collection {
	return db.database.Collection(name)
}

// Close closes the MongoDB connection
func (db *MongoDB) Close(ctx context.Context) error {
	db.logger.Info().Msg("Closing MongoDB connection")
	return db.client.Disconnect(ctx)
}

// Ping checks database connectivity
func (db *MongoDB) Ping(ctx context.Context) error {
	return db.client.Ping(ctx, readpref.Primary())
}

// HealthCheck performs a health check
func (db *MongoDB) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return db.Ping(ctx)
}

// WithTransaction executes a function within a transaction
func (db *MongoDB) WithTransaction(ctx context.Context, fn func(sessCtx mongo.SessionContext) error) error {
	session, err := db.client.StartSession()
	if err != nil {
		return fmt.Errorf("failed to start session: %w", err)
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		return nil, fn(sessCtx)
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	return nil
}

// CreateIndexes creates indexes for a collection
func (db *MongoDB) CreateIndexes(ctx context.Context, collection string, indexes []mongo.IndexModel) error {
	coll := db.Collection(collection)
	_, err := coll.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}
	return nil
}

// InsertOne inserts a single document
func (db *MongoDB) InsertOne(ctx context.Context, collection string, document interface{}) (*mongo.InsertOneResult, error) {
	return db.Collection(collection).InsertOne(ctx, document)
}

// InsertMany inserts multiple documents
func (db *MongoDB) InsertMany(ctx context.Context, collection string, documents []interface{}) (*mongo.InsertManyResult, error) {
	return db.Collection(collection).InsertMany(ctx, documents)
}

// FindOne finds a single document
func (db *MongoDB) FindOne(ctx context.Context, collection string, filter interface{}) *mongo.SingleResult {
	return db.Collection(collection).FindOne(ctx, filter)
}

// Find finds multiple documents
func (db *MongoDB) Find(ctx context.Context, collection string, filter interface{}, opts ...*options.FindOptions) (*mongo.Cursor, error) {
	return db.Collection(collection).Find(ctx, filter, opts...)
}

// UpdateOne updates a single document
func (db *MongoDB) UpdateOne(ctx context.Context, collection string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	return db.Collection(collection).UpdateOne(ctx, filter, update)
}

// UpdateMany updates multiple documents
func (db *MongoDB) UpdateMany(ctx context.Context, collection string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	return db.Collection(collection).UpdateMany(ctx, filter, update)
}

// DeleteOne deletes a single document
func (db *MongoDB) DeleteOne(ctx context.Context, collection string, filter interface{}) (*mongo.DeleteResult, error) {
	return db.Collection(collection).DeleteOne(ctx, filter)
}

// DeleteMany deletes multiple documents
func (db *MongoDB) DeleteMany(ctx context.Context, collection string, filter interface{}) (*mongo.DeleteResult, error) {
	return db.Collection(collection).DeleteMany(ctx, filter)
}

// CountDocuments counts documents matching filter
func (db *MongoDB) CountDocuments(ctx context.Context, collection string, filter interface{}) (int64, error) {
	return db.Collection(collection).CountDocuments(ctx, filter)
}

// Aggregate performs an aggregation
func (db *MongoDB) Aggregate(ctx context.Context, collection string, pipeline interface{}) (*mongo.Cursor, error) {
	return db.Collection(collection).Aggregate(ctx, pipeline)
}


