package service

import (
	"6-SPRINT-FINAL/pkg/morse"
	"errors"
	"fmt"
	"strings"
)

// ConvertMorseOrText анализирует входной текст и выполняет конвертацию
// в зависимости от типа данных (Морзе → текст или текст → Морзе).
func ConvertMorseOrText(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("пустой ввод")
	}

	// Определяем, является ли ввод кодом Морзе (только точки, тире и пробелы)
	isMorse := true
	for _, r := range input {
		if r != '.' && r != '-' && r != ' ' {
			isMorse = false
			break
		}
	}

	var result string
	var err error

	if isMorse {
		// Обрабатываем паники внутри ToText
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("ошибка конвертации из Морзе: %v", r)
			}
		}()
		result = morse.ToText(input)
	} else {
		// Обрабатываем паники внутри ToMorse
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("ошибка конвертации в Морзе: %v", r)
			}
		}()
		result = morse.ToMorse(input)
	}

	if err != nil {
		return "", err
	}

	return result, nil
}

func ValidateInput(input string) bool {
	if input == "" {
		return false
	}
	return true
}

func LogError(err error) {
	println("Ошибка:", err.Error())
}
