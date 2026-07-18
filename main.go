package main

import (
	"fmt"
	"training/beginer"
)

type menuItem struct {
	Name  string
	Start func()
}

var mainMenu map[string]menuItem = map[string]menuItem{
	"1": {Name: "bin2dec", Start: beginer.Start},
	"0": {Name: "exit", Start: func() {}},
}

func startMenu() {
	for true {
		for key, value := range mainMenu {
			item := fmt.Sprintf("%v. %v.", key, value.Name)
			fmt.Println(item)
		}

		selected := takeMenuItem("Выберите вариант: ")

		if selected == "0" {
			break
		}
		_, exist := mainMenu[selected]
		if !exist {
			fmt.Println("Такого варианта нет!")
			continue
		}
		mainMenu[selected].Start()
		fmt.Print("\n")
	}
}

func takeMenuItem(text string) string {
	var inp string
	fmt.Print(text)
	fmt.Scanln(&inp)
	return inp
}

func main() {
	startMenu()
}
