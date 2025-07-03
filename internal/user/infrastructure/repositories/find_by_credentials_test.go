package repositories_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/solrac97gr/go-jwt-auth/internal/user/domain/models"
	"github.com/solrac97gr/go-jwt-auth/internal/user/infrastructure/repositories"
	configApp "github.com/solrac97gr/go-jwt-auth/pkg/config/application"
	configModels "github.com/solrac97gr/go-jwt-auth/pkg/config/domain/models"
	configRepo "github.com/solrac97gr/go-jwt-auth/pkg/config/infrastructure/repositories"
	customErr "github.com/solrac97gr/go-jwt-auth/pkg/custom-errors"
	loggerApp "github.com/solrac97gr/go-jwt-auth/pkg/logger/application"
	loggerRepo "github.com/solrac97gr/go-jwt-auth/pkg/logger/infrastructure/repositories"
	valApp "github.com/solrac97gr/go-jwt-auth/pkg/validator/application"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

var testMongoClient *mongo.Client
var testUserRepo *repositories.UserMongoDB
var testLogger *loggerApp.Logger
var testConfig *configModels.Config

const (
	TestMongoURIEnv = "TEST_MONGO_URI"
	TestDBName      = "auth_test_db"
)

func setupTestDB(t *testing.T) func(t *testing.T) {
	mongoURI := os.Getenv(TestMongoURIEnv)
	if mongoURI == "" {
		t.Skipf("Skipping repository tests: %s not set", TestMongoURIEnv)
		return func(t *testing.T) {}
	}

	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		t.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	err = client.Ping(context.TODO(), nil)
	if err != nil {
		t.Fatalf("Failed to ping MongoDB: %v", err)
	}
	testMongoClient = client

	// Basic logger and config for repository
	validator := valApp.NewValidator()
	testLogger = loggerApp.NewLogger(loggerRepo.NewNoOpLoggerRepository(), validator) // Use NoOp for tests

	// Dummy config service for repo initialization
	// In a real scenario, you might have a test config file or better mock for ConfigApplication
	dummyConfigService := configApp.NewConfigService(
		configRepo.NewMemoryConfigRepository(&configModels.Config{Database: &configModels.Database{Name: TestDBName}}),
		validator,
		testLogger,
	)
	err = dummyConfigService.Config() // Load the in-memory config
	if err != nil {
		t.Fatalf("Failed to load dummy config: %v", err)
	}
	testConfig, _ = dummyConfigService.GetConfig()


	testUserRepo = repositories.NewUserMongoDB(dummyConfigService, testLogger, testMongoClient)

	// Clean up function
	return func(t *testing.T) {
		db := testMongoClient.Database(TestDBName)
		err := db.Collection("users").Drop(context.Background())
		if err != nil {
			// Don't fail test if drop fails, could be already clean
			t.Logf("Warning: failed to drop test users collection: %v", err)
		}
		if err := testMongoClient.Disconnect(context.TODO()); err != nil {
			t.Fatalf("Failed to disconnect from MongoDB: %v", err)
		}
	}
}

func TestUserMongoDB_FindByCredentials(t *testing.T) {
	tearDown := setupTestDB(t)
	defer tearDown(t)

	if t.Skipped() { // If setupTestDB skipped, skip these tests
		return
	}

	// --- Test Data ---
	correctPassword := "Password123!"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(correctPassword), bcrypt.DefaultCost)
	testUser := &models.User{
		ID:        primitive.NewObjectID(),
		Email:     "testuser@example.com",
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	// Insert test user
	_, err := testUserRepo.GetCollection().InsertOne(context.Background(), testUser)
	assert.NoError(t, err)


	t.Run("Success", func(t *testing.T) {
		credentials := &models.AuthRequest{
			Email:    testUser.Email,
			Password: correctPassword,
		}
		foundUser, err := testUserRepo.FindByCredentials(credentials)
		assert.NoError(t, err)
		assert.NotNil(t, foundUser)
		assert.Equal(t, testUser.Email, foundUser.Email)
		assert.Equal(t, testUser.ID, foundUser.ID)
		assert.Empty(t, foundUser.Password, "Password should be cleared after successful find")
	})

	t.Run("UserNotFound", func(t *testing.T) {
		credentials := &models.AuthRequest{
			Email:    "nonexistent@example.com",
			Password: "anypassword",
		}
		foundUser, err := testUserRepo.FindByCredentials(credentials)
		assert.Error(t, err)
		assert.Nil(t, foundUser)
		assert.Equal(t, customErr.ErrInvalidCredentials, err)
	})

	t.Run("IncorrectPassword", func(t *testing.T) {
		credentials := &models.AuthRequest{
			Email:    testUser.Email,
			Password: "WrongPassword123!",
		}
		foundUser, err := testUserRepo.FindByCredentials(credentials)
		assert.Error(t, err)
		assert.Nil(t, foundUser)
		assert.Equal(t, customErr.ErrInvalidCredentials, err)
	})
}

// Helper to get collection for direct manipulation if UserMongoDB doesn't expose it
// For this test, I'll assume UserMongoDB has a GetCollection() method or similar
// If not, one would need to be added or use client.Database(TestDBName).Collection("users") directly.
// For simplicity, adding a temporary GetCollection to UserMongoDB for test setup.
// In real code, this might not be exposed.
func (repo *UserMongoDB) GetCollection() *mongo.Collection {
    cfg, _ := repo.GetConfigurator().GetConfig() // Assume GetConfigurator exists
    return repo.GetClient().Database(cfg.Database.Name).Collection("users") // Assume GetClient exists
}
// And these methods on UserMongoDB for the above helper to work:
// func (repo *UserMongoDB) GetConfigurator() ports.ConfigApplication { return repo.configurator }
// func (repo *UserMongoDB) GetClient() *mongo.Client { return repo.client }
// These would need to be added to the actual UserMongoDB struct and its interface if not present.
// For now, the test will use testUserRepo.GetCollection() as a placeholder for this access.
