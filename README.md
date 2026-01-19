# Kitchen Assistant 🍳

An AI-powered cooking assistant that helps with steak preparation using LLM tool calling capabilities. Supports both OpenAI GPT-4 and Anthropic Claude models.

## 🚀 Quick Start

### Prerequisites

1. **Install Go** (version 1.21+)
   ```bash
   # macOS
   brew install go
   
   # Linux
   wget https://go.dev/dl/go1.21.linux-amd64.tar.gz
   sudo tar -C /usr/local -xzf go1.21.linux-amd64.tar.gz
   export PATH=$PATH:/usr/local/go/bin
   
   # Windows - Download from https://golang.org/dl/
   ```

2. **Set Environment Variables**
   ```bash
   export OPENAI_API_KEY="your_openai_api_key"
   export ANTHROPIC_API_KEY="your_anthropic_api_key"
   ```

### Build & Run

```bash
# Clone and navigate
git clone <repository-url>
cd dima

# Install dependencies
go mod tidy

# Build the application
go build ./cmd/app

# Run with OpenAI (default)
./app

# Run with specific LLM provider
./app -l openai     # Use OpenAI GPT-4
./app -l anthropic  # Use Anthropic Claude

# Verbose mode
./app -v
```

## 📁 Project Structure

```
├── cmd/app/          # Application entry point
│   └── main.go       # Main executable
├── internal/         # Private application code
│   ├── agents/       # AI agent implementations
│   └── tools/        # Cooking tools and functions
├── pkg/             # Public packages
│   ├── llm/         # LLM providers (OpenAI, Anthropic)
│   ├── registry/    # Tool registry system
│   └── utils/       # Utilities and helpers
└── go.mod           # Go module dependencies
```

## 🔧 How It Works

The Kitchen Assistant uses **function calling** to provide interactive cooking guidance:

### Core Components

1. **LLM Providers** (`pkg/llm/`)
   - OpenAI GPT-4o integration
   - Anthropic Claude integration
   - Unified interface for both providers

2. **Tool Registry** (`pkg/registry/`)
   - Dynamic tool registration
   - JSON schema validation
   - Concurrent tool execution

3. **Cooking Tools** (`internal/tools/`)
   - `RecipeLookup` - Recipe recommendations
   - `CookingProfileSet` - Generates structured cooking profiles
   - `FlipSteak` - Steak flipping guidance
   - `HeatControl` - Temperature management
   - `ThermometerRead` - Temperature monitoring
   - `TimerSet` - Cooking timers

### Tool Flow

```
User Query → LLM → Function Calls → Tool Execution → Results → LLM Response
```

## 💡 Usage Examples

```bash
# Start cooking session
go run ./cmd/app -l openai

User: I want rare steak!
[Agent] recipe_lookup("rare") → {"target_temp": 125}
[Agent] heat_control("high") → Heat set to high
Agent: High heat for searing...

User: what's next?
[Agent] flip_steak() → Steak flipped
[Agent] timer_set(4) → Timer set for 4 minutes
Agent: Medium heat for 4 minutes, then check temp.

User: check temperature
[Agent] thermometer_read() → {"temperature": 138, "unit": "F"}
Agent: 138°F - perfect! Enjoy your steak!
```

## 🛠️ Development

### 📋 Requirements

- Go 1.21+
- OpenAI API key (for GPT-4o)
- Anthropic API key (for Claude)
- Internet connection

---

*Built with ❤️ using Go and AI function calling*
