package main

import (
	"fmt"

	"github.com/LYH2263/go-session-registry/internal/session"
)

func main() {
	m := session.NewManager()
	_ = m.Login("u1")
	fmt.Println(m.Online())
}
