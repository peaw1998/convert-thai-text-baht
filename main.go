package main

import (
	"assignment/convert"
	"fmt"

	"github.com/shopspring/decimal"
)

func main() {
	inputs := []decimal.Decimal{
		decimal.NewFromFloat(1234),
		decimal.NewFromFloat(33333.75),
		decimal.NewFromFloat(21.01),
		decimal.NewFromFloat(10000001.00),
	}

	for _, input := range inputs {
		fmt.Println("input: ", input)

		// แบ่ง part จำนวนเต็ม และ ทศนิยม
		intStr, fracStr := convert.SplitPart(input.String())

		// กรณีมากกว่า 9999999 บาท
		result := ""
		if input.IntPart() > 9999999 {
			intStr = "9999999"
			fracStr = ""
			result += "มากกว่า "
		}

		// ส่วนของจำนวนเต็ม แปลงเป็นภาษาไทย
		result += convert.ConvertToThaiText(intStr)
		result += "บาท"

		// ส่วนของทศนิยม แปลงเป็นภาษาไทย
		if fracStr == "" {
			result += "ถ้วน"
		} else {
			result += convert.ConvertToThaiText(fracStr)
			result += "สตางค์"
		}
		fmt.Printf("result: %s\n", result)
		fmt.Println("--------------------------------")
	}
}
