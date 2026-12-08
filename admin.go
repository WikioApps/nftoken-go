package main

import (
	"fmt"
	"strconv"
	"time"
)

func (b *bot) adminReply(cmd string, args []string, admin bool, now int64) (string, []button) {
	if !admin {
		return "Only the bot administrator can use this command.", nil
	}
	if cmd == "/status" {
		count := 0
		for _, exp := range b.state.Approved {
			if exp > now {
				count++
			}
		}
		mode := "Public"
		if b.state.Locked {
			mode = "Members only"
		}
		return fmt.Sprintf("*Bot status*\nAccess · %s\nActive approvals · %d", mode, count), nil
	}
	s := state{Locked: b.state.Locked, Approved: map[int64]int64{}}
	for id, exp := range b.state.Approved {
		if exp > now {
			s.Approved[id] = exp
		}
	}
	var result string
	switch cmd {
	case "/lock", "/unlock":
		s.Locked = cmd == "/lock"
		result = "Device menu opened to everyone."
		if s.Locked {
			result = "Device menu restricted to members."
		}
	default:
		usage := "Use `/approve USER_ID DAYS` or `/revoke USER_ID`."
		if len(args) < 2 || len(args) > 3 || (cmd == "/revoke" && len(args) != 2) {
			return usage, nil
		}
		id, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil || id <= 0 {
			return usage, nil
		}
		if cmd == "/revoke" {
			delete(s.Approved, id)
			result = fmt.Sprintf("Approval removed for `%d`.", id)
		} else {
			days := 30
			if len(args) == 3 {
				days, err = strconv.Atoi(args[2])
			}
			if err != nil || days < 1 || days > 3650 {
				return "Choose 1 to 3650 days.", nil
			}
			exp := time.Now().UTC().AddDate(0, 0, days)
			s.Approved[id] = exp.Unix()
			result = fmt.Sprintf("*Access granted*\nUser · `%d`\nUntil · %s UTC", id, exp.Format("02 Jan 2006 15:04"))
		}
	}
	if err := b.save(s); err != nil {
		return "Could not save the change. Check the data volume and try again.", nil
	}
	return result, nil
}
