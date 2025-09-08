package main

import (
	"fmt"
	"github.com/fatih/color"
	"math/rand"
	"strings"
)

// Attack вычисляет и возвращает строку с уроном,
// нанесённым персонажем в зависимости от его класса.
func Attack(charName, charClass string) string {
	switch charClass {
	case "warrior":
		return fmt.Sprintf("%s нанес урон противнику равный %d.", charName, 5+RandInt(3, 5))
	case "mage":
		return fmt.Sprintf("%s нанес урон противнику равный %d.", charName, 5+RandInt(5, 10))
	case "healer":
		return fmt.Sprintf("%s нанес урон противнику равный %d.", charName, 5+RandInt(-3, -1))
	default:
		return "Неизвестный класс персонажа"
	}
}

// Defense вычисляет и возвращает строку с количеством урона,
// который персонаж заблокировал в зависимости от его класса.
func Defense(charName, charClass string) string {
	switch charClass {
	case "warrior":
		return fmt.Sprintf("%s блокировал %d урона.", charName, 10+RandInt(5, 10))
	case "mage":
		return fmt.Sprintf("%s блокировал %d урона.", charName, 10+RandInt(-2, 2))
	case "healer":
		return fmt.Sprintf("%s блокировал %d урона.", charName, 10+RandInt(2, 5))
	default:
		return "Неизвестный класс персонажа"
	}
}

// Special возвращает строку с применением специального умения
// персонажа в зависимости от его класса.
func Special(charName, charClass string) string {
	switch charClass {
	case "warrior":
		return fmt.Sprintf("%s применил специальное умение `Выносливость %d`", charName, 80+25)
	case "mage":
		return fmt.Sprintf("%s применил специальное умение `Атака %d`", charName, 5+40)
	case "healer":
		return fmt.Sprintf("%s применил специальное умение `Защита %d`", charName, 10+30)
	default:
		return "Неизвестный класс персонажа"
	}
}

// StartTraining запускает тренировку выбранного персонажа.
// Позволяет выполнять команды attack, defense, special или завершить тренировку (skip).
func StartTraining(charName, charClass string) string {
	switch charClass {
	case "warrior":
		fmt.Printf("%s, ты Воитель - отличный боец ближнего боя.\n", charName)
	case "mage":
		fmt.Printf("%s, ты Маг - превосходный укротитель стихий.\n", charName)
	case "healer":
		fmt.Printf("%s, ты Лекарь - чародей, способный исцелять раны.\n", charName)
	default:
		fmt.Printf("%s, неизвестный класс персонажа.\n", charName)
	}

	fmt.Println("Потренируйся управлять своими навыками.")
	fmt.Println("Введи одну из команд: attack — чтобы атаковать противника,")
	fmt.Println("defense — чтобы блокировать атаку противника,")
	fmt.Println("special — чтобы использовать свою суперсилу.")
	fmt.Println("Если не хочешь тренироваться, введи команду skip.")

	var cmd string
	for cmd != "skip" {
		fmt.Print("Введи команду: ")
		fmt.Scanf("%s\n", &cmd)

		switch cmd {
		case "attack":
			fmt.Println(Attack(charName, charClass))
		case "defense":
			fmt.Println(Defense(charName, charClass))
		case "special":
			fmt.Println(Special(charName, charClass))
		case "skip":
			// ничего не делаем, цикл завершится
		default:
			fmt.Println("Неизвестная команда, попробуй снова.")
		}
	}

	return "Тренировка окончена"
}

// ChooseCharClass позволяет игроку выбрать класс персонажа.
// Возвращает выбранный класс: warrior, mage или healer.
func ChooseCharClass() string {
	var approveChoice string
	var charClass string

	for approveChoice != "y" {
		fmt.Print("Введи название персонажа, за которого хочешь играть: Воитель — warrior, Маг — mage, Лекарь — healer: ")
		fmt.Scanf("%s\n", &charClass)

		switch charClass {
		case "warrior":
			fmt.Println("Воитель — дерзкий воин ближнего боя. Сильный, выносливый и отважный.")
		case "mage":
			fmt.Println("Маг — находчивый воин дальнего боя. Обладает высоким интеллектом.")
		case "healer":
			fmt.Println("Лекарь — могущественный заклинатель. Черпает силы из природы, веры и духов.")
		default:
			fmt.Println("Неизвестный класс, попробуй ещё раз.")
		}

		fmt.Print("Нажми (Y), чтобы подтвердить выбор, или любую другую кнопку, чтобы выбрать другого персонажа: ")
		fmt.Scanf("%s\n", &approveChoice)
		approveChoice = strings.ToLower(approveChoice)
	}

	return charClass
}

// RandInt возвращает случайное число в диапазоне [min, max).
func RandInt(min, max int) int {
	return rand.Intn(max-min) + min
}

// main — точка входа в программу.
// Здесь приветствие игрока, выбор класса и запуск тренировки.
func main() {
	color.Red("🔥 Приветствую тебя, искатель приключений!")
	fmt.Println("Прежде чем начать игру...")

	var charName string
	fmt.Print("...назови себя: ")
	fmt.Scanf("%s\n", &charName)

	fmt.Printf("Здравствуй, %s\n", charName)
	color.Green("✅ Сейчас твоя выносливость — 80, атака — 5 и защита — 10.")
	fmt.Println("Ты можешь выбрать один из трёх путей силы:")
	color.Cyan("⚔️  Воитель, 🪄 Маг, ✨ Лекарь")

	charClass := ChooseCharClass()
	fmt.Println(StartTraining(charName, charClass))
}
