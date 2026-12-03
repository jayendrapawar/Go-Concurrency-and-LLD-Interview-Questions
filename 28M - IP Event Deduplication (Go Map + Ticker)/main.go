
package main

import (
	"fmt"
	"time"
)

// New Relic Interview Question
// Write a small Go function that deduplicates a stream of incoming IP-change 
// events within a time window before forwarding them downstream.

type IPEvent struct {
	IP string
}

func Deduplicate(
	events <-chan IPEvent,
	out chan<- IPEvent,
	window time.Duration,
) {
	lastSeen := make(map[string]time.Time)

	ticker := time.NewTicker(window)
	defer ticker.Stop()
	defer close(out)

	for {
		select {
		case event, ok := <-events:
			if !ok {
				return
			}

			now := time.Now()

			if last, exists := lastSeen[event.IP]; exists &&
				now.Sub(last) < window {
				continue
			}

			lastSeen[event.IP] = now
			out <- event

		case now := <-ticker.C:
			// Remove expired IP entries.
			for ip, last := range lastSeen {
				if now.Sub(last) >= window {
					delete(lastSeen, ip)
				}
			}
		}
	}
}

func main() {
	events := make(chan IPEvent)
	out := make(chan IPEvent)

	go Deduplicate(events, out, 5*time.Second)

	go func() {
		ips := []string{
			"10.0.0.1",
			"10.0.0.1",
			"10.0.0.2",
			"10.0.0.1",
		}

		for _, ip := range ips {
			events <- IPEvent{IP: ip}
			time.Sleep(time.Second)
		}

		close(events)
	}()

	for event := range out {
		fmt.Println("Forwarded:", event.IP)
	}
}
