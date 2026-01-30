#!/bin/bash

# Test Authentication Flow Script
BASE_URL="http://localhost:8080"

echo "🔐 Testing Authentication Flow"
echo "=============================="

# 1. Register a new user
echo "1. Registering new user..."
REGISTER_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "password123"}')

echo "Register Response:"
echo "$REGISTER_RESPONSE" | jq '.'
echo ""

# 2. Try to login without verification (should fail)
echo "2. Trying to login without verification (should fail)..."
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "password123"}')

echo "Login Response:"
echo "$LOGIN_RESPONSE" | jq '.'
echo ""

# Extract OTP from register response (for testing)
OTP="123456" # You'll need to check email for actual OTP

# 3. Verify email with OTP
echo "3. Verifying email with OTP..."
VERIFY_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/verify" \
  -H "Content-Type: application/json" \
  -d "{\"email\": \"test@example.com\", \"otp\": \"$OTP\"}")

echo "Verify Response:"
echo "$VERIFY_RESPONSE" | jq '.'
echo ""

# 4. Extract token from verify response
TOKEN=$(echo "$VERIFY_RESPONSE" | jq -r '.data.accessToken // empty')

if [ -n "$TOKEN" ] && [ "$TOKEN" != "null" ]; then
    echo "✅ Got token: $TOKEN"
    echo ""
    
    # 5. Test debug endpoint with token
    echo "4. Testing debug endpoint with token..."
    DEBUG_RESPONSE=$(curl -s -X GET "$BASE_URL/debug/token" \
      -H "Authorization: Bearer $TOKEN")
    
    echo "Debug Response:"
    echo "$DEBUG_RESPONSE" | jq '.'
    echo ""
    
    # 6. Test creating a note
    echo "5. Testing create note with token..."
    NOTE_RESPONSE=$(curl -s -X POST "$BASE_URL/notes/create" \
      -H "Content-Type: application/json" \
      -H "Authorization: Bearer $TOKEN" \
      -d '{"title": "Test Note", "content": "This is a test note"}')
    
    echo "Create Note Response:"
    echo "$NOTE_RESPONSE" | jq '.'
    echo ""
    
    # 7. Test getting all notes (public)
    echo "6. Testing get all notes (public)..."
    NOTES_RESPONSE=$(curl -s -X GET "$BASE_URL/notes")
    
    echo "Get Notes Response:"
    echo "$NOTES_RESPONSE" | jq '.'
    
else
    echo "❌ No token received. Check OTP verification."
fi

echo ""
echo "✅ Authentication test completed!"
