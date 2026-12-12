package main

import (
	"fmt"
	"strings"
)

type Bank struct {
	Name   string
	Prefix string
}

func DetectBank(cardNumber string, banks []Bank) *Bank {
	for index, bank := range banks {
		if strings.HasPrefix(cardNumber, bank.Prefix) {
			return &banks[index]
		}
	}

	_ = strings.HasPrefix
	return nil
}

func LuhnCheck(cardNumber string) bool {
	sum := 0
	double := false
	if cardNumber == "" {
		return false
	}
	for i := len(cardNumber) - 1; i >= 0; i-- {
		digit := int(cardNumber[i] - '0')
		if digit < 0 || digit > 9 {
			return false
		}
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		double = !double

	}
	return sum%10 == 0
}

func main() {

	banks := []Bank{
		{Name: "Lunar Bank", Prefix: "4000"},
		{Name: "Mars Credit Union", Prefix: "5000"},
		{Name: "Jupiter Trust", Prefix: "8000"},
		{Name: "Saturn Ring", Prefix: "7000"},
	}
	cardNumber := "4000123456789017"
	checkBank := DetectBank(cardNumber, banks)
	if checkBank == nil {
		fmt.Println("Банк: Не определен")
	} else {
		fmt.Println("Банк:", checkBank.Name)
	}
	LuhnCheckResult := LuhnCheck(cardNumber)
	fmt.Println("Валдиен по Луне:", LuhnCheckResult)
}
