package convert

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestConvertToThaiText(t *testing.T) {
	tests := []struct {
		amount   string
		expected string
	}{
		// หลักหน่วย
		{amount: "0", expected: "ศูนย์"},
		{amount: "1", expected: "หนึ่ง"},
		{amount: "2", expected: "สอง"},
		{amount: "5", expected: "ห้า"},
		{amount: "9", expected: "เก้า"},

		// หลักสิบ — เคสพิเศษ
		{amount: "10", expected: "สิบ"},
		{amount: "11", expected: "สิบเอ็ด"},
		{amount: "20", expected: "ยี่สิบ"},
		{amount: "21", expected: "ยี่สิบเอ็ด"},
		{amount: "30", expected: "สามสิบ"},
		{amount: "35", expected: "สามสิบห้า"},
		{amount: "99", expected: "เก้าสิบเก้า"},

		// หลักร้อย
		{amount: "100", expected: "หนึ่งร้อย"},
		{amount: "101", expected: "หนึ่งร้อยเอ็ด"},
		{amount: "520", expected: "ห้าร้อยยี่สิบ"},

		// หลักพัน
		{amount: "1000", expected: "หนึ่งพัน"},
		{amount: "1234", expected: "หนึ่งพันสองร้อยสามสิบสี่"},

		// หลักหมื่น
		{amount: "10000", expected: "หนึ่งหมื่น"},
		{amount: "33333", expected: "สามหมื่นสามพันสามร้อยสามสิบสาม"},

		// หลักแสน
		{amount: "100000", expected: "หนึ่งแสน"},

		// หลักล้าน
		{amount: "1000000", expected: "หนึ่งล้าน"},
		{amount: "9999999", expected: "เก้าล้านเก้าแสนเก้าหมื่นเก้าพันเก้าร้อยเก้าสิบเก้า"},
	}

	for _, tc := range tests {
		t.Run("test convert to thai text", func(t *testing.T) {
			result := ConvertToThaiText(tc.amount)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestConvertToThaiTextWithFrac(t *testing.T) {
	tests := []struct {
		amount   decimal.Decimal
		expected string
	}{
		// หลักหน่วย
		{amount: decimal.NewFromFloat(0), expected: "ศูนย์บาทถ้วน"},
		{amount: decimal.NewFromFloat(1), expected: "หนึ่งบาทถ้วน"},
		{amount: decimal.NewFromFloat(2), expected: "สองบาทถ้วน"},
		{amount: decimal.NewFromFloat(5), expected: "ห้าบาทถ้วน"},
		{amount: decimal.NewFromFloat(9), expected: "เก้าบาทถ้วน"},

		// หลักสิบ — เคสพิเศษ
		{amount: decimal.NewFromFloat(10), expected: "สิบบาทถ้วน"},
		{amount: decimal.NewFromFloat(11), expected: "สิบเอ็ดบาทถ้วน"},
		{amount: decimal.NewFromFloat(20), expected: "ยี่สิบบาทถ้วน"},
		{amount: decimal.NewFromFloat(21), expected: "ยี่สิบเอ็ดบาทถ้วน"},
		{amount: decimal.NewFromFloat(30), expected: "สามสิบบาทถ้วน"},
		{amount: decimal.NewFromFloat(35), expected: "สามสิบห้าบาทถ้วน"},
		{amount: decimal.NewFromFloat(99), expected: "เก้าสิบเก้าบาทถ้วน"},

		// หลักร้อย
		{amount: decimal.NewFromFloat(100), expected: "หนึ่งร้อยบาทถ้วน"},
		{amount: decimal.NewFromFloat(101), expected: "หนึ่งร้อยเอ็ดบาทถ้วน"},
		{amount: decimal.NewFromFloat(520), expected: "ห้าร้อยยี่สิบบาทถ้วน"},

		// หลักพัน
		{amount: decimal.NewFromFloat(1000), expected: "หนึ่งพันบาทถ้วน"},
		{amount: decimal.NewFromFloat(1234), expected: "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน"},

		// หลักหมื่น
		{amount: decimal.NewFromFloat(10000), expected: "หนึ่งหมื่นบาทถ้วน"},
		{amount: decimal.NewFromFloat(33333), expected: "สามหมื่นสามพันสามร้อยสามสิบสามบาทถ้วน"},

		// หลักแสน
		{amount: decimal.NewFromFloat(100000), expected: "หนึ่งแสนบาทถ้วน"},

		// หลักล้าน
		{amount: decimal.NewFromFloat(1000000), expected: "หนึ่งล้านบาทถ้วน"},
		{amount: decimal.NewFromFloat(9999999), expected: "เก้าล้านเก้าแสนเก้าหมื่นเก้าพันเก้าร้อยเก้าสิบเก้าบาทถ้วน"},

		// กรณีพิเศษ — ศูนย์คั่นกลางตำแหน่งต่างๆ
		{amount: decimal.NewFromFloat(110), expected: "หนึ่งร้อยสิบบาทถ้วน"},
		{amount: decimal.NewFromFloat(111), expected: "หนึ่งร้อยสิบเอ็ดบาทถ้วน"},
		{amount: decimal.NewFromFloat(120), expected: "หนึ่งร้อยยี่สิบบาทถ้วน"},
		{amount: decimal.NewFromFloat(1001), expected: "หนึ่งพันเอ็ดบาทถ้วน"},
		{amount: decimal.NewFromFloat(1010), expected: "หนึ่งพันสิบบาทถ้วน"},
		{amount: decimal.NewFromFloat(1011), expected: "หนึ่งพันสิบเอ็ดบาทถ้วน"},
		{amount: decimal.NewFromFloat(1021), expected: "หนึ่งพันยี่สิบเอ็ดบาทถ้วน"},

		// กรณีพิเศษ — ทศนิยม (สตางค์)
		{amount: decimal.NewFromFloat(21.1), expected: "ยี่สิบเอ็ดบาทสิบสตางค์"},
		{amount: decimal.NewFromFloat(11.11), expected: "สิบเอ็ดบาทสิบเอ็ดสตางค์"},
		{amount: decimal.NewFromFloat(1.19), expected: "หนึ่งบาทสิบเก้าสตางค์"},
		{amount: decimal.NewFromFloat(1.90), expected: "หนึ่งบาทเก้าสิบสตางค์"},
		{amount: decimal.NewFromFloat(1.09), expected: "หนึ่งบาทเก้าสตางค์"},
		{amount: decimal.NewFromFloat(21.01), expected: "ยี่สิบเอ็ดบาทหนึ่งสตางค์"},
		{amount: decimal.NewFromFloat(21.00), expected: "ยี่สิบเอ็ดบาทถ้วน"},
		{amount: decimal.NewFromFloat(21.0), expected: "ยี่สิบเอ็ดบาทถ้วน"},
	}
	for _, tc := range tests {
		t.Run("test convert to thai text with frac", func(t *testing.T) {
			// แบ่ง part จำนวนเต็ม และ ทศนิยม
			intStr, fracStr := SplitPart(tc.amount.String())

			// ส่วนของจำนวนเต็ม แปลงเป็นภาษาไทย
			result := ConvertToThaiText(intStr)
			result += "บาท"

			// ส่วนของทศนิยม แปลงเป็นภาษาไทย
			if fracStr == "" {
				result += "ถ้วน"
			} else {
				result += ConvertToThaiText(fracStr)
				result += "สตางค์"
			}
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestSplitPart(t *testing.T) {
	tests := []struct {
		amount          string
		expectedIntStr  string
		expectedFracStr string
	}{
		{amount: "1234", expectedIntStr: "1234", expectedFracStr: ""},
		{amount: "1234.56", expectedIntStr: "1234", expectedFracStr: "56"},
		{amount: "1234.567", expectedIntStr: "1234", expectedFracStr: "56"},
		{amount: "1234.50", expectedIntStr: "1234", expectedFracStr: "50"},
		{amount: "1234.5", expectedIntStr: "1234", expectedFracStr: "50"},
		{amount: "1234.05", expectedIntStr: "1234", expectedFracStr: "5"},
	}

	for _, tc := range tests {
		t.Run("test split part", func(t *testing.T) {
			intStr, fracStr := SplitPart(tc.amount)
			assert.Equal(t, tc.expectedIntStr, intStr)
			assert.Equal(t, tc.expectedFracStr, fracStr)
		})
	}
}
