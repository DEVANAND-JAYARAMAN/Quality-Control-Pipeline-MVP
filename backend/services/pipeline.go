package services

import (
	"math/rand"
	"sync"
	"time"

	"quality-control-pipeline-mvp/backend/models"
)

type Stats struct {
	Total            int `json:"total"`
	Pending          int `json:"pending"`
	Processing       int `json:"processing"`
	Completed        int `json:"completed"`
	InReview         int `json:"inReview"`
	Reviewed         int `json:"reviewed"`
	ReviewPercentage int `json:"reviewPercentage"`
}

type PipelineService struct {
	mu               sync.Mutex
	tasks            []models.Task
	reviewPercentage int
	started          bool
	operators        []string
	reviewers        []string
}

func NewPipelineService() *PipelineService {
	return &PipelineService{
		tasks:            make([]models.Task, 0),
		reviewPercentage: 10,
		operators:        []string{"Operator-A", "Operator-B", "Operator-C"},
		reviewers:        []string{"Reviewer-1", "Reviewer-2"},
	}
}

func (s *PipelineService) GenerateTasks(count int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tasks := make([]models.Task, 0, count)
	for i := 1; i <= count; i++ {
		tasks = append(tasks, models.Task{
			ID:       i,
			Status:   models.StatusPending,
			Operator: "",
			Reviewer: "",
		})
	}
	s.tasks = tasks
}

func (s *PipelineService) StartWorkers() bool {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return false
	}
	s.started = true
	s.mu.Unlock()

	for i, name := range s.operators {
		seed := time.Now().UnixNano() + int64(i+1)
		rng := rand.New(rand.NewSource(seed))
		go s.runOperator(name, rng)
	}

	for i, name := range s.reviewers {
		seed := time.Now().UnixNano() + int64(100+i)
		rng := rand.New(rand.NewSource(seed))
		go s.runReviewer(name, rng)
	}

	return true
}

func (s *PipelineService) runOperator(name string, rng *rand.Rand) {
	for {
		taskIndex := -1

		s.mu.Lock()
		if !s.started {
			s.mu.Unlock()
			time.Sleep(300 * time.Millisecond)
			continue
		}

		for i := range s.tasks {
			if s.tasks[i].Status == models.StatusPending {
				taskIndex = i
				s.tasks[i].Status = models.StatusProcessing
				s.tasks[i].Operator = name
				break
			}
		}
		s.mu.Unlock()

		if taskIndex == -1 {
			time.Sleep(300 * time.Millisecond)
			continue
		}

		processSeconds := rng.Intn(5) + 1
		time.Sleep(time.Duration(processSeconds) * time.Second)

		s.mu.Lock()
		if taskIndex >= len(s.tasks) {
			s.mu.Unlock()
			continue
		}
		if s.tasks[taskIndex].Status != models.StatusProcessing || s.tasks[taskIndex].Operator != name {
			s.mu.Unlock()
			continue
		}

		s.tasks[taskIndex].Status = models.StatusCompleted
		chance := rng.Intn(100) + 1
		if chance <= s.reviewPercentage {
			s.tasks[taskIndex].Status = models.StatusInReview
		} else {
			s.tasks[taskIndex].Status = models.StatusReviewed
		}
		s.mu.Unlock()
	}
}

func (s *PipelineService) runReviewer(name string, rng *rand.Rand) {
	for {
		taskIndex := -1

		s.mu.Lock()
		if !s.started {
			s.mu.Unlock()
			time.Sleep(300 * time.Millisecond)
			continue
		}

		for i := range s.tasks {
			if s.tasks[i].Status == models.StatusInReview && s.tasks[i].Reviewer == "" {
				taskIndex = i
				s.tasks[i].Reviewer = name
				break
			}
		}
		s.mu.Unlock()

		if taskIndex == -1 {
			time.Sleep(300 * time.Millisecond)
			continue
		}

		reviewSeconds := rng.Intn(5) + 2
		time.Sleep(time.Duration(reviewSeconds) * time.Second)

		s.mu.Lock()
		if taskIndex >= len(s.tasks) {
			s.mu.Unlock()
			continue
		}
		if s.tasks[taskIndex].Status == models.StatusInReview && s.tasks[taskIndex].Reviewer == name {
			s.tasks[taskIndex].Status = models.StatusReviewed
		}
		s.mu.Unlock()
	}
}

func (s *PipelineService) GetTasks() []models.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]models.Task, len(s.tasks))
	copy(result, s.tasks)
	return result
}

func (s *PipelineService) UpdateReviewPercentage(percentage int) bool {
	if percentage != 5 && percentage != 10 && percentage != 20 && percentage != 30 {
		return false
	}

	s.mu.Lock()
	s.reviewPercentage = percentage
	s.mu.Unlock()
	return true
}

func (s *PipelineService) GetStats() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()

	stats := Stats{
		Total:            len(s.tasks),
		ReviewPercentage: s.reviewPercentage,
	}

	for _, task := range s.tasks {
		switch task.Status {
		case models.StatusPending:
			stats.Pending++
		case models.StatusProcessing:
			stats.Processing++
		case models.StatusCompleted:
			stats.Completed++
		case models.StatusInReview:
			stats.InReview++
		case models.StatusReviewed:
			stats.Reviewed++
		}
	}

	return stats
}
