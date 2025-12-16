package structures

import "errors"

type Animal struct {
	Name      string
	Species   string
	Age       int
	Tiredness int
}

func (a *Animal) Speak() string {
	return a.Species + " издает звук"
}

type Zoo struct {
	Animals []Animal
}

func (z *Zoo) AddAnimal(a Animal) {
	z.Animals = append(z.Animals, a)
}

func (x *Zoo) RemoveAnimal(name string) {
	for i, animal := range x.Animals {
		if animal.Name == name {
			x.Animals = append(x.Animals[:i], x.Animals[i+1:]...)
			return
		}
	}
}

func (z *Zoo) FindOldestAnimal() *Animal {
	if len(z.Animals) == 0 {
		return nil
	}
	oldest := &z.Animals[0]
	for i := 1; i < len(z.Animals); i++ {
		if z.Animals[i].Age > oldest.Age {
			oldest = &z.Animals[i]
		}
	}
	return oldest
}

var foodLikes = map[string]string{
	"Лев":     "meat",
	"Слон":    "grass",
	"Попугай": "seeds",
}

func (z *Zoo) FeedAllAnimals(food string) error {
	for _, animal := range z.Animals {
		if foodLikes[animal.Species] != food {
			return errors.New(animal.Name + " отказывается есть " + food)
		}
		animal.Tiredness -= 10
		if animal.Tiredness < 0 {
			animal.Tiredness = 0
		}
	}
	return nil
}

func (z *Zoo) CountBySpecies(species string) int {
	count  := 0
	for _, animal := range z.Animals {
		if animal.Species == species {
			count++
		}	
	}
	return count
}

func ScheduleEvent(name string, animals []Animal) string {
	participants := ""
	tired := ""
	for _, a := range animals {
		if a.Tiredness > 50 {
			tired += a.Name + ","
		} else {
			participants += a.Name + ","
		}
	}
	
	if participants == "" {
		return "Нет участников для события " + name
	} 
	if tired == "" {
		return "Событие " + name + " запланировано с участниками: " + participants
	}
	return "Событие " + name + " запланировано с участниками: " + participants + ". Следующие животные слишком уставшие: " + tired
}
