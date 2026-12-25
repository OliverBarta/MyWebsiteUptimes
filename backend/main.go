package main

import (
	"fmt"
	"net/http"
	"time"
	"sync"
)

var wg = sync.WaitGroup{}

func printStatusCodeAndTimeTaken(url string) {
	defer wg.Done()
	timeStart := time.Now()
	resp, err := http.Get(url)
	timeTaken := time.Since(timeStart)

	if err != nil {
		fmt.Println("Error requesting ", url, ": ", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println(url, ":", resp.StatusCode, timeTaken)
}

func main() {
	startTime := time.Now()
	urls := [4]string{"https://oliverbarta.github.io/MyWebsiteUptimes/", "https://book-site-six-zeta.vercel.app", "https://oliverbarta.github.io/CV-nametag/", "https://oliverbarta.github.io/NOTHINGG"}
	
	for _, url := range urls {
		wg.Add(1)
		go printStatusCodeAndTimeTaken(url)
	}
	wg.Wait()
	fmt.Println("Run time: ", time.Since(startTime))
}