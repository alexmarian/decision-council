package persistence

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"example.com/decision-council/internal/models"
)

type SQLiteStateManager struct {
	dbPath string
	db     *sql.DB
}

func NewSQLiteStateManager(dbPath string) (*SQLiteStateManager, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sm := &SQLiteStateManager{
		dbPath: dbPath,
		db:     db,
	}

	if err := sm.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return sm, nil
}

func (sm *SQLiteStateManager) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS config (
		id INTEGER PRIMARY KEY,
		model TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS council_members (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		system_prompt TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL,
		proposals_made INTEGER DEFAULT 0,
		votes_received INTEGER DEFAULT 0,
		consecutive_zero_votes INTEGER DEFAULT 0,
		proposals_won INTEGER DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS proposals (
		id TEXT PRIMARY KEY,
		member_id TEXT NOT NULL,
		member_name TEXT NOT NULL,
		content TEXT NOT NULL,
		decision_id INTEGER NOT NULL,
		FOREIGN KEY(member_id) REFERENCES council_members(id)
	);

	CREATE TABLE IF NOT EXISTS votes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		voter_id TEXT NOT NULL,
		proposal_id TEXT NOT NULL,
		vote INTEGER NOT NULL,
		decision_id INTEGER NOT NULL,
		FOREIGN KEY(voter_id) REFERENCES council_members(id),
		FOREIGN KEY(proposal_id) REFERENCES proposals(id)
	);

	CREATE TABLE IF NOT EXISTS decisions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		prompt TEXT NOT NULL,
		timestamp TIMESTAMP NOT NULL,
		winner_id TEXT NOT NULL,
		winner_name TEXT NOT NULL,
		vote_count INTEGER NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_votes_decision ON votes(decision_id);
	CREATE INDEX IF NOT EXISTS idx_proposals_decision ON proposals(decision_id);
	`

	_, err := sm.db.Exec(schema)
	return err
}

func (sm *SQLiteStateManager) Load() (*models.Council, error) {
	council := &models.Council{
		CouncilMembers: []models.CouncilMember{},
		History:        []models.DecisionRecord{},
	}

	// Load model
	row := sm.db.QueryRow("SELECT model FROM config LIMIT 1")
	if err := row.Scan(&council.Model); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to load model: %w", err)
	}

	// Load council members
	rows, err := sm.db.Query(`
		SELECT id, name, system_prompt, created_at, proposals_made, votes_received,
		       consecutive_zero_votes, proposals_won
		FROM council_members
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to load council members: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var member models.CouncilMember
		var createdAt string

		err := rows.Scan(
			&member.ID,
			&member.Name,
			&member.SystemPrompt,
			&createdAt,
			&member.Statistics.ProposalsMade,
			&member.Statistics.VotesReceived,
			&member.Statistics.ConsecutiveZeroVotes,
			&member.Statistics.ProposalsWon,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan council member: %w", err)
		}

		member.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		council.CouncilMembers = append(council.CouncilMembers, member)
	}

	// Load decision history
	decisionRows, err := sm.db.Query(`
		SELECT id, prompt, timestamp, winner_id, winner_name, vote_count
		FROM decisions
		ORDER BY timestamp DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to load decisions: %w", err)
	}
	defer decisionRows.Close()

	for decisionRows.Next() {
		var record models.DecisionRecord
		var decisionID int
		var timestamp string

		err := decisionRows.Scan(
			&decisionID,
			&record.Prompt,
			&timestamp,
			&record.WinnerID,
			&record.WinnerName,
			&record.VoteCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan decision: %w", err)
		}

		record.Timestamp, _ = time.Parse(time.RFC3339, timestamp)

		// Load proposals for this decision
		propRows, err := sm.db.Query(`
			SELECT id, member_id, member_name, content
			FROM proposals
			WHERE decision_id = ?
		`, decisionID)
		if err != nil {
			return nil, fmt.Errorf("failed to load proposals: %w", err)
		}

		for propRows.Next() {
			var prop models.Proposal
			err := propRows.Scan(&prop.ID, &prop.MemberID, &prop.MemberName, &prop.Content)
			if err != nil {
				propRows.Close()
				return nil, fmt.Errorf("failed to scan proposal: %w", err)
			}
			record.Proposals = append(record.Proposals, prop)
		}
		propRows.Close()

		// Load votes for this decision
		voteRows, err := sm.db.Query(`
			SELECT voter_id, proposal_id, vote
			FROM votes
			WHERE decision_id = ?
		`, decisionID)
		if err != nil {
			return nil, fmt.Errorf("failed to load votes: %w", err)
		}

		for voteRows.Next() {
			var vote models.Vote
			var voteInt int
			err := voteRows.Scan(&vote.VoterID, &vote.ProposalID, &voteInt)
			if err != nil {
				voteRows.Close()
				return nil, fmt.Errorf("failed to scan vote: %w", err)
			}
			vote.Vote = voteInt != 0
			record.Votes = append(record.Votes, vote)
		}
		voteRows.Close()

		council.History = append(council.History, record)
	}

	return council, nil
}

func (sm *SQLiteStateManager) Save(council *models.Council) error {
	tx, err := sm.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Save or update config
	tx.Exec("DELETE FROM config")
	_, err = tx.Exec("INSERT INTO config (model) VALUES (?)", council.Model)
	if err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Clear and save council members
	tx.Exec("DELETE FROM council_members")
	for _, member := range council.CouncilMembers {
		_, err := tx.Exec(`
			INSERT INTO council_members
			(id, name, system_prompt, created_at, proposals_made, votes_received,
			 consecutive_zero_votes, proposals_won)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`,
			member.ID,
			member.Name,
			member.SystemPrompt,
			member.CreatedAt.Format(time.RFC3339),
			member.Statistics.ProposalsMade,
			member.Statistics.VotesReceived,
			member.Statistics.ConsecutiveZeroVotes,
			member.Statistics.ProposalsWon,
		)
		if err != nil {
			return fmt.Errorf("failed to save council member: %w", err)
		}
	}

	// Clear and save history
	tx.Exec("DELETE FROM decisions")
	tx.Exec("DELETE FROM proposals")
	tx.Exec("DELETE FROM votes")

	for _, record := range council.History {
		result, err := tx.Exec(`
			INSERT INTO decisions (prompt, timestamp, winner_id, winner_name, vote_count)
			VALUES (?, ?, ?, ?, ?)
		`,
			record.Prompt,
			record.Timestamp.Format(time.RFC3339),
			record.WinnerID,
			record.WinnerName,
			record.VoteCount,
		)
		if err != nil {
			return fmt.Errorf("failed to save decision: %w", err)
		}

		decisionID, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("failed to get decision ID: %w", err)
		}

		// Save proposals
		for _, prop := range record.Proposals {
			_, err := tx.Exec(`
				INSERT INTO proposals (id, member_id, member_name, content, decision_id)
				VALUES (?, ?, ?, ?, ?)
			`,
				prop.ID,
				prop.MemberID,
				prop.MemberName,
				prop.Content,
				decisionID,
			)
			if err != nil {
				return fmt.Errorf("failed to save proposal: %w", err)
			}
		}

		// Save votes
		for _, vote := range record.Votes {
			voteInt := 0
			if vote.Vote {
				voteInt = 1
			}
			_, err := tx.Exec(`
				INSERT INTO votes (voter_id, proposal_id, vote, decision_id)
				VALUES (?, ?, ?, ?)
			`,
				vote.VoterID,
				vote.ProposalID,
				voteInt,
				decisionID,
			)
			if err != nil {
				return fmt.Errorf("failed to save vote: %w", err)
			}
		}
	}

	return tx.Commit()
}

func (sm *SQLiteStateManager) Close() error {
	return sm.db.Close()
}

func (sm *SQLiteStateManager) MigrateFromJSON(jsonPath string) error {
	// Check if JSON file exists
	if _, err := os.Stat(jsonPath); os.IsNotExist(err) {
		return nil // No JSON to migrate
	}

	// Load JSON
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return fmt.Errorf("failed to read JSON file: %w", err)
	}

	var council models.Council
	if err := json.Unmarshal(data, &council); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Save to SQLite
	if err := sm.Save(&council); err != nil {
		return fmt.Errorf("failed to save to SQLite: %w", err)
	}

	// Backup original JSON
	backupPath := jsonPath + ".backup"
	if err := os.Rename(jsonPath, backupPath); err != nil {
		return fmt.Errorf("failed to backup JSON: %w", err)
	}

	log.Printf("Successfully migrated from JSON to SQLite. Original file backed up to: %s", backupPath)
	return nil
}
