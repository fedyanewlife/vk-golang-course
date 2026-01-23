package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
)

var dataset = "dataset.xml"

func SearchServer(w http.ResponseWriter, r *http.Request) {
	// 1. Проверка AccessToken
	token := r.Header.Get("AccessToken")
	if token == "" {
		http.Error(w, "Missing AccessToken", http.StatusUnauthorized)
		return
	}

	// 2. Парсинг параметров запроса
	s, err := GetParams(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 3. Чтение и парсинг XML-файла
	users, err := Parse(dataset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 4. Фильтрация пользователей по Query
	filteredUsers := filterUsers(users, s.Query)

	// 5. Сортировка по OrderField и OrderBy
	err = sortUsers(filteredUsers, s.OrderField, s.OrderBy)
	if err != nil {
		if err.Error() == ErrorBadOrderField {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(SearchErrorResponse{Error: err.Error()})
		} else {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
		return
	}

	// 6. Применение Limit и Offset
	var result = []User{}
	start := s.Offset
	if start < len(filteredUsers) {
		end := min(start+s.Limit, len(filteredUsers))
		result = filteredUsers[start:end]
	}

	// 7. Формирование JSON-ответа
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func GetParams(r *http.Request) (*SearchRequest, error) {
	queryParams := r.URL.Query()
	var req *SearchRequest = &SearchRequest{}

	limit, err := strconv.Atoi(queryParams.Get("limit"))
	if err != nil {
		return nil, fmt.Errorf("limit must be integer")
	}
	req.Limit = limit

	offset, err := strconv.Atoi(queryParams.Get("offset"))
	if err != nil {
		return nil, fmt.Errorf("offset must be integer")
	}
	req.Offset = offset

	query := queryParams.Get("query")
	req.Query = query

	orderField := queryParams.Get("order_field")
	req.OrderField = orderField

	orderBy, err := strconv.Atoi(queryParams.Get("order_by"))
	if err != nil {
		return nil, fmt.Errorf("order_by must be integer")
	}
	req.OrderBy = orderBy

	return req, nil
}

type XMLUser struct {
	ID        int    `xml:"id"`
	FirstName string `xml:"first_name"`
	LastName  string `xml:"last_name"`
	Age       int    `xml:"age"`
	About     string `xml:"about"`
	Gender    string `xml:"gender"`
}

type XMLUsers struct {
	Users []XMLUser `xml:"row"`
}

func Parse(filename string) ([]User, error) {
	xmlUsers := &XMLUsers{}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("cannot open file: %v", err)
	}

	if err := xml.Unmarshal(data, xmlUsers); err != nil {
		return nil, fmt.Errorf("cannot parse data: %v", err)
	}

	users := make([]User, len(xmlUsers.Users))
	for i, user := range xmlUsers.Users {
		users[i] = User{
			ID:     user.ID,
			Name:   user.FirstName + " " + user.LastName,
			Age:    user.Age,
			About:  user.About,
			Gender: user.Gender,
		}
	}
	return users, nil
}

func filterUsers(users []User, query string) []User {
	if query == "" {
		return users
	}

	filteredUsers := make([]User, 0)
	query = strings.ToLower(query)

	for _, user := range users {
		if strings.Contains(strings.ToLower(user.Name), query) ||
			strings.Contains(strings.ToLower(user.About), query) {
			filteredUsers = append(filteredUsers, user)
		}
	}

	return filteredUsers
}

func sortUsers(users []User, orderField string, orderBy int) error {
	switch orderField {
	case "ID", "Age", "Name", "":
	default:
		return fmt.Errorf(ErrorBadOrderField)
	}

	switch orderBy {
	case 0:
		return nil
	case -1, 1:
		sort.Slice(users, func(i, j int) bool {
			switch orderField {
			case "ID":
				if orderBy == 1 {
					return users[i].ID < users[j].ID
				}
				return users[i].ID > users[j].ID
			case "Age":
				if orderBy == 1 {
					return users[i].Age < users[j].Age
				}
				return users[i].Age > users[j].Age
			case "Name", "":
				if orderBy == 1 {
					return users[i].Name < users[j].Name
				}
				return users[i].Name > users[j].Name
			default:
				return false
			}

		})
		return nil
	default:
		return fmt.Errorf("OrderBy invalid")
	}
}
