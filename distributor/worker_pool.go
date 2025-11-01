package distributor

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/onsi/godot/kvdb"
	"github.com/onsi/say"
)

const BINARY = "godot"
const LINUX_BINARY = "godot.linux"

type WorkerPoolConfig struct {
	NumLocalWorkers    int                  `json:"NumLocalWorkers"`
	RemoteWorkerConfig []RemoteWorkerConfig `json:"RemoteWorkerConfig"`
	AWSWorkerConfig    []AWSWorkerConfig    `json:"AWSWorkerConfig"`
}

type RemoteWorkerConfig struct {
	User       string `json:"User"`
	Host       string `json:"Host"`
	NumWorkers int    `json:"NumWorkers"`
	Path       string `json:"Path"`
	DrainTime  int    `json:"DrainTime"`
	Disabled   bool   `json:"Disabled"`
}

type AWSWorkerConfig struct {
	LaunchTemplateName string `json:"LaunchTemplateName"`
	NumVMs             int    `json:"NumVMs"`
	NumWorkersPerVM    int    `json:"NumWorkersPerVM"`
	User               string `json:"User"`
	Path               string `json:"Path"`
	PreserveOnShutdown bool   `json:"PreserveOnShutdown"`
	DrainTime          int    `json:"DrainTime"`
	Disabled           bool   `json:"Disabled"`
}

type WorkerPool struct {
	config       *WorkerPoolConfig
	cmds         []*exec.Cmd
	sshCmds      []*exec.Cmd
	EC2Instances []EC2Instance
	Clients      []*RouterClient

	didShutdown  bool
	shutdownLock *sync.Mutex

	lock             *sync.Mutex
	experimentNames  []string
	experimentsToRun map[string]int
	experimentsRan   map[string]int
}

func LoadWorkerPoolConfig() (*WorkerPoolConfig, error) {
	f, err := os.Open("worker_pool.json")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	config := &WorkerPoolConfig{}
	err = json.NewDecoder(f).Decode(config)
	if err != nil {
		return nil, err
	}
	return config, nil
}

func SpinUpWorkers(ctx context.Context) (*WorkerPool, error) {
	config, err := LoadWorkerPoolConfig()
	if err != nil {
		say.Pln("Failed to load workers config: {{red}}%s{{/}}", err.Error())
		say.Pln("Will use default config of a single local worker instead")
		config = &WorkerPoolConfig{
			NumLocalWorkers: 1,
		}
	}
	w := &WorkerPool{
		config:           config,
		shutdownLock:     &sync.Mutex{},
		lock:             &sync.Mutex{},
		experimentsToRun: map[string]int{},
		experimentsRan:   map[string]int{},
	}
	err = w.SpinUp(ctx)
	if err != nil {
		w.Shutdown()
		return nil, err
	}
	return w, nil
}

