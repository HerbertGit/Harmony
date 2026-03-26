package data

import (
	"log"
	"slices"

	"github.com/gofiber/contrib/v3/websocket"
)

/*
/room/<ID>/all -> works as joinRoom
*/
//TODO: use something else than string
type Channel string

func CreateChannel(path string) Channel {
	return Channel(path)
}

func CreatePresenceStorage() PresenceStorage {
	return PresenceStorage{
		subscriptions: make(map[Channel][]*websocket.Conn),
	}
}

type PresenceStorage struct {
	subscriptions map[Channel][]*websocket.Conn
}

func (s *PresenceStorage) JoinChannel(path string, conn *websocket.Conn) bool {
	//NOTE: This doesnt have prevention from multiple connections on the same path
	channel := CreateChannel(path)
	sb, ok := s.subscriptions[channel]
	if !ok {
		s.subscriptions[channel] = make([]*websocket.Conn, 0)
		s.subscriptions[channel] = append(s.subscriptions[channel], conn)
	} else {
		s.subscriptions[channel] = append(sb, conn)
	}

	for s := range s.subscriptions {
		log.Println("Availabe subscr" + s)
	}
	return true
}

func (s *PresenceStorage) LeaveChannel(path string, conn *websocket.Conn) bool {
	channel := CreateChannel(path)
	sb := s.subscriptions[channel]
	sb = slices.DeleteFunc(sb, func(n *websocket.Conn) bool {
		return n == conn
	})

	return true
}

func (s *PresenceStorage) GetSubscribers(path string) []*websocket.Conn {
	channel := CreateChannel(path)
	for s := range s.subscriptions {
		log.Println("Availabe subscr" + s)
	}

	if list, ok := s.subscriptions[channel]; ok {
		return list
	}
	return make([]*websocket.Conn, 0)
}
