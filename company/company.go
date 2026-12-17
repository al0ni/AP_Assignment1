package company

import (
	"fmt"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (employee FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		employee.ID,
		employee.Name,
		employee.MonthlySalary,
	)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (employee PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Part-time | ID: %d | Name: %s | Hourly rate: %.2f | Hours worked: %.2f",
		employee.ID,
		employee.Name,
		employee.HourlyRate,
		employee.HoursWorked,
	)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (company *Company) AddEmployee(id uint64, employee Employee) error {
	_, exists := company.employees[id]

	if exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	if employee == nil {
		return fmt.Errorf("employee must not be nil")
	}

	company.employees[id] = employee
	return nil
}

func (company *Company) ListEmployees() {
	for _, employee := range company.employees {
		fmt.Println(employee.GetDetails())
	}
}

func Demo() {
	company := NewCompany()
	full := FullTimeEmployee{ID: 1, Name: "Anna", MonthlySalary: 300000}
	part := PartTimeEmployee{ID: 2, Name: "Ali", HourlyRate: 2000, HoursWorked: 40}
	err := company.AddEmployee(full.ID, full)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	err = company.AddEmployee(part.ID, part)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	company.ListEmployees()
}
