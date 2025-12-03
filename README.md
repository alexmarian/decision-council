# Decision Council - Multi-Agent Decision Making System

A Go application that implements a council-based decision-making system where AI agents with different personas debate and vote on solutions to user prompts.

## Features

- **5 AI Council Members**: Each with unique personas, expertise, and decision-making styles
- **Proposal Generation**: Each council member generates thoughtful solutions to user prompts
- **Voting System**: All members vote on all proposals based on merit
- **Performance Tracking**: Monitors each member's proposal success rate
- **Dynamic Replacement**: Underperforming members are replaced with new personas
- **SQLite Persistence**: Efficient, structured database for all decisions and council history
- **Automatic JSON Migration**: Old JSON state files are automatically migrated to SQLite on first run
- **Configurable**: Environment variables for OpenRouter/Ollama, model, and voting parameters

## Prerequisites

- Go 1.24 or higher
- Either:
  - **OpenRouter API Key** (recommended) - Sign up at https://openrouter.ai
  - **Ollama** running locally - Install from https://ollama.ai

### Option 1: Using OpenRouter (Recommended)

1. Sign up at https://openrouter.ai
2. Get your API key from your account settings
3. Set `OPEN_ROUTER_KEY` in `.env` or environment variable
4. The application defaults to OpenRouter with `meta-llama/llama-2-70b-chat`

### Option 2: Using Ollama (Local)

1. Install Ollama from https://ollama.ai
2. Start the Ollama service: `ollama serve`
3. Pull a model: `ollama pull llama3.2:3b`
4. Set `LLM_BACKEND=ollama` in `.env` and `OLLAMA_HOST=localhost:11434`

## Installation

```bash
# Clone or navigate to the project directory
cd decision-council

# Install dependencies
go mod tidy

# Build the application
go build -o decision-council

# Run the application
./decision-council
```

## Usage

### Basic Usage

```bash
./decision-council
```

The application will:
1. Initialize a council with 5 unique personas on first run
2. Save the council state to `council_state.json`
3. Prompt you to enter decision prompts
4. Display proposals from each council member
5. Show voting results and the winning solution
6. Persist all decisions to the state file

### Verbose Mode

To see all intermediate interactions and detailed logging (including raw LLM responses):

```bash
./decision-council --verbose
```

This will display:
- Configuration loading details (backend, model, API keys)
- LLM backend availability checks (OpenRouter or Ollama)
- Council member generation and loading with statistics
- **Raw proposal responses** from each council member
- Individual proposal IDs and full content
- **Raw voting responses** from each voter
- Detailed vote counts per proposal
- Statistics updates for each member
- Council member replacements with old/new IDs
- State persistence operations
- Detailed error messages with response content

This is helpful for debugging when:
- Responses don't parse correctly
- Council members aren't voting properly
- Proposals aren't being generated as expected

#### Example Verbose Output with OpenRouter

