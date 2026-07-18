package beginer

import (
	"fmt"
	"math"
	"slices"
)

var binaryNums []int64 = []int64{0, 1}

func Start() {
	for true {
		var binary string
		var decimal int64
		fmt.Print("Введите двоичное число: ")
		fmt.Scanln(&binary)

		if !verification(binary) {
			continue
		}

		decimal, ok := b2d(binary)
		if !ok {
			fmt.Println("Вводить можно только 1 и 0")
			continue
		}

		resString := fmt.Sprintf("Двоичное число: %v -> Десятичное число: %v", binary, decimal)
		fmt.Println(resString)
		break
	}
}

func verification(binary string) (result bool) {
	result = true
	lenNumbers := len(binary)
	if lenNumbers > 8 {
		fmt.Println("Нельзя вводить больше 8 цифр")
		result = false
	} else if lenNumbers == 0 {
		fmt.Println("Не введено ни одной цифры")
		result = false
	}
	return result
}

func b2d(binary string) (decimal int64, access bool) {
	access = true
	lenBin := len(binary) - 1
	for _, y := range binary {
		binaryNum := int64(y - '0')
		if !slices.Contains(binaryNums, binaryNum) {
			access = false
		}
		decimal += binaryNum * int64(math.Pow(2, float64(lenBin)))
		lenBin -= 1
	}
	return decimal, access
}
