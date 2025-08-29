package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func getUUID(username string) (*User, error) {
	url := fmt.Sprintf("https://api.mojang.com/users/profiles/minecraft/%s", username)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("username not found")
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func main() {
	jsonFlag := false
	args := []string{}

	// Parse args manually so --json can appear anywhere
	for _, arg := range os.Args[1:] {
		if arg == "--json" {
			jsonFlag = true
		} else {
			args = append(args, arg)
		}
	}

	if len(args) == 0 {
		fmt.Println("Usage: mineid [--json] <username1> [username2 ...]")
		os.Exit(1)
	}

	results := make(map[string]interface{})

	for _, username := range args {
		user, err := getUUID(username)
		if err != nil {
			results[username] = map[string]string{"error": "Not found"}
		} else {
			results[username] = map[string]string{
				"name": user.Name,
				"uuid": user.ID,
			}
		}
	}

	if jsonFlag {
		out, _ := json.MarshalIndent(results, "", "  ")
		fmt.Println(string(out))
	} else {
		for u, data := range results {
			if d, ok := data.(map[string]string); ok {
				if errMsg, exists := d["error"]; exists {
					fmt.Printf("%s: %s\n", u, errMsg)
				} else {
					fmt.Printf("%s: %s\n", d["name"], d["uuid"])
				}
			}
		}
	}
}

