package main

import (
	_ "embed"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"time"
)

//go:embed index.html
var page []byte

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println("Could not start:", err)
		time.Sleep(10 * time.Second)
		return
	}
	url := "http://" + ln.Addr().String() + "/"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	fmt.Println("Roadway Service Life Planner is running at", url)
	fmt.Println("Keep this window open while you use the tool. Close it to quit.")
	go exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	http.Serve(ln, nil)
}
