package main

import (
	"encoding/json"
	"os"
	"sync"
)

type state struct {
	Locked   bool
	Approved map[int64]int64
}

type bot struct {
	mu        sync.Mutex
	state     state
	path      string
	admin     int64
	secret    string
	publicURL string
}

func (b *bot) save(s state) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err = os.WriteFile(b.path+".tmp", data, 0600); err != nil {
		return err
	}
	if err = os.Rename(b.path+".tmp", b.path); err != nil {
		return err
	}
	b.state = s
	return nil
}
