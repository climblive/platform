package rest

import "time"

type CreateTicketsArguments struct {
	Number int `json:"number"`
}

type StartScoreEngineArguments struct {
	TerminatedBy time.Time `json:"terminatedBy"`
}
