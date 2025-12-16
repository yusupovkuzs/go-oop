package structures

import (
	"fmt"
	"time"
)

type Car struct {
	Brand     string
	Model     string
	Year      int
	FuelLevel float64
	Mileage   float64
}

func (c *Car) GetInfo() string {
	return fmt.Sprintf("===CAR INFO===\nBrand: %s,\nModel: %s,\nYear: %d,\nFuel Level: %.2f,\nMileage: %.2f\n", c.Brand, c.Model, c.Year, c.FuelLevel, c.Mileage)
}

func (c *Car) Drive(distance float64) {
	fuelConsumed := distance / 15
	if fuelConsumed > c.FuelLevel {
		fmt.Println("Not enough fuel to drive the requested distance.")
		return
	}
	c.Mileage += distance
	c.FuelLevel -= fuelConsumed
	fmt.Printf("Drove %.2f miles. Fuel consumed: %.2f. Remaining fuel: %.2f\n", distance, fuelConsumed, c.FuelLevel)
}

func (c *Car) Refuel(amount float64) {
	c.FuelLevel += amount
	fmt.Printf("Refueled %.2f. Current fuel level: %.2f\n", amount, c.FuelLevel)
}

func (c *Car) NeedsService() bool {
	return time.Now().Year()-c.Year > 5
}
