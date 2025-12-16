package structures

import (
	"math/rand"
	"time"
)

const charset = "abcdefghijklmnopqrstuvwxyz" +
	"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

var seededRand *rand.Rand = rand.New(
	rand.NewSource(time.Now().UnixNano()))

type Product interface {
	GetPrice() float64
}

type PhysicalProduct struct {
	Name         string
	Price        float64
	Weight       float64 // in kg
	ShippingCost float64
}

type DigitalProduct struct {
	Name       string
	Price      float64
	FileSize  int // in MB
	LicenseKey string
}

func (p *PhysicalProduct) GetPrice() float64 {
	return p.Price
}

func (d *DigitalProduct) GetPrice() float64 {
	return d.Price
}

func (p *PhysicalProduct) ApplyDiscount(discoint float64) {
	p.Price = p.Price * (1 - discoint/100)
}

func (d *DigitalProduct) ApplyDiscount(discoint float64) {
	d.Price = d.Price * (1 - discoint/100)
}

func (p *PhysicalProduct) CalculateShipping() float64 {
	if p.Price > 100 {
		return 0
	}
	return p.Weight * 5
}

func stringWithCharset(length int, charset string) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

func (d *DigitalProduct) GenerateLicense() {
	d.LicenseKey = stringWithCharset(16, charset)
}

func CalculateTotalCost(products []Product) float64 {
	total := 0.0
	for _, prod := range products {
		total += prod.GetPrice()
		if prodPhisical, ok := prod.(*PhysicalProduct); ok {
			total += prodPhisical.CalculateShipping()
		}
	}
	return total
}
