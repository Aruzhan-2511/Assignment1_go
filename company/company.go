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

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full Time employee ID: %d, Name: %s, MonthlySalary: %.2F", f.ID, f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	salary := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("Part time employee ID: %d, Name: %s, Hourly Rate: %.2F, Hours worked: %.2f, Salary: %.2F", p.ID, p.Name, p.HourlyRate, p.HoursWorked, salary)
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
	if _, ok := c.Employees[id]; ok {
		return fmt.Errorf("Employee with id %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.Employees) == 0 {
		fmt.Println("No Employees")
		return
	}
	for _, e := range c.Employees {
		fmt.Println(e.GetDetails())
	}
}
