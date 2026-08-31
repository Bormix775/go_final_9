package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Error("Ошибка: при размере 0 должен вернуться пустой слайс")
	}

	size := 10
	result = generateRandomElements(size)
	if len(result) != size {
		t.Errorf("Ошибка: ожидалось %d элементов, а получено %d", size, len(result))
	}

	for _, v := range result {
		if v <= 0 {
			t.Errorf("Ошибка: найдено неположительное число %d, а должны быть только положительные", v)
		}
	}
}

func TestMaximum(t *testing.T) {

	if maximum([]int{}) != 0 {
		t.Error("Ошибка: для пустого слайса должно возвращаться 0")
	}

	if maximum([]int{55}) != 55 {
		t.Error("Ошибка: для слайса [55] максимум должен быть 55")
	}

	if maximum([]int{100, 1, 2, 3}) != 100 {
		t.Error("Ошибка: максимум в начале не найден")
	}

	if maximum([]int{1, 2, 3, 99}) != 99 {
		t.Error("Ошибка: максимум в конце не найден")
	}

	if maximum([]int{1, 50, 2, 3}) != 50 {
		t.Error("Ошибка: максимум в середине не найден")
	}

	if maximum([]int{7, 7, 7, 7}) != 7 {
		t.Error("Ошибка: не найден максимум в слайсе из одинаковых чисел")
	}
}
