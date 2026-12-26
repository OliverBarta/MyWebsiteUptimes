package main

import (
	"fmt"
	"net/http"
	"time"
	"sync"
	"github.com/jackc/pgx/v5"
	"context"
	"os"
	"os/signal"
	"syscall"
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

func loadURLs(ctx context.Context) ([]string, error) {
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)

	rows, err := conn.Query(ctx, "SELECT url FROM sites_to_monitor")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func checkAll(ctx context.Context) {
	urls, err := loadURLs(ctx)
	if err != nil {
		fmt.Println("Could not load URLs:", err)
		os.Exit(1)
	}
	
	for _, url := range urls {
		wg.Add(1)
		go printStatusCodeAndTimeTaken(url)
	}
	wg.Wait()
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	checkAll(ctx)
	for {
		select {
			case <-ticker.C:
				checkAll(ctx)
			case <-ctx.Done():
				fmt.Println("Shutting down")
				return
		}
	}
}