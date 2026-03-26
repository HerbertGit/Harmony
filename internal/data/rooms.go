package data

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"slices"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Room struct {
	Id        string     `json:"id"`
	Members   []User     `json:"members"`
	Name      string     `json:"name"`
	Contracts []Contract `json:"contracts"`
}

type CreateRoomReq struct {
	Members   []string `json:"members"`
	Name      string   `json:"name"`
	Contracts []string `json:"contracts"`
}

/*
Managment API
Permissions are granted via JWT tokens signed using API keys
One root key are always generated, from there any number of sub keys can be created

Owner of key can create new Grant by creating JWT token for userID with
description of allowed operations. Following grant is signed using API key
and send to Harmony, which checks availabe grants for roomm before
performing any actions

Available room actions:
  - send message
  - update
  - add user
  - remove user
  - delete

Grants can be self signed if there are no server entity, but its preferable
for real word use-cases to use App server as only entity that can create grants
based on for e.g.: role stored in database

# Grant schema

{
	payload:{
		userId: string
		grants: {
			<ROOM_ID>:[
				<LIST OF ROOM ACTIONS ALLOWED>
			]
		}
	}
	scope:"room"
	// Id of private key used for verification
	keyId: string
	// sha256 hash from `payload` field, signed with private key bound to keyId
	sign: string
}


{
	payload:{
		userId: string
		grants: [
			"create",
			"list"
		]
	}
	scope:""
	// Id of private key used for verification
	keyId: string
	// sha256 hash from `payload` field, signed with private key bound to keyId
	sign: string
}
*/

type GrantPayload struct {
	userId string
	grants map[string][]string
}

type Grant struct {
	keyId   string
	sign    string
	payload GrantPayload
}

type SignedPayload struct {
	KeyId string `json:"keyId"`
	Token string `json:"token"`
}

type FromToken[T any] interface {
	FromTokenString(token jwt.MapClaims) error
}

type RoomsStorage struct {
	rooms []Room
	keys  map[string]ed25519.PublicKey
}

func CreateRoomStorage() RoomsStorage {
	return RoomsStorage{
		rooms: make([]Room, 0),
		keys:  make(map[string]ed25519.PublicKey),
	}
}

func (s *RoomsStorage) Add(name string, members []User, contracts []Contract) string {
	id := uuid.New().String()
	s.rooms = append(s.rooms, Room{Id: id, Members: members, Name: name, Contracts: contracts})
	return id
}

func (s *RoomsStorage) Get(id string) *Room {
	for i := range len(s.rooms) {
		if s.rooms[i].Id == id {
			return &s.rooms[i]
		}
	}
	return nil
}

func (s *RoomsStorage) ListAll() []Room {
	return s.rooms
}

func (s *RoomsStorage) List(userId string) []Room {
	related := make([]Room, 0)
	for _, r := range slices.All(s.rooms) {
		if slices.ContainsFunc(r.Members, func(m User) bool { return m.Id == userId }) {
			related = append(related, r)
		}
	}
	return related
}

func (s *RoomsStorage) SetUsers(id string, user []User) bool {
	room := s.Get(id)
	if room == nil {
		return false
	}
	room.Members = user
	return true
}

type KeyIdentifier struct {
	PrivateKey string
	Id         string
}

func (s *RoomsStorage) CreateKey() (KeyIdentifier, error) {
	// Generate a new 2048-bit ed25519 key pair
	pubKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return KeyIdentifier{PrivateKey: "", Id: ""}, err
	}
	id := uuid.New().String()
	s.keys[id] = pubKey

	b, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return KeyIdentifier{PrivateKey: "", Id: ""}, err
	}
	block := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: b,
	})

	encodedPrivateKey := string(block)

	return KeyIdentifier{PrivateKey: encodedPrivateKey, Id: id}, nil
}

func (s *RoomsStorage) VerifyWithKey(payload SignedPayload) (jwt.MapClaims, error) {
	if payload.Token == "" {
		return nil, errors.New("missing token")
	}

	key, ok := s.keys[payload.KeyId]
	if !ok {
		return nil, errors.New("No key found for id " + payload.KeyId)
	}

	token, err := jwt.Parse(payload.Token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodEd25519); !ok {
			return nil, fiber.ErrUnauthorized
		}
		return key, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}
	return claims, nil
}
