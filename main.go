package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"example.com/decision-council/internal/config"
	"example.com/decision-council/internal/council"
	"example.com/decision-council/internal/logger"
	"example.com/decision-council/internal/models"
	"example.com/decision-council/internal/ollama"
	"example.com/decision-council/internal/persistence"
	"example.com/decision-council/internal/supervisor"
)

func main() {
	verbose := flag.Bool("verbose", false, "Enable verbose output to show all intermediate interactions")
	flag.Parse()

	cfg := config.Load(*verbose)
	log := logger.New(cfg.Verbose)

	log.Verbose("Configuration loaded: Backend=%s, Model=%s, StateFile=%s", cfg.Backend, cfg.ModelName, cfg.StateFile)

	var llmClient ollama.LLMClient
	var clientName string

	if cfg.Backend == "openrouter" {
		log.Verbose("Initializing OpenRouter client...")
		if cfg.OpenRouterKey == "" {
			log.Error("OPEN_ROUTER_KEY is not set. Please set it in .env or as an environment variable.")
			os.Exit(1)
		}
		orClient := ollama.NewOpenRouterClient(cfg.OpenRouterKey)
		llmClient = orClient
		clientName = "OpenRouter"

		log.Verbose("Checking OpenRouter availability...")
		available, message := orClient.CheckConnection()
		log.Verbose("OpenRouter check: %s", message)
		if !available {
			log.Error("%s", message)
			os.Exit(1)
		}
		log.Success("OpenRouter is available")
	} else {
		log.Verbose("Initializing Ollama client at %s...", cfg.OllamaHost)
		llmClient = ollama.NewClient(cfg.OllamaHost)
		clientName = "Ollama"

		log.Verbose("Checking %s availability...", clientName)
		if !llmClient.IsAvailable() {
			log.Error("%s is not available. Please check your configuration and ensure Ollama is running.", clientName)
			os.Exit(1)
		}
		log.Success("%s is available", clientName)
	}

	// Use SQLite for persistence, with automatic migration from JSON
	dbPath := cfg.StateFile
	if !strings.HasSuffix(dbPath, ".db") {
		dbPath = strings.TrimSuffix(dbPath, ".json") + ".db"
	}

	log.Verbose("Initializing SQLite database at %s...", dbPath)
	sqliteManager, err := persistence.NewSQLiteStateManager(dbPath)
	if err != nil {
		log.Error("Failed to initialize database: %v", err)
		os.Exit(1)
	}
	defer sqliteManager.Close()

	// Migrate from JSON if it exists
	jsonPath := cfg.StateFile
	if !strings.HasSuffix(jsonPath, ".json") {
		jsonPath = strings.TrimSuffix(jsonPath, ".db") + ".json"
	}

	log.Verbose("Checking for JSON state file to migrate: %s", jsonPath)
	if err := sqliteManager.MigrateFromJSON(jsonPath); err != nil {
		log.Error("Migration error: %v", err)
		os.Exit(1)
	}

	var stateManager persistence.PersistenceBackend = sqliteManager
	supervisorAgent := supervisor.New(llmClient, cfg.ModelName)
	councilHandler := council.New(llmClient, cfg.ModelName)

	if cfg.Verbose {
		councilHandler.SetVerboseLogger(log.Verbose)
	}

	log.Verbose("Loading council state from %s...", cfg.StateFile)
	councilState, err := stateManager.Load()
	if err != nil {
		log.Error("Failed to load state: %v", err)
		os.Exit(1)
	}

	if len(councilState.CouncilMembers) == 0 {
		log.Info("Initializing council with 5 new members...")
		log.Verbose("Calling supervisor to generate council personas...")
		members, err := supervisorAgent.GenerateCouncil()
		if err != nil {
			log.Error("Failed to generate council: %v", err)
			log.Verbose("Council generation error details: %v", err)
			os.Exit(1)
		}
		councilState.CouncilMembers = members
		councilState.Model = cfg.ModelName

		names := make([]string, len(members))
		for i, m := range members {
			names[i] = m.Name
			log.Verbose("Generated council member: %s (ID: %s)", m.Name, m.ID)
		}
		log.Success("Generated 5 council members: %v", names)

		if err := stateManager.Save(councilState); err != nil {
			log.Error("Failed to save state: %v", err)
			os.Exit(1)
		}
		log.Verbose("Council state saved to %s", cfg.StateFile)
	} else {
		log.Success("Loaded existing council with %d members", len(councilState.CouncilMembers))
		for _, member := range councilState.CouncilMembers {
			log.Verbose("  - %s (Proposals: %d, Votes: %d, Won: %d)", member.Name, member.Statistics.ProposalsMade, member.Statistics.VotesReceived, member.Statistics.ProposalsWon)
		}
	}

	fmt.Println("Ready for your decision prompts. Type 'quit' to exit.")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("\nEnter your prompt: ")
		prompt, _ := reader.ReadString('\n')
		prompt = strings.TrimSpace(prompt)

		if strings.ToLower(prompt) == "quit" {
			fmt.Println("Goodbye!")
			break
		}

		if prompt == "" {
			continue
		}

		log.Verbose("Processing prompt: %s", prompt)
		fmt.Println("Council members are deliberating...")

		log.Verbose("Requesting proposals from %d council members...", len(councilState.CouncilMembers))
		log.Verbose("Calling proposal generation for each member...")
		proposals, err := councilHandler.GenerateProposals(councilState.CouncilMembers, prompt)
		if err != nil {
			log.Error("Failed to generate proposals: %v", err)
			log.Verbose("Proposal generation error details: %v", err)
			continue
		}
		log.Verbose("Successfully received %d proposals", len(proposals))

		for i, prop := range proposals {
			fmt.Printf("\n[%s]: %s\n", prop.MemberName, prop.Content)
			log.Verbose("Proposal %d from %s (ID: %s): %s", i+1, prop.MemberName, prop.ID, prop.Content)
		}

		fmt.Println("\nVoting in progress...")
		log.Verbose("Collecting votes from %d council members on %d proposals...", len(councilState.CouncilMembers), len(proposals))
		votes, err := councilHandler.GetVotes(councilState.CouncilMembers, proposals)
		if err != nil {
			log.Error("Failed to collect votes: %v", err)
			continue
		}
		log.Verbose("Received %d total votes", len(votes))

		log.Verbose("Tallying votes...")
		voteBreakdown := countVotesByProposal(proposals, votes)
		for propID, count := range voteBreakdown {
			var propName string
			for _, p := range proposals {
				if p.ID == propID {
					propName = p.MemberName
					break
				}
			}
			log.Verbose("  %s received %d votes", propName, count)
		}

		winnerID, voteCount := supervisorAgent.TallyVotes(proposals, votes)

		if winnerID == "" {
			log.Info("No proposal reached minimum votes (%d). Requiring new prompt.", cfg.MinVotesToWin)
			fmt.Println("No proposal reached consensus. Please try again with a different prompt.")
			continue
		}

		var winningProposal models.Proposal
		for _, p := range proposals {
			if p.ID == winnerID {
				winningProposal = p
				break
			}
		}

		log.Success("Winner: %s with %d votes", winningProposal.MemberName, voteCount)
		fmt.Println("\n" + supervisorAgent.PresentDecision(winningProposal, voteCount, len(councilState.CouncilMembers)))

		log.Verbose("Updating statistics for all council members...")
		councilState.CouncilMembers = council.UpdateStatistics(councilState.CouncilMembers, proposals, winnerID, votes)
		for _, member := range councilState.CouncilMembers {
			log.Verbose("  %s - Total Votes: %d, Proposals Won: %d, Consecutive Zero: %d", member.Name, member.Statistics.VotesReceived, member.Statistics.ProposalsWon, member.Statistics.ConsecutiveZeroVotes)
		}

		councilState.History = append(councilState.History, models.DecisionRecord{
			Prompt:     prompt,
			Proposals:  proposals,
			Votes:      votes,
			WinnerID:   winnerID,
			WinnerName: winningProposal.MemberName,
			VoteCount:  voteCount,
		})

		log.Verbose("Checking for underperforming council members...")
		checkAndReplaceUnderperformers(supervisorAgent, councilState, cfg.ZeroVoteThreshold, log)

		log.Verbose("Saving council state to %s...", cfg.StateFile)
		if err := stateManager.Save(councilState); err != nil {
			log.Error("Failed to save state: %v", err)
		} else {
			log.Verbose("Council state saved successfully")
		}
	}
}

func checkAndReplaceUnderperformers(sup *supervisor.Supervisor, councilState *models.Council, threshold int, log *logger.Logger) {
	for i, member := range councilState.CouncilMembers {
		if member.Statistics.ConsecutiveZeroVotes >= threshold {
			log.Info("Replacing %s due to poor performance (consecutive zero votes: %d)", member.Name, member.Statistics.ConsecutiveZeroVotes)
			oldName := member.Name
			oldID := member.ID

			newMembers, err := sup.GenerateCouncil()
			if err != nil {
				log.Error("Failed to generate new member: %v", err)
				continue
			}

			if len(newMembers) > 0 {
				councilState.CouncilMembers[i] = newMembers[0]
				log.Verbose("Removed: %s (ID: %s)", oldName, oldID)
				log.Success("Introduced new council member: %s (ID: %s)", newMembers[0].Name, newMembers[0].ID)
			}
		}
	}
}

func countVotesByProposal(proposals []models.Proposal, votes []models.Vote) map[string]int {
	voteCount := make(map[string]int)
	for _, proposal := range proposals {
		voteCount[proposal.ID] = 0
	}
	for _, vote := range votes {
		if vote.Vote {
			voteCount[vote.ProposalID]++
		}
	}
	return voteCount
}
