package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-co-op/gocron/v2"
)

const httpPort = ":3000"

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("welcome"))
		if err != nil {
			log.Println(err)
		}
	})

	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {

		defer wg.Done()
		fmt.Println("start serv" + httpPort)

		err := http.ListenAndServe(httpPort, r)
		if err != nil {
			panic(err)
		}

	}()

	s, err := gocron.NewScheduler()
	if err != nil {
		panic(err)
	}
	jobs, err := ititJobs(s)
	if err != nil {
		panic(err)
	}
	go func() {
		defer wg.Done()
		fmt.Printf("starting jobs: %v/n", jobs[0].ID())
		s.Start()
	}()
	wg.Wait()

}

func ititJobs(scheduler gocron.Scheduler) ([]gocron.Job, error) {

	j, err := scheduler.NewJob(
		gocron.DurationJob(
			10*time.Second,
		),
		gocron.NewTask(
			func() {
				fmt.Println("hello world")
			},
		),
	)
	if err != nil {
		return nil, err
	}
	return []gocron.Job{j}, nil

}

func cronRun(s gocron.Scheduler, j gocron.Job) {

	fmt.Println(j.ID())

	s.Start()
}
