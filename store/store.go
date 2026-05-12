package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Config is the structure persisted to ~/.flow/config.json
type Config struct {
	DefaultTeam string           `json:"default_team"`
	Teams       map[string]*Team `json:"teams"`
}

type Team struct {
	Projects []Project `json:"projects"`
}

type Project struct {
	Name string `json:"name"`
	Repo string `json:"repo"`
}

// Store owns all reads and writes to the config file
type Store struct {
	path string
	data *Config
}

// Load reads the config from disk, creating it with defaults if it doesn't exist
func Load() (*Store, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	s := &Store{path: path}

	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		s.data = defaultConfig()
		if err := s.write(); err != nil {
			return nil, fmt.Errorf("creating config: %w", err)
		}
		return s, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	if err := json.Unmarshal(data, &s.data); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	return s, nil
}

// -- Teams --

func (s *Store) ListTeams() []*TeamEntry {
	teams := make([]*TeamEntry, 0, len(s.data.Teams))
	for name, team := range s.data.Teams {
		teams = append(teams, &TeamEntry{
			Name:      name,
			IsDefault: name == s.data.DefaultTeam,
			Team:      team,
		})
	}
	return teams
}

func (s *Store) AddTeam(name string) error {
	if _, exists := s.data.Teams[name]; exists {
		return fmt.Errorf("team %q already exists", name)
	}
	s.data.Teams[name] = &Team{Projects: []Project{}}
	if s.data.DefaultTeam == "" {
		s.data.DefaultTeam = name
	}
	return s.write()
}

func (s *Store) RemoveTeam(name string) error {
	if _, exists := s.data.Teams[name]; !exists {
		return fmt.Errorf("team %q not found", name)
	}
	delete(s.data.Teams, name)
	if s.data.DefaultTeam == name {
		s.data.DefaultTeam = ""
	}
	return s.write()
}

func (s *Store) SetDefaultTeam(name string) error {
	if _, exists := s.data.Teams[name]; !exists {
		return fmt.Errorf("team %q not found", name)
	}
	s.data.DefaultTeam = name
	return s.write()
}

func (s *Store) DefaultTeam() string {
	return s.data.DefaultTeam
}

// -- Projects --

func (s *Store) ListProjects(teamName string) ([]Project, error) {
	team, err := s.getTeam(teamName)
	if err != nil {
		return nil, err
	}
	return team.Projects, nil
}

func (s *Store) AddProject(teamName, name, repo string) error {
	team, err := s.getTeam(teamName)
	if err != nil {
		return err
	}
	for _, p := range team.Projects {
		if p.Name == name {
			return fmt.Errorf("project %q already exists in team %q", name, teamName)
		}
	}
	team.Projects = append(team.Projects, Project{Name: name, Repo: repo})
	return s.write()
}

func (s *Store) RemoveProject(teamName, name string) error {
	team, err := s.getTeam(teamName)
	if err != nil {
		return err
	}
	for i, p := range team.Projects {
		if p.Name == name {
			team.Projects = append(team.Projects[:i], team.Projects[i+1:]...)
			return s.write()
		}
	}
	return fmt.Errorf("project %q not found in team %q", name, teamName)
}

// -- Helpers --

// TeamEntry is a Team with its name and default status attached,
// useful for display without needing to pass extra context
type TeamEntry struct {
	Name      string
	IsDefault bool
	*Team
}

func (s *Store) getTeam(name string) (*Team, error) {
	team, exists := s.data.Teams[name]
	if !exists {
		return nil, fmt.Errorf("team %q not found", name)
	}
	return team, nil
}

func (s *Store) write() error {
	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding config: %w", err)
	}
	if err := os.WriteFile(s.path, data, 0644); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	return nil
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("finding home directory: %w", err)
	}
	dir := filepath.Join(home, ".flow")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("creating config directory: %w", err)
	}
	return filepath.Join(dir, "config.json"), nil
}

func defaultConfig() *Config {
	return &Config{
		DefaultTeam: "",
		Teams:       map[string]*Team{},
	}
}
