package council

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"example.com/decision-council/internal/models"
	"example.com/decision-council/internal/ollama"
)

type LoggerFunc func(string, ...interface{})

type CouncilHandler struct {
	client        ollama.LLMClient
	model         string
	verboseLogger LoggerFunc
}

func New(client ollama.LLMClient, model string) *CouncilHandler {
	return &CouncilHandler{
		client:        client,
		model:         model,
		verboseLogger: func(string, ...interface{}) {},
	}
}

func (ch *CouncilHandler) SetVerboseLogger(fn LoggerFunc) {
	ch.verboseLogger = fn
}

func (ch *CouncilHandler) GenerateProposals(members []models.CouncilMember, prompt string) ([]models.Proposal, error) {
	var proposals []models.Proposal

	for _, member := range members {
		proposal, err := ch.generateProposal(member, prompt)
		if err != nil {
			return nil, fmt.Errorf("failed to generate proposal from %s: %w", member.Name, err)
		}
		proposals = append(proposals, proposal)
	}

	return proposals, nil
}

func (ch *CouncilHandler) generateProposal(member models.CouncilMember, prompt string) (models.Proposal, error) {
	responsePrompt := fmt.Sprintf(`User's prompt: %s

Based on your background and expertise, provide a concise, practical proposal to address this.
Keep your response focused and actionable.`, prompt)

	response, err := ch.client.Generate(ch.model, responsePrompt, member.SystemPrompt)
	if err != nil {
		ch.verboseLogger("  [%s] ERROR: %v", member.Name, err)
		return models.Proposal{}, err
	}

	ch.verboseLogger("  [%s] Raw response: %s", member.Name, response)

	return models.Proposal{
		ID:         uuid.New().String(),
		MemberID:   member.ID,
		MemberName: member.Name,
		Content:    strings.TrimSpace(response),
	}, nil
}

func (ch *CouncilHandler) GetVotes(members []models.CouncilMember, proposals []models.Proposal) ([]models.Vote, error) {
	var votes []models.Vote

	for _, voter := range members {
		voterVotes, err := ch.getVotesFromMember(voter, proposals)
		if err != nil {
			return nil, fmt.Errorf("failed to get votes from %s: %w", voter.Name, err)
		}
		votes = append(votes, voterVotes...)
	}

	return votes, nil
}

func (ch *CouncilHandler) getVotesFromMember(voter models.CouncilMember, proposals []models.Proposal) ([]models.Vote, error) {
	proposalText := buildProposalText(proposals)

	votingPrompt := fmt.Sprintf(`Review these proposals and vote on each one. You can vote YES, NO, or ABSTAIN.
Respond with exactly one line per proposal in this format:
Proposal [number]: [YES/NO/ABSTAIN] - [brief reason]

%s`, proposalText)

	response, err := ch.client.Generate(ch.model, votingPrompt, voter.SystemPrompt)
	if err != nil {
		ch.verboseLogger("  [%s] Voting ERROR: %v", voter.Name, err)
		return nil, err
	}

	ch.verboseLogger("  [%s] Voting response: %s", voter.Name, response)

	return parseVotes(voter.ID, proposals, response)
}

func buildProposalText(proposals []models.Proposal) string {
	var sb strings.Builder
	for i, p := range proposals {
		sb.WriteString(fmt.Sprintf("Proposal %d (from %s):\n%s\n\n", i+1, p.MemberName, p.Content))
	}
	return sb.String()
}

func parseVotes(voterID string, proposals []models.Proposal, response string) ([]models.Vote, error) {
	var votes []models.Vote
	lines := strings.Split(response, "\n")

	proposalIndex := 0
	for _, line := range lines {
		if proposalIndex >= len(proposals) {
			break
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		voteYes := strings.Contains(strings.ToUpper(line), "YES")
		voteNo := strings.Contains(strings.ToUpper(line), "NO")

		if voteYes && !voteNo {
			votes = append(votes, models.Vote{
				VoterID:    voterID,
				ProposalID: proposals[proposalIndex].ID,
				Vote:       true,
			})
		} else if voteNo && !voteYes {
			votes = append(votes, models.Vote{
				VoterID:    voterID,
				ProposalID: proposals[proposalIndex].ID,
				Vote:       false,
			})
		}

		proposalIndex++
	}

	for proposalIndex < len(proposals) {
		votes = append(votes, models.Vote{
			VoterID:    voterID,
			ProposalID: proposals[proposalIndex].ID,
			Vote:       false,
		})
		proposalIndex++
	}

	return votes, nil
}

func UpdateStatistics(members []models.CouncilMember, proposals []models.Proposal, winnerID string, votes []models.Vote) []models.CouncilMember {
	voteCountByMember := make(map[string]int)

	for _, proposal := range proposals {
		voteCount := 0
		for _, vote := range votes {
			if vote.ProposalID == proposal.ID && vote.Vote {
				voteCount++
			}
		}
		voteCountByMember[proposal.MemberID] = voteCount
	}

	for i, member := range members {
		for _, proposal := range proposals {
			if proposal.MemberID == member.ID {
				members[i].Statistics.ProposalsMade++

				voteCount := voteCountByMember[member.ID]
				members[i].Statistics.VotesReceived += voteCount

				if proposal.ID == winnerID {
					members[i].Statistics.ProposalsWon++
				}

				if voteCount == 0 {
					members[i].Statistics.ConsecutiveZeroVotes++
				} else {
					members[i].Statistics.ConsecutiveZeroVotes = 0
				}
			}
		}
	}

	return members
}
