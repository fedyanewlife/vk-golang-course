package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

type TestCase struct {
	Name           string
	ServerBehavior func(w http.ResponseWriter, r *http.Request) // Как ведёт себя сервер-заглушка
	Request        SearchRequest
	ExpectedError  string // Ожидаемая ошибка (или пустая строка если нет ошибки)
}

var testCasesFindUsers = []struct {
	Name           string
	ServerBehavior func(w http.ResponseWriter, r *http.Request) // Как ведёт себя сервер-заглушка
	Request        SearchRequest
	ExpectedError  string
}{
	{
		Name: "Success response",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			users := []User{
				{
					ID:     1,
					Name:   "Test User",
					Age:    25,
					About:  "Test",
					Gender: "male",
				},
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(users)
		},
		Request: SearchRequest{
			Limit:  5,
			Offset: 0,
		},
		ExpectedError: "",
	},
	{
		Name: "Invalid limit",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
		},
		Request: SearchRequest{
			Limit: -1,
		},
		ExpectedError: "limit must be > 0",
	},
	{
		Name: "Invalid offset",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
		},
		Request: SearchRequest{
			Offset: -1,
		},
		ExpectedError: "offset must be > 0",
	},
	{
		Name: "Unauthorized error",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		},
		Request: SearchRequest{
			Limit: 5,
		},
		ExpectedError: "bad AccessToken",
	},
	{
		Name: "SearchServer fatal error",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		},
		Request:       SearchRequest{},
		ExpectedError: "SearchServer fatal error",
	},
	{
		Name: "OrderField error",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(SearchErrorResponse{
				Error: ErrorBadOrderField,
			})
		},
		Request: SearchRequest{
			Limit:      5,
			OrderField: "?",
		},
		ExpectedError: "OrderFeld ? invalid",
	},
	{
		Name: "Unknown bad request error",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(SearchErrorResponse{
				Error: "unknown",
			})
		},
		Request:       SearchRequest{},
		ExpectedError: "unknown bad request error: unknown",
	},
	{
		Name: "Limit greater than 25",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			users := make([]User, 26)
			for i := range 26 {
				users[i] = User{ID: i, Name: "User"}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(users)
		},
		Request: SearchRequest{
			Limit: 26,
		},
		ExpectedError: "",
	},
	{
		Name: "Timeout error",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(2 * time.Second)
		},
		Request:       SearchRequest{},
		ExpectedError: "timeout for limit=1&offset=0&order_by=0&order_field=&query=",
	},
	{
		Name: "Bad JSON in error response",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "bad request`))
		},
		Request:       SearchRequest{},
		ExpectedError: "cant unpack error json: unexpected end of JSON input",
	},
	{
		Name: "Bad JSON in success response",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`[{"id": 1, "name": "test"`))
		},
		Request: SearchRequest{
			Limit: 5,
		},
		ExpectedError: "cant unpack result json: unexpected end of JSON input",
	},
	{
		Name: "NextPage true",
		ServerBehavior: func(w http.ResponseWriter, r *http.Request) {
			users := make([]User, 26)
			for i := range 26 {
				users[i] = User{ID: i, Name: "User"}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(users)
		},
		Request: SearchRequest{
			Limit: 25, // Client увеличит до 26
		},
		ExpectedError: "",
	},
}

func TestFindUsers(t *testing.T) {
	for _, tc := range testCasesFindUsers {
		t.Run(tc.Name, func(t *testing.T) {
			// Создаём сервер-заглушку с нужным поведением
			ts := httptest.NewServer(http.HandlerFunc(tc.ServerBehavior))
			defer ts.Close()

			client := &SearchClient{
				URL:         ts.URL,
				AccessToken: "test_token",
			}

			_, err := client.FindUsers(tc.Request)

			// Проверяем ошибку согласно новому формату
			if tc.ExpectedError == "" && err != nil {
				t.Errorf("Не ожидалась ошибка, но получили: %v", err)
			}
			if tc.ExpectedError != "" {
				if err == nil {
					t.Errorf("Ожидалась ошибка '%s', но получили nil", tc.ExpectedError)
				} else if err.Error() != tc.ExpectedError {
					t.Errorf("Ожидалась ошибка '%s', но получили: %v", tc.ExpectedError, err)
				}
			}
		})
	}
}

