package progress

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type Progress struct {
	Total int
	Done  int
	Mu    sync.Mutex
	stop  chan struct{}
}

func (p *Progress) Start() {
	p.stop = make(chan struct{})

	go func() {
		spinner := []string{"|", "/", "-", "\\"}
		i := 0
		for {
			select {
			case <-p.stop:
				return
			default:
				p.Mu.Lock()
				percent := 0
				if p.Total > 0 {
					percent = int((float64(p.Done) / float64(p.Total)) * 100)
				}

				barLength := 40
				filled := 0
				if p.Total > 0 {
					filled = (percent * barLength) / 100
				}

				bar := strings.Repeat("█", filled) + strings.Repeat("-", barLength-filled)
				fmt.Printf("\r\033[KProgress: [%s] %d%% (%d/%d) %s Working...", bar, percent, p.Done, p.Total, spinner[i%4])
				p.Mu.Unlock()

				i++
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()
}

func (p *Progress) Increment() {
	p.Mu.Lock()
	defer p.Mu.Unlock()
	p.Done++
}

func (p *Progress) Stop() {
	if p.stop != nil {
		close(p.stop)

		p.Mu.Lock()
		defer p.Mu.Unlock()

		percent := 0
		if p.Total > 0 {
			percent = int((float64(p.Done) / float64(p.Total)) * 100)
		}

		barLength := 40
		filled := 0
		if p.Total > 0 {
			filled = (percent * barLength) / 100
		}

		bar := strings.Repeat("█", filled) + strings.Repeat("-", barLength-filled)
		fmt.Printf("\r\033[KProgress: [%s] %d%% (%d/%d) Done!          \n", bar, percent, p.Done, p.Total)
	}
}
