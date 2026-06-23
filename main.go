package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
)

func main() {
	LoadOrGenerateCA()

	bth := bubbletea.Handler(func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
		return NewModel(s), []tea.ProgramOption{tea.WithAltScreen()}
	})

	s, err := wish.NewServer(
		wish.WithAddress("127.0.0.1:2222"),
		wish.WithHostKeyPath(".ssh/term_demo_host_key"),
		wish.WithPublicKeyAuth(PublicKeyAuthHandler),
		wish.WithKeyboardInteractiveAuth(KeyboardInteractiveAuthHandler),
		wish.WithMiddleware(
			bubbletea.Middleware(bth),
		),
	)
	if err != nil {
		log.Fatalln(err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)
	log.Println("SSH server running on localhost:2222")

	go func() {
		if err = s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Fatalln(err)
		}
	}()

	<-done
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Fatalln(err)
	}
}
