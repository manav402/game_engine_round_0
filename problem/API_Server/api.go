package apiserver

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	engine "example.com/game_engine/game_engine"
)

type ApiProvider struct {
	// will have a channel to notify back to engine
	reqChan          chan<- engine.BidInput
	engineResChan    chan engine.Result
	ApiMatrix        ApiMatrix
	matrixMutex      *sync.Mutex
	resultNotifier   map[int]chan engine.Result
	resNotifierMutex *sync.Mutex
}

type ApiMatrix struct {
	TotalCorrectAnswer int
	TotalWrongAnswer   int
}

func NewApiProvider(inputChan chan<- engine.BidInput, matrixMutex *sync.Mutex, engineResChan chan engine.Result) *ApiProvider {
	return &ApiProvider{
		reqChan:          inputChan,
		ApiMatrix:        ApiMatrix{},
		engineResChan:    engineResChan,
		matrixMutex:      matrixMutex,
		resNotifierMutex: new(sync.Mutex),
		resultNotifier:   make(map[int]chan engine.Result),
	}
}

var resultNotifier map[int]chan engine.Result = make(map[int]chan engine.Result)

func (p *ApiProvider) HandleSubmit(w http.ResponseWriter, r *http.Request) {

	// parse the request body
	// ask engine for result
	// return back to end user for the result
	defer r.Body.Close()

	rb, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Printf("got error parsing request body for the api as %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	var input engine.BidInput
	err = json.Unmarshal(rb, &input)
	if err != nil {
		fmt.Printf("error unmarshaling request body from the api %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	log.Printf("got request from the user: %d\n", input.UserID)
	p.PopulateMatrix(input)

	// TODO handle concurrency and graceful shutdown
	// move this to request to game engine

	select {
	case p.reqChan <- input:
		log.Printf("submitted your answer to the server: %d", input.UserID)
	default:
		log.Printf("failed to submit your request server is full: %d", input.UserID)
	}

	var wg = new(sync.WaitGroup)
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		p.ListenForResponse(r.Context(), input.UserID, w)
	}(wg)

	wg.Wait()
}

func (p *ApiProvider) setupRoute() *http.ServeMux {
	router := &http.ServeMux{}

	submitHandler := p.HandleSubmit

	router.HandleFunc("POST /submit", submitHandler)

	return router
}

// TODO handle graceful shutdown as well
func (p *ApiProvider) Start(ctx context.Context,ip, port string) error {

	router := p.setupRoute()

	server := &http.Server{
		Addr: fmt.Sprintf("%s:%s", ip,port),
		Handler: router,
	}

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			fmt.Errorf("error starting the server: %w", err)
		}
	}()

	var shutdownChan = make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	<- shutdownChan

	err := server.Shutdown(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (p *ApiProvider) PopulateMatrix(reqBody engine.BidInput) {
	// acquire mutex
	defer p.matrixMutex.Unlock()
	p.matrixMutex.Lock()

	if reqBody.Answer {
		p.ApiMatrix.TotalCorrectAnswer++
		return
	}

	p.ApiMatrix.TotalWrongAnswer++
}

func (p *ApiProvider) PopulateResultChan(reqBody engine.BidInput) {
	defer p.resNotifierMutex.Unlock()
	p.resNotifierMutex.Lock()

	p.resultNotifier[reqBody.UserID] = make(chan engine.Result, 1)
}

func (p *ApiProvider) ListenForResponse(ctx context.Context, userID int, w http.ResponseWriter) {
	defer p.resNotifierMutex.Unlock()
	p.resNotifierMutex.Lock()

	ch := p.resultNotifier[userID]
	if ch == nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	select {
	case <-ctx.Done():
		w.WriteHeader(http.StatusRequestTimeout)
		return
	case res := <-ch:
		if res.UserID == userID {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Congratulation you got the bid !!!"))
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("better luck next time you didn't got the bid"))
	}
}

func (p *ApiProvider) ReturnResult(ctx context.Context, startAt time.Time) {
	select {
	case <-ctx.Done():
		return

	case winner := <-p.engineResChan:
		// matrix print
		defer p.resNotifierMutex.Unlock()
		p.resNotifierMutex.Lock()
		for _, c := range p.resultNotifier {
			c <- winner
		}
	}
}
