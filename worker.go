package main

import "time"

func StartWorkers() {
	for {
		go func() {
			time.Sleep(1 * time.Second)
		}()
	}
}
