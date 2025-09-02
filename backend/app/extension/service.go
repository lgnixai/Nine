package extension

import (
	"errors"
)

type Service interface {
	Install(key, name, version, source, extType string) (*Extension, error)
	Enable(key string) (*Extension, error)
	Disable(key string) (*Extension, error)
	Uninstall(key string) error
	Get(key string) (*Extension, error)
	List() ([]Extension, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Install(key, name, version, source, extType string) (*Extension, error) {
	// if exists, update info and keep enabled state
	existing, err := s.repo.FindByKey(key)
	if err == nil && existing != nil {
		existing.Name = name
		existing.Version = version
		existing.Source = source
		existing.Type = extType
		if err := s.repo.Update(existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	ext := &Extension{
		Key:     key,
		Name:    name,
		Version: version,
		Source:  source,
		Type:    extType,
		Enabled: false,
	}
	if err := s.repo.Create(ext); err != nil {
		return nil, err
	}
	return ext, nil
}

func (s *service) Enable(key string) (*Extension, error) {
	ext, err := s.repo.FindByKey(key)
	if err != nil {
		return nil, err
	}
	if ext.Enabled {
		return ext, nil
	}
	ext.Enabled = true
	if err := s.repo.Update(ext); err != nil {
		return nil, err
	}
	return ext, nil
}

func (s *service) Disable(key string) (*Extension, error) {
	ext, err := s.repo.FindByKey(key)
	if err != nil {
		return nil, err
	}
	if !ext.Enabled {
		return ext, nil
	}
	ext.Enabled = false
	if err := s.repo.Update(ext); err != nil {
		return nil, err
	}
	return ext, nil
}

func (s *service) Uninstall(key string) error {
	// cannot uninstall core modules in future (not implemented here)
	return s.repo.DeleteByKey(key)
}

func (s *service) Get(key string) (*Extension, error) {
	return s.repo.FindByKey(key)
}

func (s *service) List() ([]Extension, error) {
	return s.repo.List()
}

var (
	ErrNotFound = errors.New("extension not found")
)
