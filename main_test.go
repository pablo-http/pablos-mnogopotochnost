package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// ---------- TESTS FOR generateRandomElements ----------

func TestGenerateRandomElementsSize(t *testing.T) {
	arr := generateRandomElements(10)
	require.Len(t, arr, 10)
}

func TestGenerateRandomElementsZero(t *testing.T) {
	arr := generateRandomElements(0)
	require.Len(t, arr, 0)
}

func TestGenerateRandomElementsPositiveNumbers(t *testing.T) {
	arr := generateRandomElements(5)
	require.Len(t, arr, 5)

	// чек на положительные числа
	for _, v := range arr {
		require.Greater(t, v, 0)
	}
}

// ---------- TESTS FOR maximum ----------

func TestMaximumEmptySlice(t *testing.T) {
	res := maximum([]int{})
	require.Equal(t, 0, res) // 0 это безопасное значение для пустого слайса
}

func TestMaximumOneElement(t *testing.T) {
	res := maximum([]int{42})
	require.Equal(t, 42, res)
}

func TestMaximumManyElements(t *testing.T) {
	arr := []int{1, 3, 9, 2, 7, 9, 4}
	res := maximum(arr)
	require.Equal(t, 9, res)
}

func TestMaximumAllEqual(t *testing.T) {
	arr := []int{5, 5, 5, 5}
	res := maximum(arr)
	require.Equal(t, 5, res)
}
