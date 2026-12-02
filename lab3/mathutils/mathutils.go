// Package mathutils предоставляет математические утилиты.
package mathutils

import "errors"

// Factorial возвращает факториал неотрицательного числа n.
// Возвращает ошибку при n < 0 или переполнении uint64.
func Factorial(n int) (uint64, error) {
	if n < 0 {
		return 0, errors.New("факториал не определён для отрицательных чисел")
	}

	result := uint64(1)
	for i := 2; i <= n; i++ {
		if result > ^uint64(0)/uint64(i) {
			return 0, errors.New("переполнение: результат превышает uint64")
		}
		result *= uint64(i)
	}
	return result, nil
}