package tasks

import "sync"

type ID int64
type Task struct {
	ID        ID
	Title     string
	Creator   string
	Assignee  string
	Completed bool
}

type TaskManager struct {
	mutex     sync.RWMutex
	nextID    ID
	tasks     []Task
	userChats map[string]int64
}

func NewTaskManager() *TaskManager {
	return &TaskManager{
		nextID:    1,
		tasks:     make([]Task, 0),
		userChats: make(map[string]int64),
	}
}

func (tm *TaskManager) GetUserChat(username string) int64 {
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()
	return tm.userChats[username]
}

const (
	NoAssign   = false
	WithAssign = true
)

var (
	startMessage = `Доступные команды:
/new <название задачи> - создать задачу
/tasks - список всех задач
/my - мои задачи
/owner - задачи, которые я создал
/assign_<id> - назначить задачу на себя
/unassign_<id> - снять задачу с себя
/resolve_<id> - выполнить задачу`
)
