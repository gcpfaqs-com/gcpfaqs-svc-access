package test

import (
	"gcpaccesss-svc-accesss/internal/domain/models"
	"gcpaccesss-svc-accesss/internal/domain/types"
)

type StubRepository struct {
	loginCalled    bool
	registerCalled bool
	updateCalled   bool
}

func NewStubRepository() *StubRepository {
	return &StubRepository{
		loginCalled:    false,
		registerCalled: false,
		updateCalled:   false,
	}
}

func (r *StubRepository) LoginHaveBeenCalled() bool {
	result := r.loginCalled

	r.loginCalled = false

	return result
}

func (r *StubRepository) Login(id *types.ID) (*models.Access, error) {
	r.loginCalled = true

	return &models.Access{}, nil
}

func (r *StubRepository) RegisterHaveBeenCalled() bool {
	result := r.registerCalled

	r.registerCalled = false

	return result
}

func (r *StubRepository) Register(replaceme *models.Access) error {
	r.registerCalled = true

	return nil
}

func (r *StubRepository) UpdateHaveBeenCalled() bool {
	result := r.updateCalled

	r.updateCalled = false

	return result
}

func (r *StubRepository) Update(replaceme *models.Access) error {
	r.updateCalled = true

	return nil
}
