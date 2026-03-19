package main

import (
	"context"
	"log"
	"sync"
	"time"

	apiserver "example.com/game_engine/API_Server"
	engine "example.com/game_engine/game_engine"
	mockusers "example.com/game_engine/mock_users"
)

func main() {
	// start api server
	ctx := context.Background()

	engineInputChan := make(chan engine.BidInput, 1000)
	resChanApi := make(chan engine.Result, 1)
	resChanMain := make(chan engine.Result, 1)

	mu := new(sync.Mutex)

	apiServer := apiserver.NewApiProvider(engineInputChan, mu, resChanApi)

	var wg = new(sync.WaitGroup)
	var serverWG = new(sync.WaitGroup)

	// create a go routine to handle server
	// TODO add gradual shutdown here
	var startAt = time.Now()
	serverWG.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		if err := apiServer.Start(ctx,"localhost", "8080"); err != nil {
			log.Printf("error from server: %w\n", err)
		}
	}(serverWG)

	// start the engine
	gameEngine := engine.NewEngine(engineInputChan, resChanApi, resChanMain)
	errChan := make(chan error, 5)

	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		log.Println("staring game engine server")
		gameEngine.FindWinner(ctx, errChan)
	}(wg)

	// intiate 1000 api request\
	createClient(ctx, wg)

	// listen for winner
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		apiServer.ReturnResult(ctx, startAt)
	}(wg)

	var winner engine.Result
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		winner = <-resChanMain
	}(wg)

	// add waitgroup
	wg.Wait()

	mu.Lock()
	log.Printf("api matrix : total correct answer submitted : %d, total wrong answer submitted : %d\n", apiServer.ApiMatrix.TotalCorrectAnswer, apiServer.ApiMatrix.TotalWrongAnswer)
	log.Printf("WINNER IS : %d\n Found in %s", winner.UserID, winner.FoundAt.Sub(startAt).String())
	mu.Unlock()

	serverWG.Wait()
}

func createClient(ctx context.Context, wg *sync.WaitGroup) {
	for i := 1; i <= 1000; i++ {
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			client := mockusers.NewUser(i)

			client.SubmitAnswer(ctx, "http://localhost:8080/submit")
		}(wg)
	}
}
