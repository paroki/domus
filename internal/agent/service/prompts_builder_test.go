package service

import (
	"context"
	"testing"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/agent/domain"
	"github.com/stretchr/testify/require"
)

func TestBuildGenModelInput_PreservesMiddlewareInstruction(t *testing.T) {
	fn := BuildGenModelInput("Base Gabriel prompt", PromptContext{
		UserName:   "Budi",
		ParokiName: "St. Yosep",
	})
	input := &adk.AgentInput{
		Messages: []*schema.Message{schema.UserMessage("Halo")},
	}

	msgs, err := fn(context.Background(), "## Available Skills\n- user-onboarding", input)
	require.NoError(t, err)
	require.Len(t, msgs, 2)
	require.Equal(t, schema.System, msgs[0].Role)
	require.Contains(t, msgs[0].Content, "Base Gabriel prompt")
	require.Contains(t, msgs[0].Content, "## Available Skills\n- user-onboarding")
	require.Equal(t, schema.UserMessage("Halo"), msgs[1])

	// Empty instruction does not add trailing blank noise.
	msgsNoInstr, err := fn(context.Background(), "   ", input)
	require.NoError(t, err)
	require.NotContains(t, msgsNoInstr[0].Content, "Available Skills")
}

func TestMergeUniqueMemories(t *testing.T) {
	id1 := uuid.New()
	id2 := uuid.New()
	id3 := uuid.New()

	pref := []domain.MemoryResponse{
		{ID: id1, Category: domain.MemoryCategoryPreference, Content: "Panggilan: Pak Budi"},
		{ID: id2, Category: domain.MemoryCategoryPreference, Content: "Tone: santai"},
	}
	rel := []domain.MemoryResponse{
		{ID: id2, Category: domain.MemoryCategoryPreference, Content: "Tone: santai"},
		{ID: id3, Category: domain.MemoryCategoryFact, Content: "Ketua lingkungan"},
	}

	merged := mergeUniqueMemories(pref, rel)
	require.Len(t, merged, 3)
	require.Equal(t, id1, merged[0].ID)
	require.Equal(t, id2, merged[1].ID)
	require.Equal(t, id3, merged[2].ID)
}
