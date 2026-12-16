package company

import "fmt"

type Employee interface {
    GetDetails() string
}

type FullTimeEmployee struct{
	ID string
	Name string
	MonthlySalary float64
}
type PartTimeEmployee struct{
	ID string
	Name string
	HourlyRate float64
	HoursWorked int
}
type Company struct {
    employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
    if _, exists := c.employees[id]; exists {
        return fmt.Errorf("Employee with ID %d already exists", id)
    }
    c.employees[id] = e
    return nil
}

func (c *Company) ListEmployees(){
	for _, e := range c.employees{
		fmt.Println(e.GetDetails())
	}
}

func (f FullTimeEmployee) GetDetails() string {
    details := fmt.Sprintf("Id : %s\nName :%s\nSalary :%.2f\n", f.ID,f.Name,f.MonthlySalary)
	return details
}

func (p PartTimeEmployee) GetDetails() string {
    details := fmt.Sprintf("Id : %s\nName :%s\nHourly Rate :%.2f\nHours worked: %d", p.ID,p.Name,p.HourlyRate,p.HoursWorked)
	return details
}