package convert

import (
	"assignment/enum"
	"strings"
)

// แบ่ง part จำนวนเต็ม และ ทศนิยม
func SplitPart(str string) (string, string) {
	parts := strings.Split(str, ".")
	if len(parts) == 2 {
		if len(parts[1]) == 1 {
			// กรณีมี 1 หลัก
			parts[1] += "0"
		} else if len(parts[1]) >= 2 && parts[1][0] == '0' {
			// กรณีมี 0 อยู่หลักแรก
			parts[1] = parts[1][1:]
		} else if len(parts[1]) > 2 {
			// กรณีมีมากกว่า 2 หลัก
			parts[1] = parts[1][:2]
		}

		return parts[0], parts[1]
	}
	return parts[0], ""
}

// แปลงเป็นจำนวนเงิน ภาษาไทย
func ConvertToThaiText(amount string) string {
	result := ""

	len := len(amount)
	unit := len - 1
	for _, y := range amount {

		// ข้ามหลักที่เป็น 0 ที่มีค่ามากกว่า 1 หลักหน่วย
		if string(y) == "0" && len > 1 {
			unit--
			continue
		}

		switch unit {
		case 0: // เคสพิเศษของหลักหน่วย
			if string(y) == "1" && len > 1 {
				result += "เอ็ด"
			} else if string(y) == "0" && len > 1 {
				result += ""
			} else {
				result += getDigit(string(y))
			}
		case 1: // เคสพิเศษของหลักสิบ
			switch string(y) {
			case "0":
				result += ""
			case "1":
				result += ""
			case "2":
				result += "ยี่"
			default:
				result += getDigit(string(y))
			}
		default:
			result += getDigit(string(y))
		}

		result += getUnit(unit)

		unit--
	}

	return result
}

func getDigit(digit string) string {
	switch digit {
	case "0":
		return enum.Zero.String()
	case "1":
		return enum.One.String()
	case "2":
		return enum.Two.String()
	case "3":
		return enum.Three.String()
	case "4":
		return enum.Four.String()
	case "5":
		return enum.Five.String()
	case "6":
		return enum.Six.String()
	case "7":
		return enum.Seven.String()
	case "8":
		return enum.Eight.String()
	case "9":
		return enum.Nine.String()
	}
	return ""
}

func getUnit(unit int) string {
	switch unit {
	case 0:
		return enum.Unit.String()
	case 1:
		return enum.Ten.String()
	case 2:
		return enum.Hundred.String()
	case 3:
		return enum.Thousand.String()
	case 4:
		return enum.TenK.String()
	case 5:
		return enum.HundredK.String()
	case 6:
		return enum.Million.String()
	}
	return ""
}
