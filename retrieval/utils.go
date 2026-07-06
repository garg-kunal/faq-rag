package retrieval

import (
	"fmt"
	"sort"
	"strings"
)

func rerankResults(query string, results []SearchResult) []SearchResult {
	queryWords := strings.Fields(strings.ToLower(query))

	// Score each chunk based on how many query words it contains
	for i := range results {
		chunkText := strings.ToLower(results[i].Text)
		score := 0
		for _, word := range queryWords {
			if strings.Contains(chunkText, word) {
				score++
			}
		}
		results[i].Score = score
	}

	// Sort by score (highest first)
	sort.SliceStable(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// Return top 3
	if len(results) > 3 {
		return results[:3]
	}
	return results
}

func finalPrompt(query string, results []SearchResult) string {
	var contextBuilder strings.Builder
	for _, chunk := range results {
		contextBuilder.WriteString("- " + chunk.Text + "\n")
	}

	// 🚀 THE FIX: A robust, conversational prompt template
	return fmt.Sprintf(`You are a helpful, professional AI technical assistant. 
Your goal is to answer the user's question clearly and conversationally in complete sentences.

RULES:
1. You must base your answer ONLY on the provided context.
2. Do not just copy-paste the text; explain it naturally.
3. If the context does not contain the answer, politely say "I don't have enough information in my knowledge base to answer that."

CONTEXT:
%s

USER QUESTION: %s

ASSISTANT ANSWER:`, contextBuilder.String(), query)

}
