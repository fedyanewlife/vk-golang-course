package tasks

import (
	"fmt"
	"strings"
)

// Функция создаёт новую задачу по названию и возвращает её
func (tm *TaskManager) CreateTask(title string, username string) Task {
	tm.mutex.Lock()
	defer tm.mutex.Unlock()

	newTask := Task{
		ID:        tm.nextID,
		Title:     title,
		Creator:   username,
		Assignee:  "",
		Completed: false,
	}

	tm.tasks = append(tm.tasks, newTask)
	tm.nextID++

	return newTask
}

// Функция возвращает задачи, удовлетворяющие условию (фильтру)
func (tm *TaskManager) getTasks(filter func(Task) bool) []Task {
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	tasks := make([]Task, 0, len(tm.tasks))
	for _, task := range tm.tasks {
		if filter(task) {
			tasks = append(tasks, task)
		}
	}

	return tasks
}

// Функция форматирует вывод задач
//
// assign - это флаг вывода информации об assignees
func (tm *TaskManager) formatTasks(tasks []Task, username string, assign bool) string {
	if len(tasks) == 0 {
		return "Нет задач"
	}

	var message strings.Builder
	for _, task := range tasks {
		fmt.Fprintf(&message, "%d. %s by @%s\n", task.ID, task.Title, task.Creator)

		switch task.Assignee {
		case "":
			fmt.Fprintf(&message, "/assign_%d\n", task.ID)
		case username:
			if assign {
				fmt.Fprint(&message, "assignee: я\n")
			}
			fmt.Fprintf(&message, "/unassign_%d /resolve_%d\n", task.ID, task.ID)
		default:
			if assign {
				fmt.Fprintf(&message, "assignee: @%s\n", task.Assignee)
			}
		}
		fmt.Fprint(&message, "\n")
	}

	return strings.TrimSpace(message.String())
}

// Функция возвращает все активные задачи
func (tm *TaskManager) GetTasks(username string) string {
	filter := func(t Task) bool {
		return t.Completed == false
	}
	activeTasks := tm.getTasks(filter)
	return tm.formatTasks(activeTasks, username, WithAssign)
}

// Функция возвращает активные задачи, назначенные на пользователя
func (tm *TaskManager) GetMyTasks(username string) string {
	filter := func(t Task) bool {
		return t.Completed == false && t.Assignee == username
	}
	myTasks := tm.getTasks(filter)
	return tm.formatTasks(myTasks, username, NoAssign)

}

// Функция возвращает активные задачи, созданные пользователем
func (tm *TaskManager) GetOwnerTasks(username string) string {
	filter := func(t Task) bool {
		return t.Completed == false && t.Creator == username
	}
	ownedTasks := tm.getTasks(filter)
	return tm.formatTasks(ownedTasks, username, NoAssign)
}

// Функция назначает задачу пользователю и возвращает список сообщений
func (tm *TaskManager) AssignTask(taskID ID, newAssignee string) map[string]string {
	tm.mutex.Lock()
	defer tm.mutex.Unlock()

	messages := make(map[string]string)

	for i, task := range tm.tasks {
		if task.ID == taskID && task.Completed == false {
			oldAssignee := task.Assignee
			tm.tasks[i].Assignee = newAssignee

			if oldAssignee != "" {
				messages[oldAssignee] = fmt.Sprintf("Задача \"%s\" назначена на @%s",
					task.Title, newAssignee)
			} else {
				messages[task.Creator] = fmt.Sprintf("Задача \"%s\" назначена на @%s",
					task.Title, newAssignee)
			}

			messages[newAssignee] = fmt.Sprintf("Задача \"%s\" назначена на вас",
				task.Title)

			return messages
		}
	}

	messages[newAssignee] = "Задача не найдена"
	return messages
}

func (tm *TaskManager) UnassignTask(taskID ID, assigner string) map[string]string {
	tm.mutex.Lock()
	defer tm.mutex.Unlock()

	messages := make(map[string]string)

	for i, task := range tm.tasks {
		if task.ID == taskID && task.Completed == false {
			if task.Assignee != assigner {
				messages[assigner] = "Задача не на вас"
				return messages
			}

			tm.tasks[i].Assignee = ""

			messages[task.Creator] = fmt.Sprintf("Задача \"%s\" осталась без исполнителя",
				task.Title)
			messages[assigner] = "Принято"

			return messages
		}
	}

	messages[assigner] = "Задача не найдена"
	return messages
}

func (tm *TaskManager) ResolveTask(taskID ID, resolver string) map[string]string {
	tm.mutex.Lock()
	defer tm.mutex.Unlock()

	messages := make(map[string]string)

	for i, task := range tm.tasks {
		if task.ID == taskID && task.Completed == false {
			if task.Assignee != resolver {
				messages[resolver] = "Задача не на вас"
				return messages
			}

			tm.tasks[i].Completed = true

			messages[task.Creator] = fmt.Sprintf("Задача \"%s\" выполнена @%s", task.Title, resolver)
			messages[resolver] = fmt.Sprintf("Задача \"%s\" выполнена", task.Title)

			return messages
		}
	}

	messages[resolver] = "Задача не найдена"
	return messages
}
