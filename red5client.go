package red5bcs

import (
	"crypto/aes"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	pubnub "github.com/pubnub/go/v7"
)

// Credentials holds the extracted service credentials
type Credentials struct {
	ConferenceSecret string
	PubnubSecret     string
	PubKey           string
	SubKey           string
}

// Red5Client is the main client for Red5 SDK
type Red5Client struct {
	masterKey    string
	masterSecret string
	credentials  *Credentials
	pubnub       *pubnub.PubNub
}

// NewRed5Client creates a new Red5Client instance
func NewRed5Client(masterKey, masterSecret string) (*Red5Client, error) {
	client := &Red5Client{
		masterKey:    masterKey,
		masterSecret: masterSecret,
	}

	// Extract credentials
	creds, err := client.extractCredentials()
	if err != nil {
		return nil, fmt.Errorf("failed to extract credentials: %w", err)
	}

	client.credentials = creds

	// Validate credentials
	if err := client.validateCredentials(); err != nil {
		return nil, err
	}
	config := pubnub.NewConfigWithUserId(pubnub.UserId(masterKey))
	config.SubscribeKey = creds.SubKey
	config.PublishKey = creds.PubKey
	config.SecretKey = creds.PubnubSecret

	client.pubnub = pubnub.NewPubNub(config)

	return client, nil
}

// validateCredentials checks if all required credentials are present
func (c *Red5Client) validateCredentials() error {
	missing := []string{}

	if c.credentials.ConferenceSecret == "" {
		missing = append(missing, "conferenceSecret")
	}
	if c.credentials.PubnubSecret == "" {
		missing = append(missing, "pubnubSecret")
	}
	if c.credentials.PubKey == "" {
		missing = append(missing, "pubKey")
	}
	if c.credentials.SubKey == "" {
		missing = append(missing, "subKey")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required credentials: %s", strings.Join(missing, ", "))
	}

	return nil
}

// extractCredentials extracts service credentials from master key/secret
func (c *Red5Client) extractCredentials() (*Credentials, error) {
	// Decode base64 master secret
	encryptedBytes, err := base64.StdEncoding.DecodeString(c.masterSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to decode master secret: %w", err)
	}

	encryptedHex := string(encryptedBytes)

	// Decrypt credentials
	decrypted, err := c.decryptCredentials(encryptedHex, c.masterKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt credentials: %w", err)
	}

	// Parse credentials (format: conferenceSecret|pubnubSecret|pubKey|subKey)
	parts := strings.Split(decrypted, "|")
	if len(parts) != 4 {
		return nil, errors.New("invalid credentials format")
	}

	return &Credentials{
		ConferenceSecret: parts[0],
		PubnubSecret:     parts[1],
		PubKey:           parts[2],
		SubKey:           parts[3],
	}, nil
}

// decryptCredentials decrypts credentials using AES-128-ECB
func (c *Red5Client) decryptCredentials(encryptedHex, key string) (string, error) {
	// Derive key using MD5 (same as Node.js implementation)
	keyBytes := []byte(key)
	if len(keyBytes) > 16 {
		keyBytes = keyBytes[:16]
	}

	hash := md5.Sum(keyBytes)

	// Decode hex string
	encryptedData, err := hex.DecodeString(encryptedHex)
	if err != nil {
		return "", fmt.Errorf("failed to decode hex: %w", err)
	}

	// Create AES cipher
	block, err := aes.NewCipher(hash[:])
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// Decrypt using ECB mode
	decrypted := make([]byte, len(encryptedData))
	size := block.BlockSize()

	for i := 0; i < len(encryptedData); i += size {
		block.Decrypt(decrypted[i:i+size], encryptedData[i:i+size])
	}

	// Remove PKCS5 padding
	decrypted = removePKCS5Padding(decrypted)

	return string(decrypted), nil
}

// removePKCS5Padding removes PKCS5 padding from decrypted data
func removePKCS5Padding(data []byte) []byte {
	length := len(data)
	if length == 0 {
		return data
	}
	padding := int(data[length-1])
	if padding > length {
		return data
	}
	return data[:length-padding]
}

// generatePubnubToken generates a PubNub token for the given user and room
func (c *Red5Client) generatePubnubToken(userID, roomID string, ttlMinutes int) (string, error) {
	fmt.Println("Generating PubNub token...")

	// Create token request
	res, _ , err := c.pubnub.GrantToken().
		TTL(ttlMinutes).
		AuthorizedUUID(userID).
		Channels(map[string]pubnub.ChannelPermissions{
			roomID: {
				Read:  true,
				Write: true,
			},
			roomID + "-pnpres": {
				Read:  true,
				Write: true,
			},
		}).
		Execute()

	if err != nil {
		return "", fmt.Errorf("failed to generate PubNub token: %w", err)
	}

	return res.Data.Token, nil
}

// createConferenceToken creates a JWT conference token with embedded PubNub token
func (c *Red5Client) createConferenceToken(uid, roomID, role, pubnubToken string, expirationMinutes int) (string, error) {
	now := time.Now()
	exp := now.Add(time.Duration(expirationMinutes) * time.Minute)

	claims := jwt.MapClaims{
		"uid":                uid,
		"roomId":             roomID,
		"role":               role,
		"pubnubSubscribeKey": c.credentials.SubKey,
		"pubnubPublishKey":   c.credentials.PubKey,
		"pubnubToken":        pubnubToken,
		"iat":                now.Unix(),
		"exp":                exp.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign with conference secret (ensure it's 256 bits)
	signedToken, err := token.SignedString([]byte(c.credentials.ConferenceSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signedToken, nil
}

// GetChatToken generates a chat token for the given user and channel
func (c *Red5Client) GetChatToken(userID, channelID string, read, write bool, ttlMinutes int) (string, error) {
	if userID == "" {
		return "", errors.New("userId is required")
	}
	if channelID == "" {
		return "", errors.New("channelId is required")
	}

	fmt.Println("Generating chat token...")

	// Create token request with specified permissions
	res, _, err := c.pubnub.GrantToken().
		TTL(ttlMinutes).
		AuthorizedUUID(userID).
		Channels(map[string]pubnub.ChannelPermissions{
			channelID: {
				Read:  read,
				Write: write,
			},
			channelID + "-pnpres": {
				Read:  read,
				Write: write,
			},
		}).
		Execute()

	if err != nil {
		return "", fmt.Errorf("failed to generate chat token: %w", err)
	}

	return res.Data.Token, nil
}

// GetConferenceToken generates a conference token for the given user and room
func (c *Red5Client) GetConferenceToken(userID, roomID, role string, expirationMinutes int) (string, error) {
	if userID == "" {
		return "", errors.New("userId is required")
	}
	if roomID == "" {
		return "", errors.New("roomId is required")
	}
	if role == "" {
		return "", errors.New("role is required")
	}

	// Generate PubNub token
	pubnubToken, err := c.generatePubnubToken(
		strings.TrimSpace(userID),
		strings.TrimSpace(roomID),
		expirationMinutes,
	)
	if err != nil {
		return "", err
	}

	// Create conference token with embedded PubNub token
	conferenceToken, err := c.createConferenceToken(
		strings.TrimSpace(userID),
		strings.TrimSpace(roomID),
		role,
		pubnubToken,
		expirationMinutes,
	)
	if err != nil {
		return "", err
	}

	return conferenceToken, nil
}

// GetCredentials returns the extracted credentials (for debugging)
func (c *Red5Client) GetCredentials() *Credentials {
	return c.credentials
}