```
[VERBOSE] Configuration loaded: Backend=openrouter, Model=meta-llama/llama-2-70b-chat, StateFile=./council_state.json
[VERBOSE] Initializing OpenRouter client...
[VERBOSE] Checking OpenRouter availability...
[SUCCESS] OpenRouter is available
[VERBOSE] Loading council state from ./council_state.json...
[SUCCESS] Loaded existing council with 5 members
[VERBOSE]   - Alice (Proposals: 3, Votes: 8, Won: 2)
[VERBOSE]   - Bob (Proposals: 3, Votes: 7, Won: 1)
[VERBOSE]   - Charlie (Proposals: 3, Votes: 9, Won: 2)
[VERBOSE]   - Diana (Proposals: 3, Votes: 6, Won: 0)
[VERBOSE]   - Eve (Proposals: 3, Votes: 5, Won: 0)
Ready for your decision prompts. Type 'quit' to exit.

Enter your prompt: How can we improve team productivity?
[VERBOSE] Processing prompt: How can we improve team productivity?
Council members are deliberating...

[VERBOSE] Requesting proposals from 5 council members...
[VERBOSE] Calling proposal generation for each member...
[VERBOSE] Successfully received 5 proposals
  [Alice] Raw response: Implement time blocking and focused work sessions. This helps team members concentrate on deep work...
  [Bob] Raw response: Use agile sprint methodology with two-week cycles and daily standups...
  [Charlie] Raw response: Automate routine tasks and use project management tools to reduce overhead...
  [Diana] Raw response: Improve communication tools and create documentation standards...
  [Eve] Raw response: Focus on employee wellness programs and work-life balance...

[VERBOSE] Proposal 1 from Alice (ID: 550e8400-e29b-41d4-a716-446655440000): Implement time blocking...
[VERBOSE] Proposal 2 from Bob (ID: 550e8400-e29b-41d4-a716-446655440001): Use agile sprint methodology...
[VERBOSE] Proposal 3 from Charlie (ID: 550e8400-e29b-41d4-a716-446655440002): Automate routine tasks...
[VERBOSE] Proposal 4 from Diana (ID: 550e8400-e29b-41d4-a716-446655440003): Improve communication tools...
[VERBOSE] Proposal 5 from Eve (ID: 550e8400-e29b-41d4-a716-446655440004): Focus on employee wellness...

Voting in progress...
[VERBOSE] Collecting votes from 5 council members on 5 proposals...
[VERBOSE]   [Alice] Voting response: Proposal 1: YES - My proposal on time blocking is practical
Proposal 2: YES - Bob's sprint methodology is solid
Proposal 3: NO - Less relevant
Proposal 4: YES - Good supporting idea
Proposal 5: NO - Too broad
  [Bob] Voting response: Proposal 1: YES - Time blocking supports sprint efficiency
Proposal 2: YES - My approach
Proposal 3: NO - Automation isn't the primary solution
Proposal 4: YES - Communication is critical
Proposal 5: NO - Not directly related to productivity
  [Charlie] Voting response: Proposal 1: YES - Time blocking enables automation
Proposal 2: NO - Sprints can be inefficient
Proposal 3: YES - My approach is best
Proposal 4: YES - Tools support automation
Proposal 5: NO - Wellness isn't about productivity
  [Diana] Voting response: Proposal 1: YES - Clear and structured
Proposal 2: YES - Good framework
Proposal 3: YES - Reduces miscommunication
Proposal 4: YES - My proposal on communication
Proposal 5: NO - Different focus
  [Eve] Voting response: Proposal 1: NO - Ignores human factors
Proposal 2: NO - Rigid structures can harm morale
Proposal 3: NO - Doesn't address root causes
Proposal 4: YES - Communication helps wellness
Proposal 5: YES - My wellness proposal

[VERBOSE] Received 20 total votes
[VERBOSE] Tallying votes...
[VERBOSE]   Alice received 4 votes
[VERBOSE]   Bob received 3 votes
[VERBOSE]   Charlie received 3 votes
[VERBOSE]   Diana received 4 votes
[VERBOSE]   Eve received 2 votes
[SUCCESS] Winner: Alice with 4 votes

Winner: Alice's proposal with 4 votes
Solution: Implement time blocking and focused work sessions...

[VERBOSE] Updating statistics for all council members...
[VERBOSE]   Alice - Total Votes: 12, Proposals Won: 4, Consecutive Zero: 0
[VERBOSE]   Bob - Total Votes: 10, Proposals Won: 1, Consecutive Zero: 1
[VERBOSE]   Charlie - Total Votes: 12, Proposals Won: 2, Consecutive Zero: 0
[VERBOSE]   Diana - Total Votes: 12, Proposals Won: 0, Consecutive Zero: 1
[VERBOSE]   Eve - Total Votes: 7, Proposals Won: 0, Consecutive Zero: 2
[VERBOSE] Checking for underperforming council members...
[VERBOSE] Saving council state to ./council_state.json...
[VERBOSE] Council state saved successfully
```

### Example Session

```
Initializing council...
Generated 5 council members: [Alice, Bob, Charlie, Diana, Eve]
Ready for your decision prompts. Type 'quit' to exit.

Enter your prompt: How should we improve our API performance?
Council members are deliberating...

[Alice]: Implement caching at multiple layers...
[Bob]: Optimize database queries and add indexing...
[Charlie]: Implement load balancing and horizontal scaling...
[Diana]: Profile the application to find bottlenecks...
[Eve]: Consider using a CDN for static assets...

Voting in progress...

Winner: Charlie's proposal with 3 votes
Solution: Implement load balancing and horizontal scaling...

Enter your next prompt:
```

### Exit

Type `quit` to exit the application.

## Configuration

### Using .env File

Create a `.env` file in the project root (or copy from `.env.example`):

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