var testCasesSearchServer = []struct {
	name           string
	url            string
	token          string
	expectedStatus int
}{
	{
		name:           "Success search",
		url:            "?limit=5&offset=0&query=Boyd&order_field=Name&order_by=0",
		token:          "valid_token",
		expectedStatus: http.StatusOK,
	},
	{
		name:           "Missing token",
		url:            "?limit=5&offset=0&order_field=Name&order_by=0",
		token:          "",
		expectedStatus: http.StatusUnauthorized,
	},
	{
		name:           "Invalid OrderField",
		url:            "?limit=5&offset=0&order_field=InvalidField&order_by=0",
		token:          "valid_token",
		expectedStatus: http.StatusBadRequest,
	},
	{
		name:           "Empty query",
		url:            "?limit=5&offset=0&order_field=Name&order_by=0",
		token:          "valid_token",
		expectedStatus: http.StatusOK,
	},
	{
		name:           "Sort by Name",
		url:            "?limit=5&offset=0&order_field=Name&order_by=1",
		token:          "valid_token",
		expectedStatus: http.StatusOK,
	},
	{
		name:           "Invalid offset",
		url:            "?limit=5&offset=invalid&order_field=Name&order_by=0",
		token:          "valid_token",
		expectedStatus: http.StatusBadRequest,
	},
	{
		name:           "Invalid order_by",
		url:            "?limit=5&offset=0&order_field=Name&order_by=invalid",
		token:          "valid_token",
		expectedStatus: http.StatusBadRequest,
	},
	{
		name:           "Sort by ID asc",
		url:            "?limit=5&offset=0&order_field=ID&order_by=1",
		token:          "valid_token",
		expectedStatus: http.StatusOK,
	},
	{
		name:           "Sort by ID desc",
		url:            "?limit=5&offset=0&order_field=ID&order_by=-1",
		token:          "valid_token",
		expectedStatus: http.StatusOK,
	},
	{
		name:           "Sort by Age asc",
		url:            "?limit=5&offset=0&order_field=Age&order_by=1",
		token:          "valid_token",
		expectedStatus: http.StatusOK,
	},
	{
		name:           "Sort by Age desc",
		url:            "?limit=5&offset=0&order_field=Age&order_by=-1",
		token:          "valid_token",
		expectedStatus: http.StatusOK,
	},
	{
		name:           "Sort by Name desc",
		url:            "?limit=5&offset=0&order_field=Name&order_by=-1",
		token:          "valid_token",
		expectedStatus: http.StatusOK,
	},
	{
		name:           "Invalid limit",
		url:            "?limit=limit&offset=0&order_field=Age&order_by=0",
		token:          "valid_token",
		expectedStatus: http.StatusBadRequest,
	},
}

func TestSearchServer(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()

	for _, tc := range testCasesSearchServer {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", ts.URL+tc.url, nil)
			if tc.token != "" {
				req.Header.Set("AccessToken", tc.token)
			}

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d", tc.expectedStatus, resp.StatusCode)
			}
		})
	}
}

func TestSearchServer_FileNotFound(t *testing.T) {
	originalDataset := dataset
	dataset = "non_existent_file.xml" // Меняем на несуществующий файл
	defer func() { dataset = originalDataset }()

	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()

	req, _ := http.NewRequest("GET", ts.URL+"?limit=5&offset=0&order_field=Name&order_by=0", nil)
	req.Header.Set("AccessToken", "valid_token")

	resp, _ := http.DefaultClient.Do(req)
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", resp.StatusCode)
	}
}

func TestSearchServer_InvalidXML(t *testing.T) {
	originalDataset := dataset
	// Создаём временный файл с некорректным XML
	tmpfile, _ := os.CreateTemp("", "test*.xml")
	tmpfile.WriteString("invalid xml content")
	tmpfile.Close()
	dataset = tmpfile.Name()
	defer func() {
		dataset = originalDataset
		os.Remove(tmpfile.Name())
	}()

	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()

	req, _ := http.NewRequest("GET", ts.URL+"?limit=5&offset=0&order_field=Name&order_by=0", nil)
	req.Header.Set("AccessToken", "valid_token")

	resp, _ := http.DefaultClient.Do(req)
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", resp.StatusCode)
	}
}
