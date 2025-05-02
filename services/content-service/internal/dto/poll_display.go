package dto

import "time"

type PollOptionDisplay struct {
	ID         string `json:"id"`
	OptionText string `json:"option_text"`
	VoteCount  int32  `json:"vote_count"`
}

type PollDisplay struct {
	ID                string              `json:"id"`
	EndsAt            time.Time           `json:"ends_at"`
	Options           []PollOptionDisplay `json:"options"`
	TotalVotes        int32               `json:"total_votes"`
	UserHasVoted      bool                `json:"user_has_voted"`
	UserVotedOptionID *string             `json:"user_voted_option_id,omitempty"` 
}