#### For OpenRouter (Recommended):
```env
# Use OpenRouter as the backend
LLM_BACKEND=openrouter

# Your OpenRouter API key (get from https://openrouter.ai)
OPEN_ROUTER_KEY=sk-or-xxxx-xxxx-xxxx

# Model to use with OpenRouter
MODEL_NAME=meta-llama/llama-2-70b-chat

# Path to save council state
STATE_FILE=./council_state.json

# Voting configuration
MIN_VOTES_TO_WIN=3
ZERO_VOTE_THRESHOLD=5
```

#### For Ollama (Local):
```env
# Use local Ollama
LLM_BACKEND=ollama

# Ollama API host
OLLAMA_HOST=localhost:11434

# Model to use with Ollama
MODEL_NAME=llama3.2:3b

# Path to save council state
STATE_FILE=./council_state.json

# Voting configuration
MIN_VOTES_TO_WIN=3
ZERO_VOTE_THRESHOLD=5
```

### Using Environment Variables

Alternatively, set environment variables directly:

```bash
# For OpenRouter
export LLM_BACKEND=openrouter
export OPEN_ROUTER_KEY=sk-or-xxxx-xxxx-xxxx
export MODEL_NAME=meta-llama/llama-2-70b-chat

# For Ollama
export LLM_BACKEND=ollama
export OLLAMA_HOST=localhost:11434
export MODEL_NAME=llama3.2:3b

# Common settings
export STATE_FILE=./council_state.json
export MIN_VOTES_TO_WIN=3
export ZERO_VOTE_THRESHOLD=5

./decision-council
```

Environment variables take precedence over `.env` file values.

### Command-Line Arguments

```bash
./decision-council --verbose    # Enable detailed verbose logging with raw responses
./decision-council -h           # Show help message
```

## Architecture

### Core Components

- **Models** (`internal/models/`): Data structures for council state, members, proposals, and voting
- **Persistence** (`internal/persistence/`):
  - `SQLiteStateManager`: SQLite database operations with automatic schema creation
  - `StateManager`: Legacy JSON support (for backward compatibility)
  - `PersistenceBackend`: Interface for swappable persistence backends
  - `export.go`: JSON export/import utilities
- **LLM Clients** (`internal/ollama/`):
  - `Client` for Ollama API communication
  - `OpenRouterClient` for OpenRouter API communication
  - `LLMClient` interface for backend abstraction
- **Supervisor** (`internal/supervisor/`): Persona generation, voting facilitation, member management
- **Council** (`internal/council/`): Proposal generation and voting logic with verbose logging
- **Config** (`internal/config/`): Environment variable and .env file loading
- **Logger** (`internal/logger/`): Structured logging with verbose support

### Workflow

1. **Initialization**: Supervisor generates 5 unique council member personas
2. **Proposal Generation**: Each member generates a proposal for the user prompt
3. **Voting**: All members vote on all proposals (including their own)
4. **Decision**: Majority rule (3+ votes) determines the winning proposal
5. **Statistics**: Vote counts and performance metrics are updated
6. **Replacement**: Members with 5+ consecutive zero-vote rounds are replaced
7. **Persistence**: All state is saved to SQLite database for efficient recovery

## Persistence & Database

### SQLite Database

The application now uses **SQLite** for efficient, structured data persistence:

- **Database File**: `council_state.db` (created automatically)
- **Advantages**:
  - ACID compliance for data integrity
  - Efficient querying and indexing
  - Better performance with larger datasets
  - Structured schema for reliability
  - Easy to extend with new features

### Automatic JSON Migration

If you have an existing JSON state file (`council_state.json`), the application will:

1. **Automatically detect** the JSON file on first run
2. **Create** a new SQLite database (`council_state.db`)
3. **Migrate all data** from JSON to SQLite
4. **Backup** the original JSON file as `council_state.json.backup`

This happens transparently - no manual migration needed!

### Database Schema

The SQLite database has the following tables:

- **config**: Stores the current model name
- **council_members**: Stores member profiles and statistics
- **decisions**: Stores decision records with prompts and outcomes
- **proposals**: Stores individual proposals linked to decisions
- **votes**: Stores voting records linked to decisions and proposals

### Exporting Data

To export the current state back to JSON for backup or debugging:

```go
import "example.com/decision-council/internal/persistence"

// Export current council state to JSON
council, _ := stateManager.Load()
persistence.ExportToJSON(council, "backup.json")
```

### State File Format

When exported to JSON, the format is:

