package shutdown

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func HandleSignal(cansel context.CancelFunc) {
	sigCh := make(chan os.Signal, 1)
	//Cause docker call SIGTERM
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	for {
		sig := <-sigCh
		switch sig {
		case os.Interrupt:
			cansel()
			return
		}
	}
}
