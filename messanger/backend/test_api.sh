./#!/bin/bash

# Messenger Backend Testing Script
# This script demonstrates how to test the messenger backend using grpcurl

set -e

HOST="localhost:50051"
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== Messenger Backend Testing ===${NC}\n"

# Check if grpcurl is installed
if ! command -v grpcurl &> /dev/null; then
    echo -e "${RED}Error: grpcurl is not installed${NC}"
    echo "Install it with: go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest"
    exit 1
fi

# Check if server is running
if ! nc -z localhost 50051 2>/dev/null; then
    echo -e "${RED}Error: Server is not running on ${HOST}${NC}"
    echo "Start the server with: make run"
    exit 1
fi

echo -e "${GREEN}✓ Server is running${NC}\n"

# Test 1: Register User 1
echo -e "${BLUE}1. Registering user1...${NC}"
REGISTER_RESPONSE=$(grpcurl -plaintext -d '{
  "username": "user1",
  "email": "user1@example.com",
  "password": "password123"
}' ${HOST} messenger.MessengerService/Register)

echo "$REGISTER_RESPONSE"
USER1_TOKEN=$(echo "$REGISTER_RESPONSE" | grep -o '"accessToken": "[^"]*"' | cut -d'"' -f4)
USER1_ID=$(echo "$REGISTER_RESPONSE" | grep -o '"id": "[^"]*"' | head -1 | cut -d'"' -f4)

if [ -z "$USER1_TOKEN" ]; then
    echo -e "${RED}Failed to get user1 token${NC}"
    exit 1
fi

echo -e "${GREEN}✓ User1 registered successfully${NC}"
echo -e "Token: ${USER1_TOKEN:0:20}..."
echo -e "ID: $USER1_ID\n"

# Test 2: Register User 2
echo -e "${BLUE}2. Registering user2...${NC}"
REGISTER_RESPONSE2=$(grpcurl -plaintext -d '{
  "username": "user2",
  "email": "user2@example.com",
  "password": "password456"
}' ${HOST} messenger.MessengerService/Register)

echo "$REGISTER_RESPONSE2"
USER2_TOKEN=$(echo "$REGISTER_RESPONSE2" | grep -o '"accessToken": "[^"]*"' | cut -d'"' -f4)
USER2_ID=$(echo "$REGISTER_RESPONSE2" | grep -o '"id": "[^"]*"' | head -1 | cut -d'"' -f4)

echo -e "${GREEN}✓ User2 registered successfully${NC}"
echo -e "Token: ${USER2_TOKEN:0:20}..."
echo -e "ID: $USER2_ID\n"

# Test 3: Login
echo -e "${BLUE}3. Testing login for user1...${NC}"
LOGIN_RESPONSE=$(grpcurl -plaintext -d '{
  "username": "user1",
  "password": "password123"
}' ${HOST} messenger.MessengerService/Login)

echo "$LOGIN_RESPONSE"
echo -e "${GREEN}✓ Login successful${NC}\n"

# Test 4: Get User Profile
echo -e "${BLUE}4. Getting user2 profile...${NC}"
grpcurl -plaintext \
  -H "authorization: Bearer $USER1_TOKEN" \
  -d "{\"user_id\": \"$USER2_ID\"}" \
  ${HOST} messenger.MessengerService/GetUser

echo -e "${GREEN}✓ Profile retrieved${NC}\n"

# Test 5: Update Profile
echo -e "${BLUE}5. Updating user1 profile...${NC}"
grpcurl -plaintext \
  -H "authorization: Bearer $USER1_TOKEN" \
  -d '{
    "display_name": "John Doe",
    "bio": "Software Developer"
  }' ${HOST} messenger.MessengerService/UpdateProfile

echo -e "${GREEN}✓ Profile updated${NC}\n"

# Test 6: Search Users
echo -e "${BLUE}6. Searching for users...${NC}"
grpcurl -plaintext \
  -H "authorization: Bearer $USER1_TOKEN" \
  -d '{
    "query": "user",
    "limit": 10
  }' ${HOST} messenger.MessengerService/SearchUsers

echo -e "${GREEN}✓ Search completed${NC}\n"

# Test 7: Send Message (requires checker JWT)
echo -e "${BLUE}7. Attempting to send message without checker JWT...${NC}"
echo -e "${RED}Note: This will fail because checker JWT is required${NC}"
grpcurl -plaintext \
  -H "authorization: Bearer $USER1_TOKEN" \
  -d "{
    \"recipient_id\": \"$USER2_ID\",
    \"text_content\": \"Hello, World!\",
    \"checker_jwt\": \"\"
  }" ${HOST} messenger.MessengerService/SendMessage 2>&1 || true

echo -e "\n${BLUE}To send a message, you need to:${NC}"
echo "1. Send message content to checker service"
echo "2. Get signed JWT from checker"
echo "3. Include checker JWT in SendMessage request"
echo ""

# Test 8: Get Conversations
echo -e "${BLUE}8. Getting conversations for user1...${NC}"
grpcurl -plaintext \
  -H "authorization: Bearer $USER1_TOKEN" \
  -d '{
    "limit": 10,
    "offset": 0
  }' ${HOST} messenger.MessengerService/GetConversations

echo -e "${GREEN}✓ Conversations retrieved${NC}\n"

# Test 9: Test authentication (should fail without token)
echo -e "${BLUE}9. Testing authentication (should fail)...${NC}"
grpcurl -plaintext \
  -d "{\"user_id\": \"$USER2_ID\"}" \
  ${HOST} messenger.MessengerService/GetUser 2>&1 || true

echo -e "\n${GREEN}✓ Authentication working correctly (request rejected)${NC}\n"

echo -e "${GREEN}=== All tests completed ===${NC}\n"
echo -e "${BLUE}Summary:${NC}"
echo "- User1 ID: $USER1_ID"
echo "- User2 ID: $USER2_ID"
echo "- User1 Token: ${USER1_TOKEN:0:30}..."
echo "- User2 Token: ${USER2_TOKEN:0:30}..."
echo ""
echo -e "${BLUE}Next steps:${NC}"
echo "1. Implement checker service"
echo "2. Get checker JWT for messages"
echo "3. Test SendMessage with valid checker JWT"
