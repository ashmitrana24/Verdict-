package models

import (
	"time"
)

// UserHandle represents a user identified by their Codeforces handle
type UserHandle struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CFHandle  string    `json:"cfHandle" gorm:"uniqueIndex;not null"`
	CFRating  int       `json:"cfRating"`
	CFRank    string    `json:"cfRank"`
	CFAvatar  string    `json:"cfAvatar"`
	MaxRating int       `json:"maxRating"`
	MaxRank   string    `json:"maxRank"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Topic represents a competitive programming topic/category
type Topic struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"not null"`
	Slug        string    `json:"slug" gorm:"uniqueIndex;not null"`
	Description string    `json:"description"`
	Icon        string    `json:"icon"`
	Order       int       `json:"order" gorm:"not null"`
	Color       string    `json:"color"` // Hex color for UI
	ParentID    *uint     `json:"parentId" gorm:"index"`
	PositionX   float64   `json:"positionX"`
	PositionY   float64   `json:"positionY"`
	Problems    []Problem `json:"problems,omitempty" gorm:"foreignKey:TopicID"`
}

// Problem represents a Codeforces problem in our curated sheet
type Problem struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	CFContestID int    `json:"cfContestId" gorm:"not null"`
	CFIndex     string `json:"cfIndex" gorm:"not null"`
	Name        string `json:"name" gorm:"not null"`
	Rating      int    `json:"rating"`
	Tags        string `json:"tags"`
	TopicID     uint   `json:"topicId" gorm:"index"`
	URL         string `json:"url"`
	Order       int    `json:"order"`
	SolvedCount int    `json:"solvedCount"`
	Difficulty  string `json:"difficulty"` // "easy", "medium", "hard" within the topic
}

// UserProgress tracks a user's progress on problems
type UserProgress struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	CFHandle  string     `json:"cfHandle" gorm:"index;not null"`
	ProblemID uint       `json:"problemId" gorm:"index;not null"`
	Status    string     `json:"status" gorm:"not null;default:'todo'"` // "solved", "attempted", "todo"
	Verdict   string     `json:"verdict"`                               // "AC", "WA", "TLE", etc.
	Language  string     `json:"language"`
	SolvedAt  *time.Time `json:"solvedAt,omitempty"`
	Problem   Problem    `json:"problem,omitempty" gorm:"foreignKey:ProblemID"`
}

// RatingGroup groups problems by CF rating for the CP-31 style view
type RatingGroup struct {
	Rating   int       `json:"rating"`
	Problems []Problem `json:"problems"`
}

// --- API response types ---

type TopicWithProgress struct {
	Topic         Topic `json:"topic"`
	TotalProblems int   `json:"totalProblems"`
	SolvedCount   int   `json:"solvedCount"`
	Percentage    int   `json:"percentage"`
}

type DashboardStats struct {
	CFHandle      string              `json:"cfHandle"`
	CFRating      int                 `json:"cfRating"`
	CFRank        string              `json:"cfRank"`
	CFAvatar      string              `json:"cfAvatar"`
	MaxRating     int                 `json:"maxRating"`
	MaxRank       string              `json:"maxRank"`
	TotalSolved   int                 `json:"totalSolved"`
	TotalProblems int                 `json:"totalProblems"`
	TopicProgress []TopicWithProgress `json:"topicProgress"`
	RecentSolves  []UserProgress      `json:"recentSolves"`
	HeatmapData   map[string]int      `json:"heatmapData"` // date string -> count
}
