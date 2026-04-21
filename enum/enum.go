package enum

type ThaiDigit int

const (
	Zero ThaiDigit = iota
	One
	Two
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
)

func (d ThaiDigit) String() string {
	names := []string{
		"ศูนย์", "หนึ่ง", "สอง", "สาม", "สี่",
		"ห้า", "หก", "เจ็ด", "แปด", "เก้า",
	}

	if d < Zero || d > Nine {
		return "-"
	}

	return names[d]
}

type ThaiUnit int

const (
	Unit     ThaiUnit = iota // หน่วย
	Ten                      // สิบ
	Hundred                  // ร้อย
	Thousand                 // พัน
	TenK                     // หมื่น
	HundredK                 // แสน
	Million                  // ล้าน
)

func (u ThaiUnit) String() string {
	names := []string{"", "สิบ", "ร้อย", "พัน", "หมื่น", "แสน", "ล้าน"}
	return names[u]
}
