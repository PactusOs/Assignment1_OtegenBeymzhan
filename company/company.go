package company

import (
	"fmt"
	"sort"
)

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
type Company struct {
	Employees map[uint64]Employee
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID of femplo: %d, Name: %s, Busy: fulltime, Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}
func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID of pemplo: %d, Name: %s, Busy: part-time, Hourly rate: %.2f, Hours worked: %.1f, Paying: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID: %d exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	idis := make([]uint64, 0, len(c.Employees))
	for id := range c.Employees {
		idis = append(idis, id)
	}
	sort.Slice(idis, func(i, j int) bool { return idis[i] < idis[j] })
	for _, id := range idis {
		fmt.Println(c.Employees[id].GetDetails())
	}
}

func MyCompany() {
	comp := NewCompany()
	list := []struct {
		id uint64
		e  Employee
	}{
		{1, FullTimeEmployee{ID: 1, Name: "Moana", MonthlySalary: 4990}},
		{2, PartTimeEmployee{ID: 2, Name: "Dr.Doom", HourlyRate: 19, HoursWorked: 68}},
		{2, PartTimeEmployee{ID: 2, Name: "Petrik", HourlyRate: 14, HoursWorked: 42}},
	}
	for _, item := range list {
		if err := comp.AddEmployee(item.id, item.e); err != nil {
			fmt.Println("Error!", err)
		}
	}
	comp.ListEmployees()
}
