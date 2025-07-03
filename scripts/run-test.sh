#!/bin/bash

echo "Tidying dependencies..."
go mod tidy

echo "Running tests..."
# The user or CI server must set TEST_MONGO_URI for repository tests to run.
# Example for local development: export TEST_MONGO_URI="mongodb://localhost:27017"
if [ -z "$TEST_MONGO_URI" ]; then
    echo "---------------------------------------------------------------------------------"
    echo "WARN: TEST_MONGO_URI environment variable is not set."
    echo "Repository tests that require a live MongoDB connection will be skipped."
    echo "To run them, set TEST_MONGO_URI (e.g., export TEST_MONGO_URI=\"mongodb://localhost:27017\")"
    echo "---------------------------------------------------------------------------------"
fi

# Run tests with verbose output and race detector.
# Coverage is handled by generate-coverage-report.sh
go test -v -race ./...