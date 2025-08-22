package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"time"
)

//go:embed frontend/dist
var content embed.FS
var port string
var frontendUrl string

func main() {
	window := Window{}
	ready := make(chan struct{})

	// RAM/MEM stats
	go memoryStats()

	args := os.Args

	if len(args) > 1 {

		if args[1] == "--dev" {
			port = "5173"
			frontendUrl = fmt.Sprintf("http://localhost:%s", port)

			log.Printf("[JS-DEV] Serving frontend on %s\n", frontendUrl)
		}

	} else {
		go runFileServer(ready)
		<-ready
	}

	window.CreateWindow("MyElectron", frontendUrl, 800, 600)
}

func runFileServer(ready chan struct{}) {
	sub, err := fs.Sub(content, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}

	fsRoot := http.FileServer(http.FS(sub))
	// Serve embedded frontend files

	// Search random available port
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		panic(err)
	}

	listener.Close()

	port = fmt.Sprintf("%d", listener.Addr().(*net.TCPAddr).Port)
	frontendUrl = fmt.Sprintf("http://localhost:%s", port)

	log.Printf("[JS-PROD] Serving frontend on %s\n", frontendUrl)

	close(ready)

	http.Handle("/", fsRoot)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func memoryStats() {
	for {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Printf("Alloc = %v MiB", m.Alloc/1024/1024)
		fmt.Printf("\tTotalAlloc = %v MiB", m.TotalAlloc/1024/1024)
		fmt.Printf("\tSys = %v MiB", m.Sys/1024/1024)
		fmt.Printf("\tNumGC = %v\n", m.NumGC)

		time.Sleep(time.Second * 30)
	}
}
