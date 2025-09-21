package main

import (
	"bytes"
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
)

// OpenAI API request and response structs
type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

// TemplateData holds the data to be passed to the HTML template
type TemplateData struct {
	Summary      string
	ActionItems  string
	OriginalText string
}

var tmpl *template.Template

func main() {
	// Load the HTML template
	tmpl = template.Must(template.ParseFiles("templates/index.html"))

	// HTTP handlers
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/summarize", summarizeHandler)

	log.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl.Execute(w, nil)
}

func summarizeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	notes := r.FormValue("notes")
	if notes == "" {
		tmpl.Execute(w, TemplateData{OriginalText: notes})
		return
	}

	summary, actionItems := callOpenAI(notes)

	data := TemplateData{
		Summary:      summary,
		ActionItems:  actionItems,
		OriginalText: notes,
	}
	tmpl.Execute(w, data)
}

func callOpenAI(notes string) (string, string) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Println("OPENAI_API_KEY not set")
		return "Error: OPENAI_API_KEY not set.", "Please set the environment variable."
	}

	prompt := "Please summarize the following meeting notes. Format the output in Markdown. Include a 'Summary' section with 3-5 bullet points, and an 'Action Items' section listing any action items with their owners.\n\n" + notes

	reqBody := OpenAIRequest{
		Model: "gpt-3.5-turbo",
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
	}

	reqBytes, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf("Error marshalling request: %v", err)
		return "Error creating request.", ""
	}

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(reqBytes))
	if err != nil {
		log.Printf("Error creating new request: %v", err)
		return "Error creating request.", ""
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error making request to OpenAI: %v", err)
		return "Error communicating with OpenAI.", ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v", err)
		return "Error reading OpenAI response.", ""
	}

	var openAIResp OpenAIResponse
	if err := json.Unmarshal(body, &openAIResp); err != nil {
		log.Printf("Error unmarshalling response: %v", err)
		return "Error parsing OpenAI response.", ""
	}

	if len(openAIResp.Choices) > 0 {
		// This is a simplified parsing. You might need to adjust based on the actual response format.
		// For now, we assume the whole content is the summary and action items combined.
		// A more robust solution would be to ask the model to format the output in a specific way (e.g., JSON).
		content := openAIResp.Choices[0].Message.Content
		// You would ideally split this into summary and action items.
		// For this simple example, we'll just return the whole content as the summary.
		return content, "" // Returning empty action items for now.
	}

	return "No summary found.", ""
}
