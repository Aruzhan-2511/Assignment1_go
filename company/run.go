package company

import "fmt"

func Run() {
	c := NewCompany()
	fullTimeEmployee := FullTimeEmployee{
		ID:            1,
		Name:          "Aruzhan",
		MonthlySalary: 350000,
	}
	partTimeEmployee := PartTimeEmployee{
		ID:          2,
		Name:        "Merei",
		HourlyRate:  2500,
		HoursWorked: 80,
	}

	err := c.AddEmployee(fullTimeEmployee.ID, fullTimeEmployee)
	if err != nil {
		fmt.Println(err)
	}
	err = c.AddEmployee(partTimeEmployee.ID, partTimeEmployee)
	if err != nil {
		fmt.Println(err)
	}
	c.ListEmployees()
}
