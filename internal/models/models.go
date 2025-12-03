package models

import "time"

type Statistics struct {
	ProposalsMade        int `json:"proposals_made"`
	VotesReceived        int `json:"votes_received"`
	ConsecutiveZeroVotes int `json:"consecutive_zero_votes"`
	ProposalsWon         int `json:"proposals_won"`
}

type CouncilMember struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	SystemPrompt string     `json:"system_prompt"`
	CreatedAt    time.Time  `json:"created_at"`
	Statistics   Statistics `json:"statistics"`
}

type Proposal struct {
	ID         string `json:"id"`
	MemberID   string `json:"member_id"`
	MemberName string `json:"member_name"`
	Content    string `json:"content"`
}

type Vote struct {
	VoterID    string `json:"voter_id"`
	ProposalID string `json:"proposal_id"`
	Vote       bool   `json:"vote"` // true = yes, false = no/abstain
}

type DecisionRecord struct {
	Prompt     string     `json:"prompt"`
	Timestamp  time.Time  `json:"timestamp"`
	Proposals  []Proposal `json:"proposals"`
	Votes      []Vote     `json:"votes"`
	WinnerID   string     `json:"winner_id"`
	WinnerName string     `json:"winner_name"`
	VoteCount  int        `json:"vote_count"`
}

type Council struct {
	Model          string           `json:"model"`
	CouncilMembers []CouncilMember  `json:"council_members"`
	History        []DecisionRecord `json:"history"`
}
