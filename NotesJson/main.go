package main

import (
	"Notesapp/note"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	title, content := getNoteData()

	userNote, err := note.New(title, content)
	if err != nil {
		fmt.Println(err)
		return
	}
	userNote.Display()
	err = userNote.Save()
	if err != nil {
		fmt.Println("Saving the note failed")
		return
	}
	fmt.Println("Saving the note succeeded!")
}

func getNoteData() (string, string) {
	title := getUserinput("Enter the title of the note: ")
	content := getUserinput("Enter the content of the note: ")
	return title, content
}

func getUserinput(promptText string) string {
	fmt.Print(promptText)
	// this can't be used for long inputs multi spaced words so alternative option
	//var value string
	//fmt.Scanln(&value)

	//Use Scanln for one short word and bufio.Reader for full lines or long text.
	reader := bufio.NewReader(os.Stdin) // use os for terminal input

	text, err := reader.ReadString('\n')
	// 'this tell that read upto the line end '
	if err != nil {
		return ""
	}
	// this trims the last part of the string which includes this characters n and r
	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")
	return text
}
