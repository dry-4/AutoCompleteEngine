package core

import (
	"time"
)

// SuggestionType represents different types of completions
type SuggestionType int

const (
	Unkown SuggestionType = iota
	Keyword
	Variable
	Function
	Class
	Method
	Builtin
	UserDefined
	Snippet
)

// Context represents the current editing context 
type Context struct {
	Text string `json:"text"`
	Position int `json:"position"`
	Language string `json:"language`
	CurrentScope   string   `json:"current_scope"`
    PrecedingTokens []string `json:"preceding_tokens"`
    Line           string   `json:"line"`
    Column         int      `json:"column"`
    FilePath       string   `json:"file_path"`
    ProjectRoot    string   `json:"project_root"`
}

// Suggestion represents a completion suggestion 
type Suggestion struct {
    Word        string         `json:"word"`
    Frequency   int           `json:"frequency"`
    Score       float64       `json:"score"`
    Type        SuggestionType `json:"type"`
    Description string        `json:"description"`
    LastUsed    time.Time     `json:"last_used"`
    Source      string        `json:"source"`
    Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

/ LanguageProvider interface for language-specific completions
type LanguageProvider interface {
    GetKeywords() []string
    GetBuiltins() []string
    GetCommonPatterns() []string
    GetLanguageName() string
    IsValidIdentifier(word string) bool
    GetScopeDelimiters() (open, close string)
    GetCommentSyntax() (single, multiStart, multiEnd string)
}

// ContextAnalyzer interface for context analysis
type ContextAnalyzer interface {
    AnalyzeContext(context *Context) error
    GetContextualSuggestions(context *Context) []string
    UpdatePatterns(pattern string, words []string)
    GetScopeAt(text string, position int) string
}

// TrieInterface defines trie operations
type TrieInterface interface {
    Insert(word string, frequency int, suggType SuggestionType, description string) error
    Search(prefix string) ([]Suggestion, error)
    Update(word string) error
    Delete(word string) error
    Size() int
    Clear()
}

// AutoCompleteInterface defines the main engine interface
type AutoCompleteInterface interface {
    GetSuggestions(prefix string, context *Context) ([]Suggestion, error)
    AddEntry(word string, frequency int, suggType SuggestionType) error
    SetLanguage(language string) error
    UpdateFrequency(word string) error
    LearnFromUsage(selectedWord string, context *Context) error
    GetStatistics() map[string]interface{}
    SaveState() error
    LoadState() error
}

// Storage interface for persistence
type Storage interface {
    Save(key string, data interface{}) error
    Load(key string, data interface{}) error
    Delete(key string) error
    Exists(key string) bool
    Close() error
}