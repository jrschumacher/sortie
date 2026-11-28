package usagesource

import (
	"strings"
	"testing"

	"github.com/sortie-ai/sortie/internal/agent/agentcore"
	"github.com/sortie-ai/sortie/internal/agent/usage"
	"github.com/sortie-ai/sortie/internal/domain"
)

func TestAntigravityLaunchesMatchesTheCommandLine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		command string
		args    string
		want    bool
	}{
		{"installer link", "/Users/u/.local/bin/agy", "acp --dangerously-skip-permissions", true},
		{"release archive binary", "/opt/antigravity-cli/antigravity", "acp", true},
		{"windows executable", `C:\Users\u\AppData\Local\agy\agy.exe`, "acp", true},
		{"wrapper script naming it bare", "/tmp/t/capture.sh", "agy acp", true},
		{"preceded by an inline assignment", "/usr/bin/env", "AGY_CLI_DISABLE_AUTO_UPDATE=true agy acp", true},
		{"a model flag's bare option value", "/usr/local/bin/opencode", "acp --model antigravity", false},
		{"another runtime", "/usr/local/bin/gemini", "--acp", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			target := agentcore.LaunchTarget{Command: tt.command, Args: strings.Fields(tt.args)}

			if got := antigravityLaunches(target); got != tt.want {
				t.Errorf("antigravityLaunches(%+v) = %v, want %v", target, got, tt.want)
			}
		})
	}
}

// TestAntigravityLiveReadingAddsCacheOutsideInput settles prompt results the
// runtime sent against a scripted model whose answers carried known counts.
func TestAntigravityLiveReadingAddsCacheOutsideInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, result string
		want         domain.TokenUsage
	}{
		// One answer of prompt 101 with 11 cached, candidates 7, thoughts 3:
		// the result reports input 90 outside the cache and output 10 with
		// the thoughts inside it.
		{"one model request", "antigravity-prompt-result-one-request.json", domain.TokenUsage{InputTokens: 101, OutputTokens: 10, TotalTokens: 111, CacheReadTokens: 11}},
		// A tool call answered with prompt 100, candidates 5, then prompt 200
		// with 50 cached, candidates 9, thoughts 4: the result sums the turn.
		{"two model requests around a tool call", "antigravity-prompt-result-tool-turn.json", domain.TokenUsage{InputTokens: 300, OutputTokens: 18, TotalTokens: 318, CacheReadTokens: 50}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			declaration := mustDeclaration(t, antigravityHandshakeName)
			ledger, err := usage.NewLedger(declaration.Live, declaration.Records)
			if err != nil {
				t.Fatalf("NewLedger: %v", err)
			}
			ledger.SessionCreated()
			live := declaration.PromptSpend([]byte(readFixture(t, tt.result)))

			got := ledger.Settle(usage.TurnEnd{Replied: true, ModelReached: true}, live, usage.RecordsRead{})

			if got.Run != tt.want {
				t.Errorf("Settle(%s) run = %+v, want %+v", tt.result, got.Run, tt.want)
			}
			if got.Complete {
				t.Errorf("Settle(%s) complete = true, want a lower bound: the runtime's title request is in no source", tt.result)
			}
		})
	}
}

func TestAntigravityPerTurnReadingsDoNotAccumulate(t *testing.T) {
	t.Parallel()

	declaration := mustDeclaration(t, antigravityHandshakeName)
	ledger, err := usage.NewLedger(declaration.Live, declaration.Records)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	ledger.SessionCreated()
	// The runtime answered two identical turns with identical results, so a
	// reading read as cumulative would leave the run at one turn's counts.
	result := []byte(readFixture(t, "antigravity-prompt-result-one-request.json"))

	for turn := int64(1); turn <= 2; turn++ {
		got := ledger.Settle(usage.TurnEnd{Replied: true, ModelReached: true}, declaration.PromptSpend(result), usage.RecordsRead{})

		want := domain.TokenUsage{InputTokens: 101 * turn, OutputTokens: 10 * turn, TotalTokens: 111 * turn, CacheReadTokens: 11 * turn}
		if got.Run != want {
			t.Errorf("turn %d: Settle run = %+v, want %+v, every turn's own counts added", turn, got.Run, want)
		}
	}
}

func TestAntigravityProviderErrorCarriesNoFigure(t *testing.T) {
	t.Parallel()

	declaration := mustDeclaration(t, antigravityHandshakeName)

	// The runtime ends a turn the provider refused with end_turn and no usage,
	// writing the error only as agent text.
	if got := declaration.PromptSpend([]byte(readFixture(t, "antigravity-prompt-result-provider-error.json"))); got != nil {
		t.Errorf("PromptSpend(provider error) = %s, want nil: no figure, never a measured zero", spendJSON(t, got))
	}
}

func TestAntigravityPromptSpendReadsAnAbsentMemberAsUnknown(t *testing.T) {
	t.Parallel()

	declaration := mustDeclaration(t, antigravityHandshakeName)

	got := declaration.PromptSpend([]byte(`{"stopReason":"end_turn","usage":{"inputTokens":90,"outputTokens":10}}`))

	if got == nil || got.CacheRead != nil || got.CacheWrite != nil {
		t.Errorf("PromptSpend(no cache members) = %s, want cache counts unknown: the runtime sends every member, zeros included", spendJSON(t, got))
	}
}
