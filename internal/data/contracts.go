package data

import (
	"errors"

	"github.com/google/uuid"
)

type ContractsStorage struct {
	contracts []Contract
}

func CreateContractStorage() ContractsStorage {
	return ContractsStorage{
		contracts: make([]Contract, 0),
	}
}

func (s *ContractsStorage) Add(forType string, schema string) (string, error) {
	id := uuid.New().String()

	if typeContract := s.GetByType(forType); typeContract != nil {
		return "", errors.New("Contract for a given type already exists")
	}

	s.contracts = append(s.contracts, Contract{
		Id:      id,
		Schema:  schema,
		ForType: forType,
	})
	return id, nil
}

func (s *ContractsStorage) GetByType(contractType string) *Contract {
	for i := range len(s.contracts) {
		if s.contracts[i].ForType == contractType {
			return &s.contracts[i]
		}
	}
	return nil
}

func (s *ContractsStorage) List() []Contract {
	return s.contracts
}

func (s *ContractsStorage) GetByIds(id []string) []Contract {
	found := make([]Contract, 0)

	for i := range len(s.contracts) {
		if hasId(id, s.contracts[i].Id) {
			found = append(found, s.contracts[i])
		}
	}
	return found
}
