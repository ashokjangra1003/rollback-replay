package main

import (
	"fmt"
)

type Result struct {
	Attempts int    `json:"attempts"`
	ID       string `json:"id"`
	Status   string `json:"status"`
}

type Input struct {
	Commits []bool `json:"commits"`
	Restore bool   `json:"restore"`
}

// ReplayInsert shows why retrying an insert after rollback can fail when the caller retains a generated ID.
func ReplayInsert(in Input) (Result, error) {
	var zero Result
	if len(in.Commits) == 0 {
		return zero, fmt.Errorf("provide an attempt sequence")
	}
	r := Result{Status: "exhausted"}
	for i, commit := range in.Commits {
		if r.ID != "" {
			r.Status = "rejected"
			return r, nil
		}
		r.Attempts++
		r.ID = fmt.Sprintf("row-%d", i+1)
		if commit {
			r.Status = "committed"
			return r, nil
		}
		if in.Restore {
			r.ID = ""
		}
	}
	return r, nil
}
