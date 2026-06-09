// internal/element/element.go
package element

// Valid element codes
const (
	EMP  = "emp"  // 电磁 (金)
	BIO  = "bio"  // 生化 (木)
	QTM  = "qtm"  // 量子 (水)
	MECH = "mech" // 机械 (火)
	DARK = "dark" // 暗能 (土)
)

// AllElements lists all valid element codes.
var AllElements = []string{EMP, BIO, QTM, MECH, DARK}

// Advantage maps attacker element to the element it beats.
// EMP→BIO→DARK→MECH→QTM→EMP
var Advantage = map[string]string{
	EMP:  BIO,
	BIO:  DARK,
	DARK: MECH,
	MECH: QTM,
	QTM:  EMP,
}

const (
	MultAdvantage    = 1.3
	MultDisadvantage = 0.8
	MultNeutral      = 1.0
)

// GetMultiplier returns the damage multiplier for attackElement vs defenderElement.
func GetMultiplier(attackElement, defenderElement string) float64 {
	if attackElement == "" || defenderElement == "" {
		return MultNeutral
	}
	if Advantage[attackElement] == defenderElement {
		return MultAdvantage
	}
	if Advantage[defenderElement] == attackElement {
		return MultDisadvantage
	}
	return MultNeutral
}

// GetAdvantageType returns "advantage", "disadvantage", or "neutral".
func GetAdvantageType(attackElement, defenderElement string) string {
	if attackElement == "" || defenderElement == "" {
		return "neutral"
	}
	if Advantage[attackElement] == defenderElement {
		return "advantage"
	}
	if Advantage[defenderElement] == attackElement {
		return "disadvantage"
	}
	return "neutral"
}

// IsValid checks if an element code is valid.
func IsValid(e string) bool {
	for _, v := range AllElements {
		if v == e {
			return true
		}
	}
	return e == "" // empty is acceptable (legacy cards)
}
