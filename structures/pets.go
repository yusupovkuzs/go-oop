package structures

import "fmt"

type Pet interface {
	Speak() string
	Move() string
	Feed(food string) string
}

type Dog struct {
	Name           string
	HungerLevel    int
	TirednessLevel int
}

type Cat struct {
	Name           string
	HungerLevel    int
	TirednessLevel int
}

func (d *Dog) Speak() string {
	return "Гав!"
}

func (c *Cat) Speak() string {
	return "Мяу!"
}

func (d *Dog) Move() string {
	answer := fmt.Sprintf("%s двигается", d.Name)
	if d.HungerLevel > 50 {
		answer = fmt.Sprintf("%s голоден, не может двигаться!", d.Name)
	}
	d.HungerLevel += 10
	return answer
}

func (c *Cat) Move() string {
	answer := fmt.Sprintf("%s двигается", c.Name)
	if c.HungerLevel > 50 {
		answer = fmt.Sprintf("%s голодна, не может двигаться!", c.Name)
	}
	c.HungerLevel += 10
	return answer
}

func (d *Dog) Feed(food string) string {
	if food != "meat" {
		return fmt.Sprintf("%s отказывается есть %s", d.Name, food)
	}
	d.HungerLevel -= 50
	if d.HungerLevel < 0 {
		d.HungerLevel = 0
	}
	return fmt.Sprintf("%s поел!", d.Name)
}

func (c *Cat) Feed(food string) string {
	if food != "fish" {
		return fmt.Sprintf("%s отказывается есть %s", c.Name, food)
	}
	c.HungerLevel -= 50
	if c.HungerLevel < 0 {
		c.HungerLevel = 0
	}
	return fmt.Sprintf("%s поела!", c.Name)
}

func (d *Dog) Play() string {
	if d.TirednessLevel > 70 {
		return fmt.Sprintf("%s устал, не может играть!", d.Name)
	}
	d.TirednessLevel += 15
	d.HungerLevel -= 5
	return fmt.Sprintf("%s играет!", d.Name)
}

func (c *Cat) Play() string {
	if c.TirednessLevel > 70 {
		return fmt.Sprintf("%s устал, не может играть!",c.Name)
	}
	c.TirednessLevel += 15
	c.HungerLevel -= 5
	return fmt.Sprintf("%s играет!", c.Name)
}
