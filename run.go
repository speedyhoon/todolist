package todolist

import (
	"context"
	"github.com/speedyhoon/brwsr"
	"log"
	"net/http"
	"os"
	"os/signal"
)

var (
	trc = log.New(os.Stdout, "\x1b[33;1mTRACE: ", log.Lshortfile)
	inf = log.New(os.Stdout, "\x1b[36;1m", 0)
)

func (svr Server) Run() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	var err error

	startDB("todoList.db")

	h := http.Server{Addr: svr.address.Host}
	go func() {
		if err = h.ListenAndServe(); err != nil {
			log.Fatal(err)
		}

		inf.Print("Started TodoList HTTP server...")
		if svr.launchBrowser {
			_ = brwsr.Open(svr.address.String())
		}
	}()

	<-stop
	inf.Println("\nShutting down the server...")
	err = h.Shutdown(context.Background())
	if err != nil {
		log.Println(err)
	}
	inf.Println("TodoList server stopped.")
}
