package sale

import "testing"

func TestCalculateSaleTotal(t *testing.T) {
	items := []struct {
		UnitPrice float64
		Quantity  int
	}{
		{UnitPrice: 500.00, Quantity: 2},
		{UnitPrice: 800.00, Quantity: 1},
		{UnitPrice: 19.99, Quantity: 3},
	}

	got := CalculateTotal(items)
	want := 1859.97
	if got != want {
		t.Fatalf("CalculateTotal() = %.2f, want %.2f", got, want)
	}
}

func TestCalculateSaleTotalIgnoresInvalid(t *testing.T) {
	items := []struct {
		UnitPrice float64
		Quantity  int
	}{
		{UnitPrice: 100.00, Quantity: 0},
		{UnitPrice: -50.00, Quantity: 2},
		{UnitPrice: 25.50, Quantity: 2},
	}

	got := CalculateTotal(items)
	want := 51.00
	if got != want {
		t.Fatalf("CalculateTotal() = %.2f, want %.2f", got, want)
	}
}

