package main

import (
	"fmt"
	"math"
)

func main() {
	// Исходные данные из задания
	// Матрица A
	A := [][]float64{
		{5, 0, 1},
		{2, 6, -2},
		{-3, 2, 10},
	}
	// Вектор f (правая часть)
	f := []float64{11, 8, 6}

	n := len(f)

	// Прямой ход (приводим к треугольному виду)
	for k := 0; k < n; k++ {
		// 1. Выбор главного элемента
		maxRow := k
		for i := k + 1; i < n; i++ {
			if math.Abs(A[i][k]) > math.Abs(A[maxRow][k]) {
				maxRow = i
			}
		}

		// Меняем местами строки в матрице A
		A[k], A[maxRow] = A[maxRow], A[k]
		// И не забываем поменять соответствующие элементы в векторе f
		f[k], f[maxRow] = f[maxRow], f[k]

		// 2. Нормализация и обнуление (делаем нули под главной диагональю)
		for i := k + 1; i < n; i++ {
			factor := A[i][k] / A[k][k]
			f[i] -= factor * f[k] // Корректируем правую часть
			for j := k; j < n; j++ {
				A[i][j] -= factor * A[k][j] // Корректируем строку матрицы
			}
		}
	}

	// Обратный ход (находим иксы, идя снизу вверх)
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := 0.0
		for j := i + 1; j < n; j++ {
			sum += A[i][j] * x[j]
		}
		x[i] = (f[i] - sum) / A[i][i]
	}

	// Вывод результата
	fmt.Println("Решение методом Гаусса:")
	for i, val := range x {
		fmt.Printf("x%d = %.4f\n", i+1, val)
	}
}
