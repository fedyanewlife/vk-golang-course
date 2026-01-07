package main

import (
	"bufio"
	"os"
	"slices"
	"sort"
	"strings"
)

type World struct {
	rooms  map[string]*Room
	player *Player
}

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

var world *World

func main() {
	initGame()

	println("=== Текстовая игра MUD ===")
	println("Доступные команды: осмотреться, идти [комната], взять [предмет], надеть [предмет], применить [предмет] [цель]")
	println("Для выхода введите 'выход'")
	println("---------------------------")

	reader := bufio.NewReader(os.Stdin)

	for {
		print("> ")

		command, _ := reader.ReadString('\n')
		command = strings.TrimSpace(command)

		if command == "выход" {
			break
		}

		result := handleCommand(command)
		println(result)
		println("---")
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

func handleCommand(command string) string {
	parts := strings.Split(command, " ")

	if len(parts) == 0 {
		return "неизвестная команда"
	}

	switch cmd := parts[0]; cmd {
	case "осмотреться":
		if len(parts) != 1 {
			return "неизвестная команда"
		}
		return Look()
	case "идти":
		if len(parts) != 2 {
			return "неизвестная команда"
		}
		return Move(parts[1])
	case "взять":
		if len(parts) != 2 {
			return "неизвестная команда"
		}
		return Take(parts[1])
	case "надеть":
		if len(parts) != 2 {
			return "неизвестная команда"
		}
		return Wear(parts[1])
	case "применить":
		if len(parts) != 3 {
			return "неизвестная команда"
		}
		return Use(parts[1], parts[2])
	default:
		return "неизвестная команда"
	}
}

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

func lookItems(start, end string) string {
	message := start
	exists := false

	// Сортируем ключи по алфавиту
	places := make([]string, 0, len(world.player.currentRoom.items))
	for place := range world.player.currentRoom.items {
		places = append(places, place)
	}
	sort.Strings(places)

	for _, place := range places {
		items := world.player.currentRoom.items[place]
		if len(items) > 0 {
			if exists == false {
				exists = true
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

	if world.player.currentRoom.name == "комната" && exists == false {
		message += "пустая комната"
	}
	// message += end
	if message != start {
		if end != "" {
			message += ", " + end
		}
		message += ". "
	}
	return message + Where()
}

func Where() string {
	currentRoom := world.player.currentRoom

	message := "можно пройти - "
	for i, path := range currentRoom.pathways {
		if i > 0 {
			message += ", "
		}
		message += path
	}

	return message
}

func Move(destination string) string {
	// currentRoom := world.player.currentRoom
	if slices.Contains(world.player.currentRoom.pathways, destination) {
		if destination == "домой" {
			destination = "коридор"
			// world.player.currentRoom = world.rooms["коридор"]
		}
		if world.rooms[destination].unlocked == false {
			return "дверь закрыта"
		}
		world.player.currentRoom = world.rooms[destination]
		return world.player.currentRoom.description + " " + Where()
	}
	return "нет пути в " + destination
}

func Take(targetItem string) string {
	if targetItem == "рюкзак" {
		return Wear(targetItem)
	}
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

func Use(item, target string) string {
	if slices.Contains(world.player.inventory, item) == false {
		return "нет предмета в инвентаре - " + item
	}
	switch item {
	case "ключи":
		if target == "дверь" {
			switch world.player.currentRoom.name {
			case "улица":
				return door("коридор")
			case "коридор":
				return door("улица")
			}
		}
	}
	return "не к чему применить"
}

func door(path string) string {
	// door := world.rooms[path].unlocked
	if world.rooms[path].unlocked == false {
		world.rooms[path].unlocked = true
		return "дверь открыта"
	}
	world.rooms[path].unlocked = false
	return "дверь закрыта"
}

func Wear(targetItem string) string {
	switch targetItem {
	case "рюкзак":
		currentRoom := world.player.currentRoom
		for key, items := range currentRoom.items {
			for i, item := range items {
				if item == targetItem {
					world.player.hasBackpack = true
					currentRoom.items[key] = append(items[:i], items[i+1:]...)
					return "вы надели: " + targetItem
				}
			}
		}
	}
	return "нет такого"
}
