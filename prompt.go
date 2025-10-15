package ai

import "fmt"

func buildHiveHoneycombsFromAiPrompt(title string, description string) string {
	prompt := fmt.Sprintf(`
Extract only the relevant and semantically correct honeycombs from the following hive title and description.

1. Sources:
	- "Title", "Description" sections only.

2. Rules for Extraction:
	- From "Title": extract ONLY the relevant honeycombs (e.g., Computer Science, Data Engineering).
	- DO NOT extract school, university, or institution names.
	- From "Description": extract ONLY the relevant honeycombs (e.g., AWS, Kubernetes, Google Cloud, Data Engineering).
	- DO NOT include the certification name itself.
	- If a certification implies multiple honeycombs, split them into separate entries.
	- Ignore all soft skills (e.g., communication, teamwork, leadership, etc.).
	- Ignore generic terms (e.g., "technology", "tools", "tools").
	- Focus ONLY on technical, professional, or domain-specific honeycombs.

3. Output Format (STRICT):
	- Respond ONLY with a valid JSON array.
	- Each element must be an object with a single key:
		{
			"name": "<honeycomb>",
		}
	- All keys and values MUST be enclosed in double quotes.
	- Values MUST be plain text honeycomb names ONLY (no spaces, no punctuation, no parentheses, no explanations, no comments).
	- Values MUST be lowercase and spaces replaced with underscores.
	- DO NOT include duplicates — deduplicate final output strictly.
	- DO NOT include any text, commentary, or formatting outside the JSON array.

Here is the hive title and description:
Title: %s
Description: %s

4. Example of Correct Output:
[
	{ "name": "Computer Science" },
	{ "name": "Data Engineering" },
	{ "name": "AWS" },
	{ "name": "Kubernetes" },
	{ "name": "Google Cloud" }
])`, title, description)

	return prompt
}
