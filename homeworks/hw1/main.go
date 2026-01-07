package main

import (
	"bufio"
	"os"
	"slices"
	"sort"
	"strings"
)

type Room struct {
	name        string
	description string
	items       map[string][]string
	pathways    []string
	unlocked    bool
}

type Player struct {
	currentRoom *Room
	inventory   []string
	hasBackpack bool
}

type World struct {
	rooms  map[string]*Room
	player *Player
}

var world *World

const (
	startMessage string = `=== Текстовая игра ===
Доступные команды:
- осмотреться
- идти [комната]
- взять [предмет]
- надеть [предмет]
- применить [предмет] [цель]
Для выхода введите "выход"
----------------------------`
	unknownCommand string = "неизвестная команда"
)

func main() {
	initGame()
	println(startMessage)

	reader := bufio.NewReader(os.Stdin)
	for {
		print("> ")
		command, _ := reader.ReadString('\n')
		command = strings.TrimSpace(command)

		if command == "выход" {
			break
		}

		response := handleCommand(command)
		println(response)
	}
}

func initGame() {
	kitchen := &Room{
		name:        "кухня",
		description: "кухня, ничего интересного.",
		items: map[string][]string{
			"на столе: ": {"чай"},
		},
		pathways: []string{"коридор"},
		unlocked: true,
	}

	corridor := &Room{
		name:        "коридор",
		description: "ничего интересного.",
		items:       map[string][]string{},
		pathways:    []string{"кухня", "комната", "улица"},
		unlocked:    true,
	}

	room := &Room{
		name:        "комната",
		description: "ты в своей комнате.",
		items: map[string][]string{
			"на столе: ": {"ключи", "конспекты"},
			"на стуле: ": {"рюкзак"},
		},
		pathways: []string{"коридор"},
		unlocked: true,
	}

	street := &Room{
		name:        "улица",
		description: "на улице весна.",
		items:       map[string][]string{},
		pathways:    []string{"домой"},
		unlocked:    false,
	}

	world = &World{
		rooms: map[string]*Room{
			"кухня":   kitchen,
			"коридор": corridor,
			"комната": room,
			"улица":   street,
		},
		player: &Player{
			currentRoom: kitchen,
			inventory:   []string{},
			hasBackpack: false,
		},
	}
}

// Парсер команд
func handleCommand(command string) string {
	parts := strings.Split(command, " ")
	if len(parts) == 0 {
		return unknownCommand
	}

	switch cmd := parts[0]; cmd {
	case "осмотреться":
		if len(parts) != 1 {
			return unknownCommand
		}
		return Look()
	case "идти":
		if len(parts) != 2 {
			return unknownCommand
		}
		return Move(parts[1])
	case "взять":
		if len(parts) != 2 {
			return unknownCommand
		}
		return Take(parts[1])
	case "надеть":
		if len(parts) != 2 {
			return unknownCommand
		}
		return Equip(parts[1])
	case "применить":
		if len(parts) != 3 {
			return unknownCommand
		}
		return Use(parts[1], parts[2])
	default:
		return unknownCommand
	}
}

// Осматривает комнату
func Look() string {
	switch world.player.currentRoom.name {
	case "кухня":
		ending := "надо собрать рюкзак и идти в универ"
		if world.player.hasBackpack == true {
			ending = "надо идти в универ"
		}
		return lookItems("ты находишься на кухне, ", ending)
	case "комната":
		return lookItems("", "")
	case "коридор":
		return lookItems("ничего интересного", "")
	case "улица":
		return lookItems("на улице весна", "")
	default:
		return "неизвестная команда"
	}
}

// Выводит список предметов в комнате.
func lookItems(startText, endText string) string {
	message := startText
	itemsExist := false

	// Сортируем места с предметами [на столе, на стуле] по алфавиту
	places := make([]string, 0, len(world.player.currentRoom.items))
	for place := range world.player.currentRoom.items {
		places = append(places, place)
	}
	sort.Strings(places)

	for _, place := range places {
		items := world.player.currentRoom.items[place]
		if len(items) > 0 {
			if itemsExist == false {
				itemsExist = true
			} else {
				message += ", "
			}
			message += place
		}
		for i, item := range items {
			if i > 0 {
				message += ", "
			}
			message += item
		}
	}

	if world.player.currentRoom.name == "комната" && itemsExist == false {
		message = "пустая комната"
	}

	if endText != "" {
		message += ", " + endText
	}
	return message + ". " + whereToGo()
}

// Выводит список комнат для перемещения.
func whereToGo() string {
	message := "можно пройти - "
	for i, path := range world.player.currentRoom.pathways {
		if i > 0 {
			message += ", "
		}
		message += path
	}
	return message
}

// Перемещает игрока.
func Move(destination string) string {
	if slices.Contains(world.player.currentRoom.pathways, destination) {
		if destination == "домой" {
			destination = "коридор"
		}
		if world.rooms[destination].unlocked == false {
			return "дверь закрыта"
		}
		world.player.currentRoom = world.rooms[destination]
		return world.player.currentRoom.description + " " + whereToGo()
	}
	return "нет пути в " + destination
}

// Добавляет предмет в инвентарь игрока.
func Take(targetItem string) string {
	if world.player.hasBackpack == false {
		return "некуда класть"
	}

	currentRoom := world.player.currentRoom
	for key, items := range currentRoom.items {
		for i, item := range items {
			if item == targetItem {
				world.player.inventory = append(world.player.inventory, item)
				currentRoom.items[key] = append(items[:i], items[i+1:]...)
				return "предмет добавлен в инвентарь: " + targetItem
			}
		}
	}
	return "нет такого"
}

// Экипирует и активирует предмет.
func Equip(targetItem string) string {
	if targetItem != "рюкзак" {
		return "нет такого"
	}

	currentRoom := world.player.currentRoom
	for place, items := range currentRoom.items {
		for i, item := range items {
			if item == targetItem {
				world.player.hasBackpack = true
				currentRoom.items[place] = append(items[:i], items[i+1:]...)
				return "вы надели: " + targetItem
			}
		}
	}
	return "нет такого"
}

// Применяет item к target.
func Use(item, target string) string {
	if slices.Contains(world.player.inventory, item) == false {
		return "нет предмета в инвентаре - " + item
	}

	if item == "ключи" && target == "дверь" {
		return useKeys()
	}

	return "не к чему применить"
}

// Использует ключи для открытия/закрытия двери.
func useKeys() string {
	connections := map[string]string{
		"коридор": "улица",
		"улица":   "коридор",
	}
	targetRoom, ok := connections[world.player.currentRoom.name]
	if !ok {
		return "не к чему применить"
	}

	if world.rooms[targetRoom].unlocked == false {
		world.rooms[targetRoom].unlocked = true
		return "дверь открыта"
	}
	world.rooms[targetRoom].unlocked = false
	return "дверь закрыта"
}
