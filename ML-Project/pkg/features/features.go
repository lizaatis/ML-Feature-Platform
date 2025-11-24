package features

import (
	"time"
)

// UserEvent represents a user interaction event
type UserEvent struct {
	UserID    string
	EventType string
	PostID    string
	Timestamp time.Time
	Duration  float64
}

// UserFeatures represents computed features for a user
type UserFeatures struct {
	UserID         string
	Views1h        int
	Clicks1h       int
	Likes1h        int
	Shares1h       int
	AvgDuration1h  float64
	EngagementScore float64
	LastUpdated    time.Time
}

// ComputeFeatures computes features from a slice of events
func ComputeFeatures(userID string, events []UserEvent) UserFeatures {
	features := UserFeatures{
		UserID:      userID,
		LastUpdated: time.Now(),
	}

	var totalDuration float64
	durationCount := 0

	for _, event := range events {
		switch event.EventType {
		case "view":
			features.Views1h++
		case "click":
			features.Clicks1h++
		case "like":
			features.Likes1h++
		case "share":
			features.Shares1h++
		}

		if event.Duration > 0 {
			totalDuration += event.Duration
			durationCount++
		}
	}

	if durationCount > 0 {
		features.AvgDuration1h = totalDuration / float64(durationCount)
	}

	// Compute engagement score: weighted sum
	// views=1, clicks=2, likes=3, shares=5
	features.EngagementScore = float64(features.Views1h)*1.0 +
		float64(features.Clicks1h)*2.0 +
		float64(features.Likes1h)*3.0 +
		float64(features.Shares1h)*5.0

	return features
}

