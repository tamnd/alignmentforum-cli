package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/alignmentforum-cli/alignmentforum"
)

// knownTags is the curated AF research tag list.
var knownTags = []alignmentforum.Tag{
	{Rank: 1, Name: "AI Safety", URL: "https://www.alignmentforum.org/tag/ai-safety"},
	{Rank: 2, Name: "Alignment", URL: "https://www.alignmentforum.org/tag/alignment"},
	{Rank: 3, Name: "RLHF", URL: "https://www.alignmentforum.org/tag/rlhf"},
	{Rank: 4, Name: "Interpretability", URL: "https://www.alignmentforum.org/tag/interpretability"},
	{Rank: 5, Name: "AI Governance", URL: "https://www.alignmentforum.org/tag/ai-governance"},
	{Rank: 6, Name: "Agent Foundations", URL: "https://www.alignmentforum.org/tag/agent-foundations"},
	{Rank: 7, Name: "Inner Alignment", URL: "https://www.alignmentforum.org/tag/inner-alignment"},
	{Rank: 8, Name: "Outer Alignment", URL: "https://www.alignmentforum.org/tag/outer-alignment"},
	{Rank: 9, Name: "Corrigibility", URL: "https://www.alignmentforum.org/tag/corrigibility"},
	{Rank: 10, Name: "Deceptive Alignment", URL: "https://www.alignmentforum.org/tag/deceptive-alignment"},
	{Rank: 11, Name: "Embedded Agency", URL: "https://www.alignmentforum.org/tag/embedded-agency"},
	{Rank: 12, Name: "Decision Theory", URL: "https://www.alignmentforum.org/tag/decision-theory"},
	{Rank: 13, Name: "Logical Uncertainty", URL: "https://www.alignmentforum.org/tag/logical-uncertainty"},
	{Rank: 14, Name: "Sycophancy", URL: "https://www.alignmentforum.org/tag/sycophancy"},
	{Rank: 15, Name: "Scalable Oversight", URL: "https://www.alignmentforum.org/tag/scalable-oversight"},
	{Rank: 16, Name: "Constitutional AI", URL: "https://www.alignmentforum.org/tag/constitutional-ai"},
	{Rank: 17, Name: "Debate", URL: "https://www.alignmentforum.org/tag/debate-ai-safety-technique"},
	{Rank: 18, Name: "Iterated Amplification", URL: "https://www.alignmentforum.org/tag/iterated-amplification"},
	{Rank: 19, Name: "Myopic Training", URL: "https://www.alignmentforum.org/tag/myopic-training"},
	{Rank: 20, Name: "Mesa-Optimization", URL: "https://www.alignmentforum.org/tag/mesa-optimization"},
	{Rank: 21, Name: "Eliciting Latent Knowledge", URL: "https://www.alignmentforum.org/tag/eliciting-latent-knowledge"},
	{Rank: 22, Name: "Model Evaluation", URL: "https://www.alignmentforum.org/tag/model-evaluation"},
	{Rank: 23, Name: "Robustness", URL: "https://www.alignmentforum.org/tag/robustness"},
	{Rank: 24, Name: "Value Learning", URL: "https://www.alignmentforum.org/tag/value-learning"},
	{Rank: 25, Name: "Cooperative AI", URL: "https://www.alignmentforum.org/tag/cooperative-ai"},
}

func (a *App) tagsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tags",
		Short: "List curated AI safety research tags",
		RunE: func(cmd *cobra.Command, _ []string) error {
			tags := knownTags
			n := a.effectiveLimit(0)
			if n > 0 && n < len(tags) {
				tags = tags[:n]
			}
			return a.renderOrEmpty(tags, len(tags))
		},
	}
}
