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
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time Employee - ID: %d, Name: %s, Monthly Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}
func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time Employee - ID: %d, Name: %s, Hourly Rate: %.2f, Hours Worked: %.2f", p.ID, p.Name, p.HourlyRate, p.HoursWorked)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, e := range c.Employees {
		fmt.Println(e.GetDetails())
	}
}

func Run() {
	c := NewCompany()

	err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aida", MonthlySalary: 500000})
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Timur", HourlyRate: 2500, HoursWorked: 80})
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Duplicate", MonthlySalary: 1})
	if err != nil {
		fmt.Println("Error:", err)
	}

	c.ListEmployees()
}
