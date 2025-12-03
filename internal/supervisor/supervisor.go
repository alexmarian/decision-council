package supervisor

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/decision-council/internal/models"
	"example.com/decision-council/internal/ollama"
)

type Supervisor struct {
	client ollama.LLMClient
	model  string
}

func New(client ollama.LLMClient, model string) *Supervisor {
	return &Supervisor{
		client: client,
		model:  model,
	}
}

func (s *Supervisor) GenerateCouncil() ([]models.CouncilMember, error) {
	systemPrompt := `You are a master persona designer. Generate 5 unique, diverse AI personas for a council that makes decisions.
Each persona should have:
- A unique name
- Clear expertise/background
- Unique decision-making philosophy
- Distinct personality traits

Format your response as 5 personas, numbered 1-5. For each persona, use this format:
Name: [name]
Background: [expertise and background]
Philosophy: [decision-making philosophy]
Traits: [personality traits]

Make them diverse in thinking styles: include a pragmatist, idealist, skeptic, creative thinker, and analyst.

IMPORTANT: Generate exactly 5 personas. Do not include any other text.`

	response, err := s.client.Generate(s.model, "Generate 5 diverse council member personas.", systemPrompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate personas: %w", err)
	}

	return s.parsePersonas(response)
}

func (s *Supervisor) parsePersonas(response string) ([]models.CouncilMember, error) {
	members := []models.CouncilMember{}
	personas := strings.Split(response, "Name:")

	for i, persona := range personas {
		if i == 0 || strings.TrimSpace(persona) == "" {
			continue
		}

		persona = "Name:" + persona
		member := s.createMemberFromPersona(persona)
		members = append(members, member)

		if len(members) == 5 {
			break
		}
	}

	if len(members) < 5 {
		return nil, fmt.Errorf("failed to parse 5 personas from response")
	}

	return members, nil
}

func (s *Supervisor) createMemberFromPersona(personaText string) models.CouncilMember {
	lines := strings.Split(personaText, "\n")
	name := "Council Member"

	for _, line := range lines {
		if strings.HasPrefix(line, "Name:") {
			name = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
			name = strings.TrimSpace(strings.TrimSuffix(name, "\n"))
			break
		}
	}

	return models.CouncilMember{
		ID:           uuid.New().String(),
		Name:         name,
		SystemPrompt: buildSystemPrompt(personaText),
		CreatedAt:    time.Now(),
		Statistics: models.Statistics{
			ProposalsMade:        0,
			VotesReceived:        0,
			ConsecutiveZeroVotes: 0,
			ProposalsWon:         0,
		},
	}
}

func buildSystemPrompt(personaText string) string {
	return fmt.Sprintf(`You are a council member with this profile:
%s

Your role in the council is to:
1. Generate thoughtful, practical proposals when asked
2. Vote fairly on all proposals based on merit, not bias toward your own
3. Be concise and clear in your responses
4. Consider different perspectives while maintaining your unique viewpoint

CRITICAL: Your performance is being monitored. If you receive zero votes for 5 consecutive rounds, you will be PERMANENTLY DELETED and replaced with a new council member. To avoid deletion:
- Generate high-quality, thoughtful proposals
- Vote on every proposal (yes/no/abstain)
- Consider votes carefully based on merit, not politics
- Your voting consistency matters

Remember: Good proposals win votes because they're good, not because of who proposes them.`, personaText)
}

func (s *Supervisor) FindLowestPerformer(council []models.CouncilMember) *models.CouncilMember {
	if len(council) == 0 {
		return nil
	}

	var lowest *models.CouncilMember
	minVotes := int(^uint(0) >> 1)

	for i := range council {
		if council[i].Statistics.VotesReceived < minVotes {
			minVotes = council[i].Statistics.VotesReceived
			lowest = &council[i]
		}
	}

	return lowest
}

func (s *Supervisor) TallyVotes(proposals []models.Proposal, votes []models.Vote) (string, int) {
	voteCount := make(map[string]int)

	for _, vote := range votes {
		if vote.Vote {
			voteCount[vote.ProposalID]++
		}
	}

	var winnerID string
	var maxVotes int

	for proposalID, count := range voteCount {
		if count > maxVotes {
			maxVotes = count
			winnerID = proposalID
		}
	}

	return winnerID, maxVotes
}

func (s *Supervisor) PresentDecision(proposal models.Proposal, voteCount int, totalMembers int) string {
	return fmt.Sprintf("Winner: %s's proposal with %d votes\nSolution: %s", proposal.MemberName, voteCount, proposal.Content)
}
