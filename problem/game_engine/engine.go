package engine

import (
	"context"
	"fmt"
	"log"
	"time"
)

// define engine rule
// engine will listen from a channel regarding user input
// engine will pick first winner who has answer yes
// engine will return the result to the channels for the winner.

type Engine struct {
	InputChan   <-chan BidInput
	ResChanApi  chan Result
	ResChanMain chan Result
}

type BidInput struct {
	UserID int  `json:"id"`
	Answer bool `json:"answer"`
}

type BidResult struct {
	UserID int  `json:"id"`
	GotBid bool `json:"got_bid"`
}

type Result struct {
	UserID  int
	FoundAt time.Time
}

func NewEngine(inputChan chan BidInput, resChan1, resChan2 chan Result) *Engine {
	return &Engine{
		InputChan:   inputChan,
		ResChanApi:  resChan1,
		ResChanMain: resChan2,
	}
}

// errChan to handle error and not block the server
func (e *Engine) FindWinner(ctx context.Context, errChan chan error) {
	// TODO create global variable to handle multiple engine selection logic as well
	// listen for input
	defer close(errChan)
	for {
		select {
		case <-ctx.Done():
			errChan <- fmt.Errorf("closing engine due to context cancellation")
			return
		case in := <-e.InputChan:
			// logic to determine the winner
			log.Println("determining winner for id: ", in.UserID)
			if isUserWinner(in) {
				// TODO handle channel close scenario with select statement
				e.ResChanApi <- Result{
					UserID:  in.UserID,
					FoundAt: time.Now(),
				}
				e.ResChanMain <- Result{
					UserID:  in.UserID,
					FoundAt: time.Now(),
				}
				return
			}
		}
	}
}

func isUserWinner(userInput BidInput) bool {
	return userInput.Answer
}
