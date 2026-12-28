package content

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed assets/texts/en/*.json
var fs embed.FS

type Lesson struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Level string   `json:"level"`
	Keys  []string `json:"keys"`
	Text  string   `json:"text"`
}

type LessonSet struct {
	Lang    string   `json:"lang"`
	Layout  string   `json:"layout"`
	Lessons []Lesson `json:"lessons"`
}

type WordSet struct {
	Lang  string   `json:"lang"`
	Words []string `json:"words"`
}

type SentenceSet struct {
	Lang      string   `json:"lang"`
	Sentences []string `json:"sentences"`
}

type Paragraph struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

type ParagraphSet struct {
	Lang       string      `json:"lang"`
	Paragraphs []Paragraph `json:"paragraphs"`
}

func LoadLessons(lang string) (*LessonSet, error) {
	b, err := fs.ReadFile(fmt.Sprintf("assets/texts/%s/lessons.json", lang))
	if err != nil {
		return nil, err
	}
	var s LessonSet
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func LoadWords(lang string) (*WordSet, error) {
	b, err := fs.ReadFile(fmt.Sprintf("assets/texts/%s/words.json", lang))
	if err != nil {
		return nil, err
	}
	var s WordSet
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func LoadSentences(lang string) (*SentenceSet, error) {
	b, err := fs.ReadFile(fmt.Sprintf("assets/texts/%s/sentences.json", lang))
	if err != nil {
		return nil, err
	}
	var s SentenceSet
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func LoadParagraphs(lang string) (*ParagraphSet, error) {
	b, err := fs.ReadFile(fmt.Sprintf("assets/texts/%s/paragraphs.json", lang))
	if err != nil {
		return nil, err
	}
	var s ParagraphSet
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}