package services

import (
	"log"
	"time"

	"github.com/verdict/backend/internal/database"
	"github.com/verdict/backend/internal/models"
)

// SyncUserProgress syncs CF submissions with our problem set
func SyncUserProgress(cfClient *CodeforcesClient, handle string) error {
	// Fetch last 5000 submissions
	submissions, err := cfClient.GetUserSubmissions(handle, 5000)
	if err != nil {
		return err
	}

	// Build a set of accepted problems: "contestId-index" -> submission
	accepted := make(map[string]CFSubmission)
	attempted := make(map[string]CFSubmission)

	for _, sub := range submissions {
		key := formatProblemKey(sub.Problem.ContestID, sub.Problem.Index)
		if sub.Verdict == "OK" {
			accepted[key] = sub
		} else if _, exists := accepted[key]; !exists {
			attempted[key] = sub
		}
	}

	// Get all our curated problems
	var problems []models.Problem
	database.DB.Find(&problems)

	for _, prob := range problems {
		key := formatProblemKey(prob.CFContestID, prob.CFIndex)

		// Check if progress already exists
		var existing models.UserProgress
		result := database.DB.Where("cf_handle = ? AND problem_id = ?", handle, prob.ID).First(&existing)

		if sub, ok := accepted[key]; ok {
			solvedAt := time.Unix(sub.CreationTimeSeconds, 0)
			if result.RowsAffected == 0 {
				database.DB.Create(&models.UserProgress{
					CFHandle:  handle,
					ProblemID: prob.ID,
					Status:    "solved",
					Verdict:   "AC",
					Language:  sub.ProgrammingLanguage,
					SolvedAt:  &solvedAt,
				})
			} else if existing.Status != "solved" {
				database.DB.Model(&existing).Updates(models.UserProgress{
					Status:   "solved",
					Verdict:  "AC",
					Language: sub.ProgrammingLanguage,
					SolvedAt: &solvedAt,
				})
			}
		} else if sub, ok := attempted[key]; ok {
			if result.RowsAffected == 0 {
				database.DB.Create(&models.UserProgress{
					CFHandle:  handle,
					ProblemID: prob.ID,
					Status:    "attempted",
					Verdict:   sub.Verdict,
					Language:  sub.ProgrammingLanguage,
				})
			}
		}
	}

	log.Printf("Synced progress for %s: %d accepted, %d attempted", handle, len(accepted), len(attempted))
	return nil
}

func formatProblemKey(contestID int, index string) string {
	return string(rune(contestID)) + "-" + index
}
