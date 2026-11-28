package usagesource

import (
	"github.com/sortie-ai/sortie/internal/agent/agentcore"
	"github.com/sortie-ai/sortie/internal/agent/usage"
)

// antigravityHandshakeName is the name Antigravity CLI reports in its
// initialize handshake.
const antigravityHandshakeName = "Antigravity ACP Server"

// antigravityExecutableNames are the names the runtime's executable is
// installed under: the installer links agy, and the release archive ships the
// binary as antigravity.
var antigravityExecutableNames = []string{"agy", "antigravity"}

func init() {
	Declarations.Register(antigravityHandshakeName, Declaration{
		Live: usage.Source{
			Category: usage.SourceProtocol,
			Strategy: usage.StrategyLive,
			Spend: usage.SpendDeclaration{
				Shape:             usage.SpendPerTurn,
				CacheInInput:      false,
				ReasoningInOutput: true,
				// The first turn of a session the runtime creates also asks a
				// model to title the conversation, and the prompt result
				// leaves that request out. No setting turns it off and no
				// source records it, and the same holds for requests made by
				// the runtime's subagents.
				LowerBound: true,
			},
		},
		PromptSpend: standardPromptSpend,
		Launches:    antigravityLaunches,
	})
}

// antigravityLaunches reports whether the configured command names the
// runtime under either of its executable names.
func antigravityLaunches(target agentcore.LaunchTarget) bool {
	for _, name := range antigravityExecutableNames {
		if commandNamesRuntime(target, name) {
			return true
		}
	}
	return false
}