func (w *WorkerPool) Compile() error {
	cmd := exec.Command("go", "build", "-o", BINARY, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (w *WorkerPool) CompileForArmLinux() error {
	cmd := exec.Command("go", "build", "-o", LINUX_BINARY, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64")
	return cmd.Run()
}

func (w *WorkerPool) SpinUp(ctx context.Context) error {
	err := w.Compile()
	if err != nil {
		return err
	}

	if len(w.config.AWSWorkerConfig) > 0 {
		err = w.CompileForArmLinux()
		if err != nil {
			return err
		}
	}

	addrs := []string{}
	workers := []int{}

	if w.config.NumLocalWorkers > 0 {
		args := []string{"route", "-port", "9000", "-num-servers", fmt.Sprintf("%d", w.config.NumLocalWorkers), "-drain-time", "2s"}
		cmd := exec.Command("./"+BINARY, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			Setpgid: true,
			Pgid:    0,
		}
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Start()
		if err != nil {
			return err
		}
		w.cmds = append(w.cmds, cmd)
		addrs = append(addrs, "localhost:9000")
		workers = append(workers, w.config.NumLocalWorkers)
	}

	for _, remote := range w.config.RemoteWorkerConfig {
		if remote.Disabled {
			continue
		}
		cmd := exec.Command("scp", BINARY, fmt.Sprintf("%s@%s:%s", remote.User, remote.Host, remote.Path))
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Run()
		if err != nil {
			return err
		}

		drainTime := (time.Duration(remote.DrainTime) * time.Second).String()

		args := []string{"route", "-port", "9000", "-num-servers", fmt.Sprintf("%d", remote.NumWorkers), "-path-to-godot", remote.Path, "-drain-time", drainTime}

		cmd = exec.Command("ssh", fmt.Sprintf("%s@%s", remote.User, remote.Host), fmt.Sprintf("nohup caffeinate -s %s %s &", remote.Path, strings.Join(args, " ")))
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err = cmd.Start()
		if err != nil {
			return err
		}
		w.sshCmds = append(w.sshCmds, cmd)
		addrs = append(addrs, remote.Host+":9000")
		workers = append(workers, remote.NumWorkers)
	}

	for _, aws := range w.config.AWSWorkerConfig {
		if aws.Disabled {
			continue
		}
		for i := 0; i < aws.NumVMs; i++ {
			instance, err := SpinUpEC2Instance(ctx, aws.LaunchTemplateName, aws.PreserveOnShutdown)
			if err != nil {
				return err
			}
			w.EC2Instances = append(w.EC2Instances, instance)
		}
		for _, instance := range w.EC2Instances {
			cmd := exec.Command("scp", LINUX_BINARY, fmt.Sprintf("%s@%s:%s", aws.User, instance.IP, aws.Path))
			fmt.Println(cmd.String())
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			err := cmd.Run()
			if err != nil {
				return err
			}

			drainTime := (time.Duration(aws.DrainTime) * time.Second).String()

			args := []string{"route", "-port", "9000", "-num-servers", fmt.Sprintf("%d", aws.NumWorkersPerVM), "-path-to-godot", aws.Path, "-drain-time", drainTime}

			cmd = exec.Command("ssh", fmt.Sprintf("%s@%s", aws.User, instance.IP), fmt.Sprintf("nohup %s %s &", aws.Path, strings.Join(args, " ")))
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			err = cmd.Start()
			if err != nil {
				return err
			}
			w.sshCmds = append(w.sshCmds, cmd)
			addrs = append(addrs, instance.IP+":9000")
			workers = append(workers, aws.NumWorkersPerVM)
		}
	}

	for _, addr := range addrs {
		retries := 0
		for retries < 20 {
			conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
			if err == nil {
				conn.Close()
				break
			}
			time.Sleep(time.Millisecond * 100)
		}
		if retries == 100 {
			return fmt.Errorf("failed to connect to server %s", addr)
		}
	}
	workerID := 0
	for i, addr := range addrs {
		client, err := NewRouterClient(addr)
		if err != nil {
			return err
		}

		for j := 0; j < workers[i]; j++ {
			w.Clients = append(w.Clients, client.ForWorker(j, workerID))
			workerID++
		}
	}
	go func() {
		<-ctx.Done()
		w.Shutdown()
	}()
	return nil
}

func (w *WorkerPool) Shutdown() {
	w.shutdownLock.Lock()
	defer w.shutdownLock.Unlock()
	if w.didShutdown {
		return
	}
	wg := &sync.WaitGroup{}
	wg.Add(len(w.Clients))
	for _, client := range w.Clients {
		client := client
		go func() {
			defer wg.Done()
			timeoutCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			client.Shutdown(timeoutCtx)
		}()
	}
	wg.Wait()
	for _, cmd := range w.cmds {
		cmd.Process.Signal(os.Kill)
	}
	for _, cmd := range w.sshCmds {
		cmd.Process.Signal(os.Kill)
	}
	TerminateInstances(context.Background(), w.EC2Instances)
	w.didShutdown = true
}

func (w *WorkerPool) Run(ctx context.Context, kv kvdb.KV, work []Work) {
	for _, wo := range work {
		w.experimentsToRun[wo.ExperimentName]++
		if w.experimentsToRun[wo.ExperimentName] == 1 {
			w.experimentNames = append(w.experimentNames, wo.ExperimentName)
		}
	}

	workCh := make(chan Work)
	resultCh := make(chan Result)
	wg := &sync.WaitGroup{}
	wg.Add(len(w.Clients))
	for i := 0; i < len(w.Clients); i++ {
		client := w.Clients[i]
		go func() {
			defer wg.Done()
			for work := range workCh {
				resultCh <- client.Run(context.Background(), work) // we don't pass in the context because the shutdown signal will tell all the servers to finish up and we want to save the results
			}
		}()
	}
	go func() {
	WORK:
		for _, w := range work {
			select {
			case <-ctx.Done(): //stop adding work to the queue
				break WORK
			case workCh <- w:
			}
		}
		close(workCh)
		wg.Wait()       //wait till all the workers finish
		close(resultCh) //then allow the result loop to finish
	}()
	numCompleted := 0
	t := time.Now()
	for r := range resultCh {
		numCompleted++
		err := w.processResult(kv, r)
		w.lock.Lock()
		w.experimentsRan[r.ExperimentName]++
		numRan := w.experimentsRan[r.ExperimentName]
		numToRun := w.experimentsToRun[r.ExperimentName]
		w.lock.Unlock()

		if err != nil {
			if err != errCancelled {
				say.Pln("{{red}}%s{{/}}", err.Error())
			}
		} else {
			dt := time.Since(t)
			numLeft := len(work) - numCompleted
			timeRemaining := dt * time.Duration(numLeft) / time.Duration(numCompleted)
			say.Pln("{{cyan}}[%d]{{/}} %s {{gray}}[%d/%d]{{/}} | Total {{gray}}[%d/%d]{{/}} {{bold}}%s{{/}} elapsed, {{bold}}%s{{/}} remaining", r.Worker, r.ExperimentName, numRan, numToRun, numCompleted, len(work), dt.Round(time.Second), timeRemaining.Round(time.Second))
			say.Plni(2, "%s", r.Parameters.Encode())
			r.Result.Emit(2, true)
		}
	}
}

func (w *WorkerPool) processResult(kv kvdb.KV, r Result) error {
	if r.Err != nil && r.Err.Error() != "cancelled" {
		return fmt.Errorf("error running population: %w", r.Err)
	}
	if r.MarshaledPopulation == nil {
		return fmt.Errorf("nil result for population")
	}
	err := kv.Put(r.Parameters.HeaderKey(), r.MarshaledPopulation.Header)
	if err != nil {
		return fmt.Errorf("error saving header: %w", err)
	}
	if r.MarshaledPopulation.Full != nil {
		err = kv.Put(r.Parameters.FullKey(), r.MarshaledPopulation.Full)
		if err != nil {
			return fmt.Errorf("error saving full: %w", err)
		}
	} else {
		err = kv.Delete(r.Parameters.FullKey())
		if err != nil {
			return fmt.Errorf("error deleting full: %w", err)
		}
	}
	if r.Err != nil && r.Err.Error() == "cancelled" {
		return errCancelled
	}
	return nil
}

func (w *WorkerPool) EmitStatus(ctx context.Context) {
	say.Pln("Progress so far:")
	w.lock.Lock()
	numToRun := 0
	numComplete := 0
	for _, name := range w.experimentNames {
		numToRun += w.experimentsToRun[name]
		numComplete += w.experimentsRan[name]
		if w.experimentsToRun[name] == w.experimentsRan[name] {
			say.Plni(1, "{{bold}}%s{{/}} - {{green}}%d/%d{{/}}", name, w.experimentsRan[name], w.experimentsToRun[name])
		} else if w.experimentsRan[name] == 0 {
			say.Plni(1, "{{bold}}%s{{/}} - {{red}}%d/%d{{/}}", name, w.experimentsRan[name], w.experimentsToRun[name])
		} else {
			say.Plni(1, "{{bold}}%s{{/}} - {{yellow}}%d/%d{{/}}", name, w.experimentsRan[name], w.experimentsToRun[name])
		}
	}
	say.Plni(1, "Total Progress: {{bold}}%d/%d{{/}} (%.2f%%)", numComplete, numToRun, float64(numComplete)/float64(numToRun)*100)
	w.lock.Unlock()

	say.Pln("Fetching Status of Currently Running Experiments...")
	wg := &sync.WaitGroup{}
	wg.Add(len(w.Clients))
	for _, client := range w.Clients {
		if ctx.Err() != nil {
			return
		}
		go func(client *RouterClient) {
			defer wg.Done()
			result := client.FetchStatus(ctx)
			w.lock.Lock()
			if result.Err == nil {
				say.Plni(1, "{{cyan}}Status [%d]{{/}} | {{gray}}%s{{/}}", client.ID, result.Parameters.Encode())
				say.Pi(1, "{{cyan}}Status [%d]{{/}} | ", client.ID)
				result.Result.Emit(0, false)
			} else {
				say.Plni(1, "{{cyan}}Status [%d]{{/}} | {{gray}}None{{/}}", client.ID)
			}
			w.lock.Unlock()
		}(client)
	}
	wg.Wait()
	say.Pln("Done fetching status...")
}
