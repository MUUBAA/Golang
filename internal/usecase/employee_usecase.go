package usecase

import (
	"github.com/burakorkmez/react_go_tutorial/internal/domain"
	"github.com/burakorkmez/react_go_tutorial/internal/repository"
)

type EmployeeUsecase struct {
	Repo *repository.EmployeeRepository
}

func (u *EmployeeUsecase) GetEmployeesXML() ([]domain.Employee, error) {
	return u.Repo.GetEmployeesWithDocs()
}