```json
{
  "model": "meta-llama/llama-2-70b-chat",
  "council_members": [
    {
      "id": "uuid",
      "name": "Member Name",
      "system_prompt": "Full persona description...",
      "created_at": "2025-12-03T12:00:00Z",
      "statistics": {
        "proposals_made": 5,
        "votes_received": 12,
        "consecutive_zero_votes": 0,
        "proposals_won": 2
      }
    }
  ],
  "history": [
    {
      "prompt": "User prompt",
      "timestamp": "2025-12-03T12:00:00Z",
      "proposals": [...],
      "votes": [...],
      "winner_id": "proposal_id",
      "winner_name": "Member Name",
      "vote_count": 3
    }
  ]
}
```

## Performance Management

- **Tracking**: Each member's votes and successful proposals are tracked
- **Metrics**: Consecutive zero-vote rounds indicate performance issues
- **Replacement Threshold**: Default is 5 consecutive rounds with zero votes
- **New Members**: Replacement members are generated with fresh statistics

## Error Handling

The application gracefully handles:
- Ollama connection failures
- Invalid or corrupted state files
- Model availability issues
- Timeout handling for LLM responses
- Consensus failures (no proposal reaches minimum votes)

## Troubleshooting

### OpenRouter Issues

#### "OPEN_ROUTER_KEY is not set"
- Get your API key from https://openrouter.ai
- Set it in `.env`: `OPEN_ROUTER_KEY=sk-or-xxxx-xxxx-xxxx`
- Or set environment variable: `export OPEN_ROUTER_KEY=sk-or-xxxx-xxxx-xxxx`
- Run with `--verbose` to see configuration details

#### "OpenRouter is not available"
- Check your API key is valid and active at https://openrouter.ai
- Ensure you have credits in your OpenRouter account
- Check internet connection
- Run with `--verbose` to see detailed API responses

#### "Failed to parse 5 personas from response"
- OpenRouter response format may vary from expected
- Run with `--verbose` to see raw response from the API
- The system prompt is strict about format - see actual response to debug
- Try a different OpenRouter model if it persists

### Ollama Issues

#### "Ollama is not available"
- Ensure Ollama is running: `ollama serve`
- Check the host setting in `.env` or via `OLLAMA_HOST=localhost:11434`
- Run with `--verbose` to see detailed connection attempts

#### "Model not available"
- Pull the model: `ollama pull llama3.2:3b`
- Or set a different model in `.env`: `MODEL_NAME=<model-name>`
- Run with `--verbose` to see which model is being requested

### General Issues

#### "No proposal reached consensus"
- The voting system requires 3+ votes for a winner (configurable via `MIN_VOTES_TO_WIN`)
- Try rephrasing your prompt for better differentiation
- Check if council members are generating quality proposals
- Run with `--verbose` to see individual vote counts and raw responses

#### "Failed to generate proposals"
- Run with `--verbose` to see detailed error messages and raw LLM responses
- Check that your LLM backend (OpenRouter/Ollama) is working correctly
- Check model name is correct for your backend
- If OpenRouter: Ensure API key is valid
- If Ollama: Ensure the model is installed and Ollama is running

#### Configuration Issues
- Ensure `.env` file exists in the project root (or use environment variables)
- Check `.env` syntax: one setting per line, no spaces around `=`
- Environment variables override `.env` values
- Run with `--verbose` to see loaded configuration values

#### State File Issues
- If the state file is corrupted, delete it and restart the application to regenerate
- Ensure the `STATE_FILE` path is writable
- Run with `--verbose` to see state loading and saving operations

#### Debugging Voting Issues
- Run with `--verbose` to see raw voting responses from council members
- Check that members understand the voting format
- The system prompts include warnings about deletion - members should be motivated to vote carefully

## Development

### Running Tests

```bash
go test ./...
```

### Project Structure

```
decision-council/
├── main.go              # CLI loop and orchestration
├── go.mod              # Go module definition
├── council_state.json  # Persistent state (created on first run)
└── internal/
    ├── models/         # Data structures
    ├── persistence/    # State save/load
    ├── ollama/         # LLM API client
    ├── supervisor/     # Persona generation and voting
    ├── council/        # Proposal generation
    └── config/         # Configuration loading
```

## Future Enhancements

- Web interface for council management
- Multiple council configurations
- Export decision history to CSV/reports
- Analytics dashboard with voting patterns
- Custom persona templates
- Rate limiting and batch operations
- Distributed council support

## License

MIT
