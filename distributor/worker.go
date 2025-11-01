package distributor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"runtime/debug"
	"sync/atomic"
	"time"

	"github.com/onsi/godot/population"
)

type Worker struct {
	ctx               context.Context
	port              string
	running           *atomic.Bool
	statusRequestChan chan chan<- population.PopulationStatus
	drainTime         time.Duration
}

func NewWorker(ctx context.Context, port string, drainTime time.Duration) *Worker {
	return &Worker{
		ctx:               ctx,
		port:              port,
		running:           &atomic.Bool{},
		statusRequestChan: make(chan chan<- population.PopulationStatus, 1),
		drainTime:         drainTime,
	}
}

func (worker *Worker) Start() error {
	debug.SetGCPercent(-1)

	mux := http.NewServeMux()
	mux.HandleFunc("/run", worker.Run)
	mux.HandleFunc("/status", worker.Status)

	server := &http.Server{
		Addr:    ":" + worker.port,
		Handler: mux,
	}

	shutdownComplete := make(chan error)

	go func() {
		<-worker.ctx.Done()
		shutdownTimeoutCtx, _ := context.WithTimeoutCause(context.Background(), time.Second*60, fmt.Errorf("shutdown timeout elaspsed"))
		shutdownComplete <- server.Shutdown(shutdownTimeoutCtx)
	}()

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}

	err := <-shutdownComplete
	time.Sleep(worker.drainTime)
	return err
}

func (worker *Worker) Run(w http.ResponseWriter, r *http.Request) {
	var work Work
	err := json.NewDecoder(r.Body).Decode(&work)
	if err != nil {
		worker.LogError("error decoding JSON", err)
		w.WriteHeader(http.StatusBadRequest)
	}
	var p *population.Population
	if work.MarshaledPopulation == nil {
		p = population.NewPopulation(work.Parameters)
	} else {
		p, err = population.UnmarshalPopulation(work.MarshaledPopulation)
	}
	if err != nil {
		worker.LogError("error unmarshalling population", err)
		w.WriteHeader(http.StatusBadRequest)
	}
	worker.running.Store(true)
	p.Run(worker.ctx, worker.statusRequestChan, work.Config)
	marshaled, err := p.Marshal()
	result := Result{
		ExperimentName:      work.ExperimentName,
		Parameters:          work.Parameters,
		Result:              p.Result,
		MarshaledPopulation: marshaled,
	}
	worker.running.Store(false)
	if err != nil {
		worker.LogError("error marshalling result", err)
		w.WriteHeader(http.StatusBadRequest)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
	runtime.GC()
}

func (worker *Worker) Status(w http.ResponseWriter, r *http.Request) {
	if !worker.running.Load() {
		//to avoid waiting if we aren't running
		w.WriteHeader(http.StatusGone)
		return
	}

	statusChan := make(chan population.PopulationStatus, 1)
	worker.statusRequestChan <- statusChan
	select {
	case result := <-statusChan:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Result{Result: result.Result, Parameters: result.PopulationParameters})
	case <-worker.ctx.Done():
		w.WriteHeader(http.StatusGone)
		return
	case <-time.After(time.Second * 10):
		w.WriteHeader(http.StatusGone)
		return
	}
}

func (worker *Worker) LogError(message string, err error) {
	fmt.Println(worker.port, ": ", message, ": ", err)
}
