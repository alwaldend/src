package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"

	"git.alwaldend.com/alwaldend/src/projects/leetcode_downloader/api/contracts"
)

type Repo struct {
	config *contracts.Config
	ctx    context.Context
	logger *slog.Logger
}

func NewRepo(config *contracts.Config, ctx context.Context, logger *slog.Logger) *Repo {
	return &Repo{config: config, ctx: ctx, logger: logger}
}

func (r *Repo) Submissions() ([]*contracts.Submission, error) {
	submissions, err := r.readStorageFile()
	if err != nil {
		return nil, err
	}
	return submissions.Submissions, nil
}

func (r *Repo) AddSubmissions(submissions []*contracts.Submission) error {
	curSubmissions, err := r.readStorageFile()
	if err != nil {
		return err
	}
	if slices.Contains(submissions, nil) {
		return fmt.Errorf("invalid null submission")
	}
	r.addSubmissions(curSubmissions, submissions)
	return r.writeStorageFile(curSubmissions)
}

func (r *Repo) addSubmissions(curSubmissions *contracts.SubmissonsStorage, newSubmissions []*contracts.Submission) {
	ids := map[uint64]struct{}{}
	for _, submission := range curSubmissions.Submissions {
		ids[submission.Id] = struct{}{}
	}
	countNew := 0
	for _, submission := range newSubmissions {
		if _, ok := ids[submission.Id]; !ok {
			ids[submission.Id] = struct{}{}
			countNew++
			curSubmissions.Submissions = append(curSubmissions.Submissions, submission)
		}
	}
	r.logger.Info(fmt.Sprintf("added %d submissions", countNew))
}

func (r *Repo) readStorageFile() (*contracts.SubmissonsStorage, error) {
	path := r.config.SubmissionsFile
	if path == "" {
		return nil, fmt.Errorf("provide --submissions-file for updates")
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &contracts.SubmissonsStorage{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read submissions: %w", err)
	}
	var response contracts.SubmissonsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("decode submissions: %w", err)
	}
	if response.SubmissionsDump == nil || slices.Contains(response.SubmissionsDump, nil) {
		return nil, fmt.Errorf("expected a submissions_dump array of submissions")
	}
	return &contracts.SubmissonsStorage{Submissions: response.SubmissionsDump}, nil
}

func (r *Repo) writeStorageFile(storage *contracts.SubmissonsStorage) error {
	path := r.config.SubmissionsFile
	staged, err := os.CreateTemp(filepath.Dir(path), ".submissions-*")
	if err != nil {
		return fmt.Errorf("stage submissions: %w", err)
	}
	defer os.Remove(staged.Name())
	response := struct {
		Submissions []*contracts.Submission `json:"submissions_dump"`
	}{append([]*contracts.Submission{}, storage.Submissions...)}
	writeErr := json.NewEncoder(staged).Encode(response)
	if err := errors.Join(writeErr, staged.Close()); err != nil {
		return fmt.Errorf("write submissions: %w", err)
	}
	if err := os.Rename(staged.Name(), path); err != nil {
		return fmt.Errorf("publish submissions: %w", err)
	}
	return nil
}
