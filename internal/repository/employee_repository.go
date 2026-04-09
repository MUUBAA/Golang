package repository

import (
	"database/sql"

	"github.com/burakorkmez/react_go_tutorial/internal/domain"
)

type EmployeeRepository struct {
	DB *sql.DB
}

func (r *EmployeeRepository) GetEmployeesWithDocs() ([]domain.Employee, error) {

	rows, err := r.DB.Query(`
	SELECT 
		e.Id, e.Name, e.Email, e.Department, e.IsActive,
		d.Id, d.FileName
	FROM Employees1 e
	LEFT JOIN EmployeeDocuments d ON d.EmployeeId = e.Id
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	employeeMap := make(map[int]*domain.Employee)

	for rows.Next() {

		var emp domain.Employee
		var doc domain.Document

		rows.Scan(
			&emp.ID,
			&emp.Name,
			&emp.Email,
			&emp.Department,
			&emp.IsActive,
			&doc.ID,
			&doc.FileName,
		)

		if existing, ok := employeeMap[emp.ID]; ok {
			existing.Documents = append(existing.Documents, doc)
		} else {
			emp.Documents = append(emp.Documents, doc)
			employeeMap[emp.ID] = &emp
		}
	}

	var employees []domain.Employee

	for _, v := range employeeMap {
		employees = append(employees, *v)
	}

	return employees, nil
}