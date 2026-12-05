package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	numbers := generateRandomElements(5)

	if len(numbers) != 5 {
		t.Fatalf("Ожидали 5 чисел, получили %d", len(numbers))
	}

	for _, number := range numbers {
		if number < 1 || number > 1_000_000 {
			t.Errorf("Число %d за пределами диапазона от 1 до 1000000", number)
		}
	}

	if len(generateRandomElements(0)) != 0 {
		t.Error("При размере 0 ожидали пустой слайс")
	}

	if len(generateRandomElements(-1)) != 0 {
		t.Error("При отрицательном размере ожидали пустой слайс")
	}
}

func TestMaximum(t *testing.T) {
	result := maximum([]int{})
	if result != 0 {
		t.Errorf("Для пустого слайса ожидали 0, получили %d", result)
	}

	result = maximum([]int{7})
	if result != 7 {
		t.Errorf("Для слайса [7] ожидали 7, получили %d", result)
	}

	result = maximum([]int{4, 9, 2})
	if result != 9 {
		t.Errorf("Для слайса [4, 9, 2] ожидали 9, получили %d", result)
	}

	result = maximum([]int{3, 5, 8})
	if result != 8 {
		t.Errorf("Для слайса [3, 5, 8] ожидали 8, получили %d", result)
	}
}
