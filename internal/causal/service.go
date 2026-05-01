package causal

import (
	"context"
	"errors"
	"math"
	"sort"
	"sync"
	"time"

	"dream11-inference/internal/warehouse"
)

type JobRequest struct {
	Name           string   `json:"name"`
	TreatmentEvent string   `json:"treatment_event"`
	OutcomeMetric  string   `json:"outcome_metric"`
	Covariates     []string `json:"covariates"`
	MatchingMethod string   `json:"matching_method"`
}

type Job struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	Status              string    `json:"status"`
	TreatmentEvent      string    `json:"treatment_event"`
	OutcomeMetric       string    `json:"outcome_metric"`
	MatchingMethod      string    `json:"matching_method"`
	TreatmentUsers      int       `json:"treatment_users"`
	MatchedControlUsers int       `json:"matched_control_users"`
	EstimatedImpact     float64   `json:"estimated_impact"`
	ConfidenceLow       float64   `json:"confidence_low"`
	ConfidenceHigh      float64   `json:"confidence_high"`
	GeneratedAt         time.Time `json:"generated_at"`
	Error               string    `json:"error,omitempty"`
}

type Service struct {
	mu    sync.RWMutex
	next  int
	jobs  map[string]Job
	store *warehouse.Store
}

func NewService(store *warehouse.Store) *Service {
	return &Service{
		jobs:  make(map[string]Job),
		store: store,
	}
}

func (s *Service) CreateJob(ctx context.Context, req JobRequest) (Job, error) {
	if req.Name == "" {
		req.Name = "Impact of deposit failure on wallet spend"
	}
	if req.TreatmentEvent == "" {
		req.TreatmentEvent = "deposit_failed"
	}
	if req.OutcomeMetric == "" {
		req.OutcomeMetric = "wallet_spent"
	}
	if req.MatchingMethod == "" {
		req.MatchingMethod = "propensity_score"
	}
	if req.TreatmentEvent != "deposit_failed" || req.OutcomeMetric != "wallet_spent" {
		return Job{}, errors.New("mvp supports deposit_failed treatment and wallet_spent outcome")
	}

	s.mu.Lock()
	s.next++
	job := Job{
		ID:             "job-" + itoa(s.next),
		Name:           req.Name,
		Status:         "running",
		TreatmentEvent: req.TreatmentEvent,
		OutcomeMetric:  req.OutcomeMetric,
		MatchingMethod: req.MatchingMethod,
		GeneratedAt:    time.Now().UTC(),
	}
	s.jobs[job.ID] = job
	s.mu.Unlock()

	go s.run(job.ID)

	return job, nil
}

func (s *Service) GetJob(id string) (Job, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[id]
	return job, ok
}

func (s *Service) run(id string) {
	features := s.store.Features()
	report, err := Estimate(features)

	s.mu.Lock()
	defer s.mu.Unlock()

	job := s.jobs[id]
	if err != nil {
		job.Status = "failed"
		job.Error = err.Error()
		s.jobs[id] = job
		return
	}

	job.Status = "completed"
	job.TreatmentUsers = report.TreatmentUsers
	job.MatchedControlUsers = report.MatchedControlUsers
	job.EstimatedImpact = report.EstimatedImpact
	job.ConfidenceLow = report.ConfidenceLow
	job.ConfidenceHigh = report.ConfidenceHigh
	job.GeneratedAt = time.Now().UTC()
	s.jobs[id] = job
}

type Report struct {
	TreatmentUsers      int
	MatchedControlUsers int
	EstimatedImpact     float64
	ConfidenceLow       float64
	ConfidenceHigh      float64
}

func Estimate(features []warehouse.UserFeature) (Report, error) {
	var treated []warehouse.UserFeature
	var controls []warehouse.UserFeature

	for _, feature := range features {
		if feature.DepositAttempts == 0 {
			continue
		}
		if feature.Treated {
			treated = append(treated, feature)
		} else {
			controls = append(controls, feature)
		}
	}

	if len(treated) == 0 || len(controls) == 0 {
		return Report{}, errors.New("need at least one treated and one control user")
	}

	sort.Slice(treated, func(i, j int) bool {
		return treated[i].Propensity < treated[j].Propensity
	})
	sort.Slice(controls, func(i, j int) bool {
		return controls[i].Propensity < controls[j].Propensity
	})

	used := make(map[int]bool)
	var diffs []float64

	for _, t := range treated {
		best := -1
		bestDistance := math.MaxFloat64
		for i, c := range controls {
			if used[i] {
				continue
			}
			distance := math.Abs(t.Propensity - c.Propensity)
			if distance < bestDistance {
				best = i
				bestDistance = distance
			}
		}
		if best == -1 {
			break
		}
		used[best] = true
		diffs = append(diffs, t.WalletSpend-controls[best].WalletSpend)
	}

	if len(diffs) == 0 {
		return Report{}, errors.New("no matched controls found")
	}

	mean := avg(diffs)
	spread := stddev(diffs, mean)
	margin := 1.96 * spread / math.Sqrt(float64(len(diffs)))

	return Report{
		TreatmentUsers:      len(treated),
		MatchedControlUsers: len(diffs),
		EstimatedImpact:     round(mean),
		ConfidenceLow:       round(mean - margin),
		ConfidenceHigh:      round(mean + margin),
	}, nil
}

func avg(values []float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

func stddev(values []float64, mean float64) float64 {
	if len(values) < 2 {
		return 0
	}
	sum := 0.0
	for _, value := range values {
		delta := value - mean
		sum += delta * delta
	}
	return math.Sqrt(sum / float64(len(values)-1))
}

func round(value float64) float64 {
	return math.Round(value*100) / 100
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
