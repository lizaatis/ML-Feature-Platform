#!/bin/bash

# Test script for NovaTech ML Feature Platform API

API_URL="${API_URL:-http://localhost:8080}"

echo "Testing NovaTech ML Feature Platform API"
echo "API URL: $API_URL"
echo ""

# Test health endpoint
echo "1. Testing health endpoint..."
curl -s "$API_URL/api/v1/health" | jq .
echo ""

# Wait a bit for events to be processed
echo "2. Waiting 10 seconds for events to be generated and processed..."
sleep 10

# Test getting features for a few users
echo "3. Testing feature retrieval for sample users..."
for user_id in user_0001 user_0002 user_0003 user_0100 user_0500; do
    echo "Fetching features for $user_id..."
    curl -s "$API_URL/api/v1/features/user/$user_id" | jq .
    echo ""
done

echo "Test complete!"

