package misc

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var normalCharsWithNumbers = regexp.MustCompile(`[^\p{L}0-9_\s]`)
var normalChars = regexp.MustCompile(`[^\p{L}\s]`)

func FormatString(text string) string {
	text = normalChars.ReplaceAllString(text, "")
	return strings.Join(strings.Fields(text), " ")
}

func FormatStringWithNumbers(text string) string {
	text = normalCharsWithNumbers.ReplaceAllString(text, "")
	return strings.Join(strings.Fields(text), " ")
}

func NormalizeString(text string) string {
	return FormatString(strings.ToLower(text))
}

func NormalizeStringWithNumbers(text string) string {
	return FormatStringWithNumbers(strings.ToLower(text))
}

func CheckInCoords(currentCoord int, minCoord *int, maxCoord *int) bool {
	return (minCoord != nil && currentCoord < *minCoord) || (maxCoord != nil && currentCoord > *maxCoord)
}

func GetUserMinecraftUUID(playerName string) (string, error) {
	var target struct {
		ID string `json:"id"`
	}
	playerName = FormatStringWithNumbers(playerName)
	client := &http.Client{Timeout: 10 * time.Second}
	url := fmt.Sprintf("https://api.minecraftservices.com/minecraft/profile/lookup/name/%s", playerName)
	resp, err := client.Get(url)
	if err != nil {

		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("api error: %s", resp.Status)
	}
	err = json.NewDecoder(resp.Body).Decode(&target)
	if err != nil {
		return "", err
	}
	return target.ID, nil
}