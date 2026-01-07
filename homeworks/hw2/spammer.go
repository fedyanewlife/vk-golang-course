package main

import (
	"fmt"
	"sort"
	"sync"
)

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

func SelectUsers(in, out chan interface{}) {
	seen := make(map[uint64]bool)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for emailInterface := range in {
		wg.Add(1)
		go func(email string) {
			defer wg.Done()

			user := GetUser(email)

			mu.Lock()
			if !seen[user.ID] {
				seen[user.ID] = true
				mu.Unlock()
				out <- user
			} else {
				mu.Unlock()
			}
		}(emailInterface.(string))
	}

	wg.Wait()
}

func SelectMessages(in, out chan interface{}) {
	var batch []User
	var wg sync.WaitGroup

	sendBatch := func(users []User) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			msgIDs, err := GetMessages(users...)
			if err != nil {
				// Игнорирование ошибки
				return
			}

			for _, msgID := range msgIDs {
				out <- msgID
			}
		}()
	}

	for userInterface := range in {
		user := userInterface.(User)
		batch = append(batch, user)

		if len(batch) >= GetMessagesMaxUsersBatch {
			sendBatch(batch)
			batch = nil
		}
	}
	if len(batch) > 0 {
		sendBatch(batch)
	}

	wg.Wait()
}

func CheckSpam(in, out chan interface{}) {
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, HasSpamMaxAsyncRequests)

	for msgIDInterface := range in {
		msgID := msgIDInterface.(MsgID)

		wg.Add(1)
		go func(id MsgID) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			hasSpam, err := HasSpam(id)
			if err != nil {
				// Игнорирование ошибки
				return
			}

			out <- MsgData{
				ID:      id,
				HasSpam: hasSpam,
			}
		}(msgID)
	}

	wg.Wait()
}

func CombineResults(in, out chan interface{}) {
	var results []MsgData

	for msgDataInterface := range in {
		msgData := msgDataInterface.(MsgData)
		results = append(results, msgData)
	}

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
