package features

import (
	"testing"
	"time"
)

func TestComputeFeatures(t *testing.T) {
	now := time.Now()
	userID := "user_0001"

	tests := []struct {
		name     string
		events   []UserEvent
		expected UserFeatures
	}{
		{
			name:   "empty events",
			events: []UserEvent{},
			expected: UserFeatures{
				UserID:         userID,
				Views1h:        0,
				Clicks1h:       0,
				Likes1h:        0,
				Shares1h:       0,
				AvgDuration1h:  0,
				EngagementScore: 0,
			},
		},
		{
			name: "single view event",
			events: []UserEvent{
				{UserID: userID, EventType: "view", PostID: "post_001", Timestamp: now, Duration: 10.5},
			},
			expected: UserFeatures{
				UserID:         userID,
				Views1h:        1,
				Clicks1h:       0,
				Likes1h:        0,
				Shares1h:       0,
				AvgDuration1h:  10.5,
				EngagementScore: 1.0,
			},
		},
		{
			name: "multiple event types",
			events: []UserEvent{
				{UserID: userID, EventType: "view", PostID: "post_001", Timestamp: now, Duration: 5.0},
				{UserID: userID, EventType: "click", PostID: "post_001", Timestamp: now, Duration: 2.0},
				{UserID: userID, EventType: "like", PostID: "post_002", Timestamp: now, Duration: 0},
				{UserID: userID, EventType: "share", PostID: "post_002", Timestamp: now, Duration: 0},
			},
			expected: UserFeatures{
				UserID:         userID,
				Views1h:        1,
				Clicks1h:       1,
				Likes1h:        1,
				Shares1h:       1,
				AvgDuration1h:  3.5, // (5.0 + 2.0) / 2
				EngagementScore: 11.0, // 1*1 + 1*2 + 1*3 + 1*5
			},
		},
		{
			name: "engagement score calculation",
			events: []UserEvent{
				{UserID: userID, EventType: "view", PostID: "post_001", Timestamp: now, Duration: 0},
				{UserID: userID, EventType: "view", PostID: "post_002", Timestamp: now, Duration: 0},
				{UserID: userID, EventType: "click", PostID: "post_001", Timestamp: now, Duration: 0},
				{UserID: userID, EventType: "like", PostID: "post_001", Timestamp: now, Duration: 0},
			},
			expected: UserFeatures{
				UserID:         userID,
				Views1h:        2,
				Clicks1h:       1,
				Likes1h:        1,
				Shares1h:       0,
				AvgDuration1h:  0,
				EngagementScore: 7.0, // 2*1 + 1*2 + 1*3 + 0*5
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ComputeFeatures(userID, tt.events)

			if result.UserID != tt.expected.UserID {
				t.Errorf("UserID = %v, want %v", result.UserID, tt.expected.UserID)
			}
			if result.Views1h != tt.expected.Views1h {
				t.Errorf("Views1h = %v, want %v", result.Views1h, tt.expected.Views1h)
			}
			if result.Clicks1h != tt.expected.Clicks1h {
				t.Errorf("Clicks1h = %v, want %v", result.Clicks1h, tt.expected.Clicks1h)
			}
			if result.Likes1h != tt.expected.Likes1h {
				t.Errorf("Likes1h = %v, want %v", result.Likes1h, tt.expected.Likes1h)
			}
			if result.Shares1h != tt.expected.Shares1h {
				t.Errorf("Shares1h = %v, want %v", result.Shares1h, tt.expected.Shares1h)
			}
			if result.AvgDuration1h != tt.expected.AvgDuration1h {
				t.Errorf("AvgDuration1h = %v, want %v", result.AvgDuration1h, tt.expected.AvgDuration1h)
			}
			if result.EngagementScore != tt.expected.EngagementScore {
				t.Errorf("EngagementScore = %v, want %v", result.EngagementScore, tt.expected.EngagementScore)
			}
		})
	}
}

func TestEngagementScoreWeights(t *testing.T) {
	now := time.Now()
	userID := "user_0001"

	// Test that weights are correct: views=1, clicks=2, likes=3, shares=5
	events := []UserEvent{
		{UserID: userID, EventType: "view", PostID: "post_001", Timestamp: now, Duration: 0},
		{UserID: userID, EventType: "click", PostID: "post_001", Timestamp: now, Duration: 0},
		{UserID: userID, EventType: "like", PostID: "post_001", Timestamp: now, Duration: 0},
		{UserID: userID, EventType: "share", PostID: "post_001", Timestamp: now, Duration: 0},
	}

	result := ComputeFeatures(userID, events)
	expectedScore := 1.0 + 2.0 + 3.0 + 5.0 // 11.0

	if result.EngagementScore != expectedScore {
		t.Errorf("EngagementScore = %v, want %v", result.EngagementScore, expectedScore)
	}
}

