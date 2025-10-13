# Red5 Go Backend SDK

Red5 Go Backend SDK allows you to generate conference tokens for different user roles in your Red5 video conferencing application.

## Installation

```bash
go get github.com/red5pro/red5-bcs-go
```

## Features

- 🔐 Secure conference token generation with multiple user role support

## Quick Start

```go
package main

import (
	"fmt"
	"log"

	"github.com/red5pro/red5-bcs-go"
)

func main() {
	// Get masterKey and masterSecret from Red5 Cloud panel
	// For production, get these from environment variables!
	masterKey := "12k3l93e4122230a0085a9a48050c23c"
	masterSecret := "YUN1UzSlMzBkEmS0Tzc1YjhhNWU4MTUzNWM4N2U2N2I2ZjE4OWRiODA1NjZhMTlmMzIxYTVlYWU5YTIyNmRlMjQ1ZTQwYTZkMGNkZjhiZmUyYzczMzcxNDU5YTRhMTc5MjE3ZGE3YmNhYjI0ZWI3MTEzMTgzZjYzMjVmYjA1OTU3YmU4YWUxZjBlMTY1NGE4YjEyMTliMDFhMTRmNzFlMDhiOWQzZmJlMmUwYWIxNWZlZTY4OWQ3ZWRkMjZkYTU2MDE3OTQ2N2QwMWU2NDVhMTg5YTk4MmJmZTg1ZWQyOWRhOTQ4YWEwZDQyN2Y4MjYwZmY1YTIxNmIwOTI5Yjk5ZTI3YzFjYjdkYWY5MDRjM2RhMGUxZmQ4MWZmMWE2MDM5MDc4NWQ3ODgxNWE1OTI0YzQ2OGZhOGRlYjQ2YmI3YzY5OTg3YzUzZDUwNjkwYTJlMzE0YjcwMjhiMmIyN2Y5MA=="

	client, err := red5bcs.NewRed5Client(masterKey, masterSecret)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	conferenceToken, err := client.GetConferenceToken("someUser", "someRoomId", "admin", 60)
	if err != nil {
		log.Fatalf("Failed to generate token: %v", err)
	}

	// Use this token in red5 frontend conference sdk.
	fmt.Println(conferenceToken)
}
```

## API Reference

### `GetConferenceToken(userId, roomId, role string, expirationMinutes int) (string, error)`

Generates a secure conference token that includes both Red5 conference authentication and embedded PubNub credentials.

**Parameters:**

- `userId` (string, required) - Unique identifier for the user joining the conference
- `roomId` (string, required) - Conference room identifier
- `role` (string, required) - User role determining permissions. Options:
  - `"admin"` - Full control over the conference
  - `"publisher"` - Can publish audio/video streams
  - `"subscriber"` - Can only receive streams
- `expirationMinutes` (int, required) - Token validity duration in minutes

**Returns:**

A JWT token string containing:
- User authentication credentials
- Room access permissions
- Embedded PubNub token for real-time messaging
- Token expiration time

**Example:**

```go
client, err := red5bcs.NewRed5Client(masterKey, masterSecret)
if err != nil {
	log.Fatal(err)
}

// Admin token with 2-hour expiration
adminToken, err := client.GetConferenceToken(
	"user123",
	"room456",
	"admin",
	120,
)

// Publisher token with 1-hour expiration
publisherToken, err := client.GetConferenceToken(
	"user456",
	"room456",
	"publisher",
	60,
)

// Subscriber token (view-only)
subscriberToken, err := client.GetConferenceToken(
	"viewer789",
	"room456",
	"subscriber",
	30,
)
```

## Using the Token

Pass the generated token to Red5 Conference SDK and API endpoints as an authorization bearer token.

## Security Best Practices

⚠️ **IMPORTANT:** Never expose your master key and master secret in client-side code!

### Recommended Setup:

1. Store credentials in environment variables:

```bash
export RED5_MASTER_KEY=your_master_key_here
export RED5_MASTER_SECRET=your_master_secret_here
```

2. Use them in your backend:

```go
import (
	"os"
	"github.com/red5pro/red5-bcs-go"
)

client, err := red5bcs.NewRed5Client(
	os.Getenv("RED5_MASTER_KEY"),
	os.Getenv("RED5_MASTER_SECRET"),
)
```

3. Create a secure API endpoint:

```go
// Example with net/http
http.HandleFunc("/api/generate-token", func(w http.ResponseWriter, r *http.Request) {
	// Add your authentication/authorization logic here
	
	var req struct {
		UserID            string `json:"userId"`
		RoomID            string `json:"roomId"`
		Role              string `json:"role"`
		ExpirationMinutes int    `json:"expirationMinutes"`
	}
	
	json.NewDecoder(r.Body).Decode(&req)
	
	token, err := client.GetConferenceToken(
		req.UserID,
		req.RoomID,
		req.Role,
		req.ExpirationMinutes,
	)
	
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"token":   token,
	})
})
```

## Requirements

- Red5 Cloud account with valid master credentials