package distributor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/rpc"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/onsi/say"
)

var ErrRouterClosed = fmt.Errorf("router closed")

type RouterClient struct {
	client *rpc.Client
	worker int
	ID     int
}

type Void struct{}

var voidReceiver *Void = &Void{}
var voidSender Void

func NewRouterClient(addr string) (*RouterClient, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	return &RouterClient{client: rpc.NewClient(conn)}, nil
}

func (r *RouterClient) ForWorker(worker int, ID int) *RouterClient {
	return &RouterClient{client: r.client, worker: worker, ID: ID}
}

func (r *RouterClient) Run(ctx context.Context, work Work) Result {
	var result Result
	c := r.client.Go("Router.Run", &RouterRequest{Work: work, Worker: r.worker}, &result, nil)
	select {
	case <-ctx.Done():
		result.Worker = r.ID
		result.Err = fmt.Errorf("cancelled")
		return result
	case call := <-c.Done:
		result.Worker = r.ID
		result.Err = call.Error
		return result
	}
}

func (r *RouterClient) FetchStatus(context context.Context) Result {
	var result Result
	c := r.client.Go("Router.Status", &RouterRequest{Worker: r.worker}, &result, nil)
	select {
	case <-context.Done():
		result.Worker = r.ID
		result.Err = fmt.Errorf("cancelled")
		return result
	case call := <-c.Done:
		result.Worker = r.ID
		result.Err = call.Error
		return result
	}
}

func (r *RouterClient) Shutdown(context context.Context) {
	c := r.client.Go("Router.Shutdown", voidSender, voidReceiver, nil)
	select {
	case <-context.Done():
	case <-c.Done:
	}
}

type RouterRequest struct {
	Work   Work
	Worker int
}

type Router struct {
	ctx    context.Context
	cancel context.CancelFunc

	shutdownCompleteCtx context.Context

	pathToGodot string
	port        int
	numServers  int
	listener    net.Listener
	drainTime   time.Duration

	cmds []*exec.Cmd
	wg   *sync.WaitGroup
}

func NewRouter(ctx context.Context, pathToGodot string, port int, numServers int, drainTime time.Duration) *Router {
	routerCtx, cancel := context.WithCancel(ctx)
	return &Router{
		ctx:         routerCtx,
		cancel:      cancel,
		pathToGodot: pathToGodot,
		port:        port,
		numServers:  numServers,
		wg:          &sync.WaitGroup{},
		drainTime:   drainTime,
	}
}

func (r *Router) ServerPort(i int) string {
	return fmt.Sprintf("%d", r.port+i+1)
}

func (r *Router) Server(i int) string {
	return "localhost:" + r.ServerPort(i)
}

func (r *Router) Start() error {
	shutdownCompleteCtx, cancelShutdownCompleteCtx := context.WithCancel(context.Background())
	defer cancelShutdownCompleteCtx()
	r.shutdownCompleteCtx = shutdownCompleteCtx
	say.Pln("Bringing up servers...")
	r.cmds = make([]*exec.Cmd, r.numServers)
	for i := 0; i < r.numServers; i++ {
		cmd := exec.Command(r.pathToGodot, "serve", "--port", r.ServerPort(i), "--drain-time", r.drainTime.String())
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Start()
		if err != nil {
			return err
		}
		r.cmds[i] = cmd
	}

	for i := 0; i < r.numServers; i++ {
		retries := 0
		for retries < 20 {
			conn, err := net.DialTimeout("tcp", r.Server(i), 2*time.Second)
			if err == nil {
				conn.Close()
				break
			}
			time.Sleep(time.Millisecond * 100)
		}
		if retries == 20 {
			return fmt.Errorf("failed to connect to server %s", r.Server(i))
		}
	}

	addr, err := net.ResolveTCPAddr("tcp", fmt.Sprintf("0.0.0.0:%d", r.port))
	if err != nil {
		return err
	}

	r.listener, err = net.ListenTCP("tcp", addr)
	if err != nil {
		return err
	}

	rpc.Register(r)
	go rpc.Accept(r.listener)

	<-r.ctx.Done()
	say.Plni(1, "{{gray}}Shutting down servers...{{/}}")

	for _, cmd := range r.cmds {
		cmd.Process.Signal(os.Interrupt)
	}
	for _, cmd := range r.cmds {
		cmd.Wait()
	}

	say.Plni(1, "{{gray}}Waiting for things to drain...{{/}}")
	time.Sleep(r.drainTime) //this is obviously hideous, but it's a hack to give the connections time to drain

	say.Plni(1, "{{gray}}Shutting down the listener...{{/}}")
	r.listener.Close()
	r.wg.Wait()
	return ErrRouterClosed
}

func (r *Router) Run(request *RouterRequest, response *Result) error {
	r.wg.Add(1)
	defer r.wg.Done()
	buf := &bytes.Buffer{}
	json.NewEncoder(buf).Encode(request.Work)
	req, err := http.NewRequest("POST", "http://"+r.Server(request.Worker)+"/run", buf)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("got status: %s", resp.Status)
	}
	err = json.NewDecoder(resp.Body).Decode(response)
	if err != nil {
		return fmt.Errorf("failed to decode result: %w", err)
	}
	return nil
}

func (r *Router) Status(request *RouterRequest, response *Result) error {
	r.wg.Add(1)
	defer r.wg.Done()
	req, err := http.NewRequest("GET", "http://"+r.Server(request.Worker)+"/status", nil)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("no status")
	}
	err = json.NewDecoder(resp.Body).Decode(response)
	if err != nil {
		return fmt.Errorf("failed to decode result: %w", err)
	}
	return nil
}

func (r *Router) Shutdown(_ Void, _ *Void) error {
	r.cancel()
	<-r.shutdownCompleteCtx.Done()
	return nil
}
