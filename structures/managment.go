package structures

import (
	"errors"
	"fmt"
)

var positions = []string{"Junior Developer", "Senior Developer", "Team Lead", "Manager", "Director"}

type Employee struct {
	Name       string
	Position   string
	Salary     float64
	Experience int // in years
}

func (e *Employee) GetDetails() string {
	return "Name: " + e.Name + ",\nPosition: " + e.Position + ",\nSalary: " + fmt.Sprintf("%.2f", e.Salary) + ",\nExperience: " + fmt.Sprintf("%d years", e.Experience)
}

type Manager struct {
	Employee
	TeamSize int
	Bonus   float64
}

func (m *Manager) CalculateBonus() float64 {
	return float64(m.Employee.Experience) * 500 + float64(m.TeamSize)*1000	
}

func (e *Employee) PromoteEmployee() error {
	for i, pos := range positions {
		if e.Position == pos {
			if pos == positions[len(positions)-1] {
				return errors.New("выше некуда") 
			} else {
				e.Position = positions[i+1]
				return nil
			}
		}
	}
	e.Position = positions[0]
	return nil
}

func (m  *Manager) CalculateSalary() float64 {
	if m.Employee.Experience > 5 {
		return m.Employee.Salary * 1.1 + m.CalculateBonus()
	}
	return m.Employee.Salary + m.CalculateBonus()
}

func (e *Employee) CalculateVacationDays() int {
	switch e.Position{
		case positions[0]:
			return  20 + e.Experience / 2
		case positions[1]:
			return  25 + e.Experience / 2
		case positions[2]:
			return 28 + e.Experience / 2
		case positions[3]:
			return 30 + e.Experience / 2
		case positions[4]:
			return 35 + e.Experience / 2
		default:
			return 14 + e.Experience / 2
	}
}
