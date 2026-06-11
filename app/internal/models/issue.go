package models

type Severity string

const (
	LowSeverity    Severity = "LOW"
	MiddleSeverity Severity = "MIDDLE"
	HardSeverity   Severity = "HARD"
)

type Issue struct {
	Severity Severity `json:"severity" type:"string"`
	Message  string   `json:"message" type:"string"`
	Advice   string   `json:"advice" type:"string"`
} //@name Issue
