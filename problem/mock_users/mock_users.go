package mockusers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"time"
)

// user struct
type User struct {
	ID int
}

// new method to initialize the user
func NewUser(id int) *User {
	return &User{
		ID: id,
	}
}

func pickRandomNumber() int {
	// answer capped from 10 to 1000
	return rand.IntN(990) + 10
}

func pickOneAnswer() bool {
	// if the picked number is even we will return answer as true else false.
	return pickRandomNumber() % 2 == 0
}

func (u *User) SubmitAnswer(ctx context.Context, URL string) error {
	// TODO: update the http client to use function scoped context and not the default one
	client := http.DefaultClient

	body := RequestBody{
		ID: u.ID,
		Answer: pickOneAnswer(),
	}

	reqBody,err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal user request body: %w for user ID: %d",err, u.ID)
	}

	byteReader := bytes.NewBuffer(reqBody)

	// adding random delay for network lag
	// delay time in ms
	delayTime := fmt.Sprintf("%dms", pickRandomNumber())
	delayDuration,err := time.ParseDuration(delayTime)
	if err != nil {
		return fmt.Errorf("failed to generate duration for user %d with err %w", u.ID, err)
	}


	// info log
	log.Printf("user id %d has picked answer %v and will hit api within %v time", u.ID, body.Answer,delayDuration.String())


	time.Sleep(delayDuration)

	// POST request to the url
	res,err := client.Post(URL, "application/json",byteReader)
	if err != nil {
		return fmt.Errorf("error sending result to server: %w for user ID: %d",err, u.ID)
	}

	// TODO: update with proper reading to not bloat memory chunk reading if possible
	resultBody,err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("failed to parse result body from the server: %w for user ID: %d", err, u.ID)
	}

	log.Println("got result body from the server", string(resultBody))

	return nil
}

type RequestBody struct {
	ID int `json:"id"`
	Answer bool `json:"answer"`  // true here refers to "yes" answer and false for "no" answer
}