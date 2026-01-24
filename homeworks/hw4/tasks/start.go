package tasks

import (
	"fmt"
	"strconv"
	"strings"

	tgbotapi "github.com/skinass/telegram-bot-api/v5"
)

func (tm *TaskManager) UpdateUserChat(username string, chatID int64) {
	tm.mutex.Lock()
	defer tm.mutex.Unlock()
	tm.userChats[username] = chatID
}

func HandleCommand(taskManager *TaskManager, message *tgbotapi.Message) map[int64]string {

	taskManager.UpdateUserChat(message.From.UserName, message.Chat.ID)
	messages := make(map[int64]string)

	command := message.Text

	parts := strings.SplitN(command, " ", 2)
	if len(parts) == 0 {
		messages[message.Chat.ID] = "Неизвестная команда"
		return messages
	}

	cmd := parts[0]
	switch {
	case cmd == "/start":
		messages[message.Chat.ID] = startMessage

	case cmd == "/new":
		if len(parts) != 2 {
			messages[message.Chat.ID] = "Неверный формат команды: /new <название задачи>"
			return messages
		}

		task := taskManager.CreateTask(parts[1], message.From.UserName)
		messages[message.Chat.ID] = fmt.Sprintf("Задача \"%s\" создана, id=%d", task.Title, task.ID)

	case cmd == "/tasks":
		messages[message.Chat.ID] = taskManager.GetTasks(message.From.UserName)

	case cmd == "/my":
		messages[message.Chat.ID] = taskManager.GetMyTasks(message.From.UserName)

	case cmd == "/owner":
		messages[message.Chat.ID] = taskManager.GetOwnerTasks(message.From.UserName)

	case strings.HasPrefix(cmd, "/resolve_"):
		cmd = strings.TrimPrefix(cmd, "/resolve_")
		taskID, err := strconv.Atoi(cmd)
		if err != nil {
			messages[message.Chat.ID] = "Неверный формат команды: /resolve_<ID задачи>"
			return messages
		}

		userMessages := taskManager.ResolveTask(ID(taskID), message.From.UserName)
		for username, msg := range userMessages {
			messages[taskManager.GetUserChat(username)] = msg
		}

	case strings.HasPrefix(cmd, "/assign_"):
		cmd = strings.TrimPrefix(cmd, "/assign_")
		taskID, err := strconv.Atoi(cmd)
		if err != nil {
			messages[message.Chat.ID] = "Неверный формат команды: /assign_<ID задачи>"
			return messages
		}

		userMessages := taskManager.AssignTask(ID(taskID), message.From.UserName)
		for username, msg := range userMessages {
			messages[taskManager.GetUserChat(username)] = msg
		}

	case strings.HasPrefix(cmd, "/unassign_"):
		cmd = strings.TrimPrefix(cmd, "/unassign_")
		taskID, err := strconv.Atoi(cmd)
		if err != nil {
			messages[message.Chat.ID] = "Неверный формат команды: /unassign_<ID задачи>"
			return messages
		}

		userMessages := taskManager.UnassignTask(ID(taskID), message.From.UserName)
		for username, msg := range userMessages {
			messages[taskManager.GetUserChat(username)] = msg
		}

	default:
		messages[message.Chat.ID] = "Неизвестная команда"
	}

	return messages
}
