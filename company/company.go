package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (employee FullTimeEmployee) GetDetails() string {
	return fmt.Sprint("Full-time | ID: ", employee.ID, " | Name: ", employee.Name,
		" | Monthly salary: ", employee.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (employee PartTimeEmployee) GetDetails() string {
	return fmt.Sprint("Part-time | ID: ", employee.ID, " | Name: ", employee.Name,
		" | Hourly rate: ", employee.HourlyRate, " | Hours worked: ", employee.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	var company Company
	company.employees = make(map[uint64]Employee)
	return &company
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

func ShowEmployees() {
	company := NewCompany()
	fullTime := FullTimeEmployee{ID: 1, Name: "Anna", MonthlySalary: 300000}
	partTime := PartTimeEmployee{ID: 2, Name: "Ali", HourlyRate: 2000, HoursWorked: 40}

	err := company.AddEmployee(fullTime.ID, fullTime)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	err = company.AddEmployee(partTime.ID, partTime)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	company.ListEmployees()
}
