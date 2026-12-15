package company

import "fmt"

func Run() {
	c := NewCompany()
	e1 := FullTimeEmployee{
		ID:            1,
		Name:          "Aruzhan",
		MonthlySalary: 350000,
	}
	e2 := PartTimeEmployee{
		ID:          2,
		Name:        "Merei",
		HourlyRate:  2500,
		HoursWorked: 80,
	}

	err := c.AddEmployee(e1.ID, e1)
	if err != nil {
		fmt.Println(err)
	}
	err = c.AddEmployee(e2.ID, e2)
	if err != nil {
		fmt.Println(err)
	}
	c.ListEmployees()
}
