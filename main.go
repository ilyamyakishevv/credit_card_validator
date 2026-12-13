package main

import (
	"bufio"
	"fmt"
	"os"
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

func loadBankData(path string) ([]Bank, error) {
	var banks []Bank
	file, error := os.Open(path)
	if error != nil {
		return nil, error
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			return nil, fmt.Errorf("некорректное количество частей в записи: %q", line)
		}
		parts[0] = strings.TrimSpace(parts[0])
		parts[1] = strings.TrimSpace(parts[1])
		banks = append(banks, Bank{Name: parts[0], Prefix: parts[1]})

	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return banks, nil
}

func getUserInput() string {
	fmt.Print("Введите номер карты (или нажмите Enter для выхода): ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	input = strings.ReplaceAll(input, " ", "")
	input = strings.ReplaceAll(input, "-", "")
	return input
}

func validateInput(cardNumber string) error {
	var minLen int = 13
	var maxLen int = 19
	if len(cardNumber) < minLen {
		return fmt.Errorf("строка слишком короткая: %d символов", len(cardNumber))
	}
	if len(cardNumber) > maxLen {
		return fmt.Errorf("строка слишком длинная: %d символов", len(cardNumber))
	}
	for _, char := range cardNumber {
		if char < '0' || char > '9' {
			return fmt.Errorf("обнаружен недопустимый символ: %q", char)
		}
	}
	return nil
}

func main() {

	banks, err := loadBankData("banks.txt")
	if err != nil {
		fmt.Println("Не удалось загрузить банки:", err)
		return
	}
	fmt.Println("Загружено банков:", len(banks))
	for {
		cardNumber := getUserInput()
		if cardNumber == "" {
			fmt.Println("Пользователь ничего не ввел")
			fmt.Println("До свидания!")
			break
		}
		err := validateInput(cardNumber)
		if err != nil {
			fmt.Println(err)
			continue
		}
		LuhnCheckResult := LuhnCheck(cardNumber)
		if LuhnCheckResult == false {
			fmt.Println("Не валиден по Луне")
			continue
		}
		checkBank := DetectBank(cardNumber, banks)
		if checkBank == nil {
			fmt.Println("Банк: Не определен")
		} else {
			fmt.Println("Банк:", checkBank.Name)
		}

	}
}
