package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
)

const (
	username = "" // 🔑 change this
	token    = "" // 🔑 generate with delete_repo + repo scope
)

type Repo struct {
	Name            string `json:"name"`
	HTMLURL         string `json:"html_url"`
	StargazersCount int    `json:"stargazers_count"`
	Fork            bool   `json:"fork"`
}

func main() {
	client := &http.Client{}
	repos := []Repo{}

	page := 1
	for {
		url := fmt.Sprintf("https://api.github.com/user/repos?per_page=100&page=%d", page)
		req, _ := http.NewRequest("GET", url, nil)
		req.SetBasicAuth(username, token)

		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("❌ Request error:", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			body, _ := ioutil.ReadAll(resp.Body)
			fmt.Printf("❌ GitHub API error: %d\n%s\n", resp.StatusCode, string(body))
			return
		}

		var pageRepos []Repo
		if err := json.NewDecoder(resp.Body).Decode(&pageRepos); err != nil {
			fmt.Println("❌ JSON decode error:", err)
			return
		}

		if len(pageRepos) == 0 {
			break
		}

		repos = append(repos, pageRepos...)
		page++
	}

	fmt.Printf("✅ Found %d repos total\n", len(repos))

	// Filter unstarred
	unstarred := []Repo{}
	for _, r := range repos {
		if r.StargazersCount == 0 {
			unstarred = append(unstarred, r)
		}
	}

	if len(unstarred) == 0 {
		fmt.Println("🎉 No unstarred repos found.")
		return
	}

	fmt.Printf("Found %d unstarred repos:\n", len(unstarred))
	for _, r := range unstarred {
		fmt.Printf("- %s (%s)\n", r.Name, r.HTMLURL)
	}

	// Confirm
	fmt.Print("\n❗ Do you really want to delete ALL these repos? (yes/no): ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	if input != "yes" {
		fmt.Println("❌ Aborted. No repos deleted.")
		return
	}

	// Delete
	for _, r := range unstarred {
		delURL := fmt.Sprintf("https://api.github.com/repos/%s/%s", username, r.Name)
		req, _ := http.NewRequest("DELETE", delURL, nil)
		req.SetBasicAuth(username, token)

		res, err := client.Do(req)
		if err != nil {
			fmt.Printf("⚠️ Error deleting %s: %v\n", r.Name, err)
			continue
		}
		if res.StatusCode == 204 {
			fmt.Printf("✅ Deleted %s\n", r.Name)
		} else {
			body, _ := ioutil.ReadAll(res.Body)
			fmt.Printf("⚠️ Failed to delete %s → %d %s\n", r.Name, res.StatusCode, string(body))
		}
		res.Body.Close()
	}
}
