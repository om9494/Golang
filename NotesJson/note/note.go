package note

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Note struct {
	// Always use the struct tags for json or any refernces tags are like they will be replaces with actuals words of structs
	Title     string    `json: "Title"`
	Content   string    `json: "Content`
	CreatedAt time.Time `json: created_at`
}

func (note Note) Display() {
	fmt.Printf("Your note Titled %v has the following Content:\n\n %v", note.Title, note.Content)
	fmt.Println("\n")
}
func (note Note) Save() error {
	fileName := strings.ReplaceAll(note.Title, " ", "_")
	fileName = strings.ToLower(fileName) + ".json"

	json, err := json.Marshal(note)
	// this marshal function may give error for the fields that are not public to toher packages so make it capital letters and make it public
	if err != nil {
		return err
	}
	// 0644 is a files permission which allows user rw and other read
	return os.WriteFile(fileName, json, 0644)

}
func New(Title, Content string) (Note, error) {
	if Title == "" || Content == "" {
		return Note{}, errors.New("invalid input")
	}

	return Note{
		Title:     Title,
		Content:   Content,
		CreatedAt: time.Now(),
	}, nil
}
