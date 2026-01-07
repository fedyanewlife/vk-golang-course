package main

import (
	"fmt"
	"sort"
	"sync"
)

// Параллельно запускает пайплайн из функций cmd:
// SelectUsers, SelectMessages, CheckSpam, CombineResults.
func RunPipeline(cmds ...cmd) {
	if len(cmds) == 0 {
		return
	}

	var wg sync.WaitGroup
	channels := make([]chan interface{}, len(cmds)+1)
	for i := range channels {
		channels[i] = make(chan interface{})
	}

	for i, command := range cmds {
		wg.Add(1)
		go func(i int, cmd cmd) {
			defer wg.Done()
			defer close(channels[i+1])
			cmd(channels[i], channels[i+1])
		}(i, command)
	}
	wg.Wait()
}

// Параллельно выполняет GetUser через emails в in
// и возвращает уникальных пользователей в out.
func SelectUsers(in, out chan interface{}) {
	seen := make(map[uint64]bool)
	var mu sync.Mutex
	var wg sync.WaitGroup

	getUsers := func(email string) {
		wg.Add(1)
		go func() {
			defer wg.Done()

			user := GetUser(email)

			mu.Lock()
			if !seen[user.ID] {
				seen[user.ID] = true
				out <- user
			}
			mu.Unlock()
		}()
	}

	for emailInterface := range in {
		getUsers(emailInterface.(string))
	}
	wg.Wait()
}

// Параллельно выполняет GetMessages с поддержкой батчей
// через users в in и возвращает msgID в out.
func SelectMessages(in, out chan interface{}) {
	batch := make([]User, 0, GetMessagesMaxUsersBatch)
	var wg sync.WaitGroup

	sendBatch := func(users []User) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			msgIDs, _ := GetMessages(users...)

			for _, msgID := range msgIDs {
				out <- msgID
			}
		}()
	}

	for userInterface := range in {
		batch = append(batch, userInterface.(User))

		if len(batch) == GetMessagesMaxUsersBatch {
			sendBatch(batch)
			batch = make([]User, 0, GetMessagesMaxUsersBatch)
		}
	}
	if len(batch) > 0 {
		sendBatch(batch)
	}
	wg.Wait()
}

// Параллельно выполняет HasSpam с защитой от брута
// через MsgID в in и возвращает MsgData в out.
func CheckSpam(in, out chan interface{}) {
	semaphore := make(chan struct{}, HasSpamMaxAsyncRequests)
	var wg sync.WaitGroup

	checkSpam := func(id MsgID) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			hasSpam, _ := HasSpam(id)

			out <- MsgData{
				ID:      id,
				HasSpam: hasSpam,
			}
		}()
	}

	for msgIDInterface := range in {
		checkSpam(msgIDInterface.(MsgID))
	}
	wg.Wait()
}

// Ожидает все MsgData в in, сортирует по наличию спама и MsgID,
// а затем выводит строку в формате "<has_spam> <msg_id>" в out.
func CombineResults(in, out chan interface{}) {
	var results []MsgData
	for msgDataInterface := range in {
		results = append(results, msgDataInterface.(MsgData))
	}

	// Сначала идут письма со спамом, потом без спама
	sort.Slice(results, func(i, j int) bool {
		if results[i].HasSpam != results[j].HasSpam {
			return results[i].HasSpam && !results[j].HasSpam
		}
		return results[i].ID < results[j].ID
	})

	for _, result := range results {
		out <- fmt.Sprintf("%t %d", result.HasSpam, result.ID)
	}
}
