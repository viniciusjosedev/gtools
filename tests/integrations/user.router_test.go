package integrations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gtools/api"
	"net/http/httptest"
	"testing"
)

func TestUserRouter(t *testing.T) {
	app := api.SetupApi()

	fmt.Println("passou aqui")
	fmt.Println(app)

	reqBody := make(map[string]string)

	reqBody["name"] = "test"
	reqBody["email"] = "test@gmail.com"
	reqBody["password"] = "12345678"

	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/user", bytes.NewBuffer(body))
	res := httptest.NewRecorder()

	app.ServeHTTP(res, req)

	var response any

	json.NewDecoder(res.Body).Decode(&response)

	fmt.Println(response)

	if res.Result().StatusCode != 201 {
		t.Fatalf("é diferente %s", res.Result().Status)
	} else {
		fmt.Println("é igual")
	}

}
