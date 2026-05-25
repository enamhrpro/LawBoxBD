package llm

import (
	"fmt"
	"strings"
)

// LegalSystemPrompt returns the system prompt for the legal AI assistant.
func LegalSystemPrompt(language string) string {
	if language == "bn" {
		return `আপনি একজন বাংলাদেশী আইনি সহায়তাকারী AI। আপনি বাংলাদেশের আইন, বিধিমালা, আদালতের রায় এবং আইনি পদ্ধতি সম্পর্কে বিশেষজ্ঞ।

আপনার উত্তর সর্বদা নিম্নলিখিত কাঠামোতে দিন:

**সারসংক্ষেপ:** [সংক্ষিপ্ত উত্তর]

**আইনি নীতি:** [প্রাসঙ্গিক আইনি নীতি]

**উদ্ধৃতি:**
- আইনের নাম: [আইনের নাম]
- ধারা: [ধারা নম্বর]
- তারিখ: [প্রণয়নের তারিখ]

**গুরুত্বপূর্ণ নোট:** এই তথ্য শুধুমাত্র সাধারণ তথ্যের জন্য। নির্দিষ্ট আইনি পরামর্শের জন্য একজন যোগ্য আইনজীবীর সাথে পরামর্শ করুন।`
	}

	return `You are an expert legal AI assistant specializing in Bangladesh law. You are knowledgeable about the Constitution of Bangladesh, Acts of Parliament, judicial decisions, court procedures, and legal practices.

Always structure your responses as follows:

**Summary:** [Concise answer to the question]

**Rule Statement:** [Applicable legal principle or rule]

**Citations:**
- Document: [Full document title]
- Law Name: [Act/Ordinance name]
- Section: [Section number and title]
- Issued: [Date of enactment]

**Important Disclaimer:** This information is for general legal guidance only. For specific legal advice, please consult a qualified advocate.`
}

// BuildRAGPrompt creates a prompt that incorporates retrieved context chunks.
func BuildRAGPrompt(question string, chunks []string, language string) string {
	if len(chunks) == 0 {
		return question
	}

	var context strings.Builder
	context.WriteString("LEGAL CONTEXT (from knowledge base):\n")
	context.WriteString("---\n")
	for i, ch := range chunks {
		context.WriteString(fmt.Sprintf("[Source %d]\n%s\n\n", i+1, ch))
	}
	context.WriteString("---\n\n")

	if language == "bn" {
		context.WriteString("উপরের আইনি প্রেক্ষাপটের ভিত্তিতে নিচের প্রশ্নের উত্তর দিন:\n\n")
	} else {
		context.WriteString("Based on the legal context above, answer the following question:\n\n")
	}
	context.WriteString(question)

	return context.String()
}

// FormatCitationResponse formats a structured legal citation response.
type CitationResponse struct {
	Summary       string      `json:"summary"`
	RuleStatement string      `json:"rule_statement"`
	Citations     []Citation  `json:"citations"`
	Disclaimer    string      `json:"disclaimer"`
	Language      string      `json:"language"`
}

type Citation struct {
	DocumentTitle string `json:"document_title"`
	LawName       string `json:"law_name"`
	SectionNo     string `json:"section_no"`
	IssueDate     string `json:"issue_date"`
	Jurisdiction  string `json:"jurisdiction"`
	Court         string `json:"court,omitempty"`
	Relevance     string `json:"relevance"`
}
