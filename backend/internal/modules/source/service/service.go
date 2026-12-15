package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"log/slog"
	"strings"
	"sync"

	fileapi "github.com/larb26656/my-feed/backend/internal/modules/file/api"

	"github.com/google/uuid"

	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/source/repository"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	sortoption "github.com/larb26656/my-feed/backend/internal/platform/sort"
)

type Service struct {
	repo    repository.Repository
	db      database.Transactor
	types   typeapi.Preparer
	obtain  typeapi.Obtainer
	files   fileapi.Storage
	imageMu *sync.Mutex
}

func New(repo repository.Repository, db database.Transactor) *Service {
	return &Service{repo: repo, db: db, imageMu: &sync.Mutex{}}
}

func (s *Service) SetSourceTypes(types typeapi.Preparer) { s.types = types }

func (s *Service) SetObtainer(obtain typeapi.Obtainer) {
	s.obtain = obtain
}

var (
	_ sourceapi.Lifecycle = (*Service)(nil)
	_ sourceapi.Deletion  = (*Service)(nil)
)

func (s *Service) CreateSource(ctx context.Context, in CreateSourceInput) (*sourceapi.Source, error) {
	typ := domain.Type(strings.TrimSpace(in.Type))
	if typ == domain.TypeManual {
		return nil, apperr.InvalidInput.New("manual sources cannot be created by the reader")
	}
	if s.types == nil {
		return nil, apperr.InvalidInput.New("source type registry unavailable")
	}
	config, key, err := s.types.Prepare(ctx, string(typ), in.Config)
	if err != nil {
		return nil, err
	}
	src, err := domain.NewFetchableSource(in.Name, typ, config, key)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateSource(ctx, src); err != nil {
		return nil, err
	}
	return lifecycleSnapshot(src), nil
}

func (s *Service) GetSource(ctx context.Context, id uuid.UUID) (*domain.Source, error) {
	return s.repo.GetSourceByID(ctx, id)
}

func (s *Service) ListSourcesPage(ctx context.Context, in ListSourcesPageInput) ([]*domain.Source, int64, error) {
	if in.Criteria.TypeEqual != "" && in.Criteria.TypeEqual != string(domain.TypeManual) {
		valid := false
		if catalog, ok := s.types.(typeapi.Catalog); ok {
			for _, definition := range catalog.Definitions() {
				if definition.Code == in.Criteria.TypeEqual {
					valid = true
					break
				}
			}
		}
		if !valid {
			return nil, 0, apperr.InvalidInput.New("unknown source type")
		}
	}

	if in.Page.Page < 1 || in.Page.PageSize < 1 || in.Page.PageSize > 100 {
		return nil, 0, apperr.InvalidInput.New("invalid source page")
	}
	for _, direction := range []sortoption.Direction{in.Sort.NameSort, in.Sort.TypeSort, in.Sort.ActiveSort, in.Sort.CreatedAtSort} {
		if direction != "" && !direction.Valid() {
			return nil, 0, apperr.InvalidInput.New("invalid source sort direction")
		}
	}
	if in.Sort == (repository.SourceListSort{}) {
		in.Sort.CreatedAtSort = sortoption.Asc
	}
	items, total, err := s.repo.ListSourcesPage(ctx, in.Criteria, in.Sort, in.Page)
	if err != nil {
		return nil, 0, fmt.Errorf("list sources page: %w", err)
	}
	return items, total, nil
}

func (s *Service) ListSources(ctx context.Context, in ListSourcesInput) ([]*domain.Source, error) {
	return s.repo.ListSources(ctx, repository.ListSourcesFilter{
		IncludeDeactivated: in.IncludeDeactivated,
	})
}

func (s *Service) DeactivateSource(ctx context.Context, id uuid.UUID) (*sourceapi.Source, error) {
	var out *sourceapi.Source
	err := s.db.WithinTransaction(ctx, func(ctx context.Context) error {
		src, err := s.repo.GetSourceByID(ctx, id)
		if err != nil {
			return err
		}
		if err := src.Deactivate(); err != nil {
			return err
		}
		if err := s.repo.UpdateSource(ctx, src); err != nil {
			return err
		}
		if err := s.removePin(ctx, id); err != nil {
			return err
		}
		out = lifecycleSnapshot(src)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("deactivate Source and remove pin: %w", err)
	}
	return out, nil
}

func (s *Service) ReactivateSource(ctx context.Context, id uuid.UUID) (*domain.Source, error) {
	src, err := s.repo.GetSourceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := src.Reactivate(); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateSource(ctx, src); err != nil {
		return nil, err
	}
	return src, nil
}

func (s *Service) UpdateSource(ctx context.Context, id uuid.UUID, in UpdateSourceInput) (*domain.Source, error) {
	src, err := s.repo.GetSourceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Config != nil {
		if src.Type == domain.TypeManual {
			return nil, domain.ErrManualSourceImmutable.New("manual sources cannot be edited")
		}
		if s.types == nil {
			return nil, apperr.InvalidInput.New("source type registry unavailable")
		}
		config, key, err := s.types.Prepare(ctx, string(src.Type), in.Config)
		if err != nil {
			return nil, err
		}
		if err := src.UpdateConfig(in.Name, config, key); err != nil {
			return nil, err
		}
	} else if err := src.Rename(in.Name); err != nil {
		return nil, err
	}

	if err := s.repo.UpdateSource(ctx, src); err != nil {
		return nil, err
	}
	return src, nil
}

// EnsureSavedLinks idempotently ensures the system manual Source exists.
func (s *Service) EnsureSavedLinks(ctx context.Context) (*domain.Source, error) {
	existing, err := s.repo.GetManualSource(ctx)
	if err == nil {
		return existing, nil
	}
	if !isNotFound(err) {
		return nil, err
	}

	src, err := domain.NewManualSource(domain.SavedLinksName)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateSource(ctx, src); err != nil {
		if isConflict(err) {
			return s.repo.GetManualSource(ctx)
		}
		return nil, err
	}
	return src, nil
}

func isNotFound(err error) bool {
	var ae *apperr.AppError
	return errors.As(err, &ae) && ae.Kind == apperr.KindNotFound
}

func isConflict(err error) bool {
	var ae *apperr.AppError
	return errors.As(err, &ae) && ae.Definition == apperr.ResourceConflict
}

func lifecycleSnapshot(src *domain.Source) *sourceapi.Source {
	return &sourceapi.Source{
		Config:           src.Config,
		ProfileImageID:   src.ProfileImageID,
		ID:               src.ID,
		Name:             src.Name,
		Type:             sourceapi.SourceType(src.Type),
		RSSURL:           src.RSSURL,
		YouTubeChannelID: src.YouTubeChannelID,
		Active:           src.Active,
		CreatedAt:        src.CreatedAt,
		UpdatedAt:        src.UpdatedAt,
	}
}

// SetFileStorage injects the file module at bootstrap.
func (s *Service) SetFileStorage(files fileapi.Storage) { s.files = files }

func (s *Service) ReplaceProfileImage(ctx context.Context, id uuid.UUID, data []byte) (*domain.Source, error) {
	s.imageMu.Lock()
	defer s.imageMu.Unlock()
	src, err := s.repo.GetSourceByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get source for profile image: %w", err)
	}
	if err := src.ValidateProfileImageChange(); err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > 2*1024*1024 {
		return nil, apperr.InvalidInput.New("image must be at most 2 MB")
	}
	_, format, err := image.Decode(bytes.NewReader(data))
	if err != nil || format != "jpeg" {
		return nil, apperr.InvalidInput.New("image must be a valid JPEG")
	}
	if s.files == nil {
		return nil, fmt.Errorf("file storage unavailable")
	}
	newID := "source-images/" + uuid.NewString() + ".jpg"
	if err := s.files.Save(ctx, newID, data); err != nil {
		return nil, fmt.Errorf("save profile image: %w", err)
	}
	if err := s.repo.SetProfileImage(ctx, id, newID); err != nil {
		if cleanup := s.files.Delete(ctx, newID); cleanup != nil {
			slog.Error("cleanup new profile image", "error", cleanup)
		}
		return nil, fmt.Errorf("set profile image association: %w", err)
	}
	old := src.ProfileImageID
	_ = src.SetProfileImage(newID)
	if old != "" {
		if err := s.files.Delete(ctx, old); err != nil {
			slog.Error("cleanup old profile image", "error", err)
		}
	}
	return src, nil
}

func (s *Service) RemoveProfileImage(ctx context.Context, id uuid.UUID) (*domain.Source, error) {
	s.imageMu.Lock()
	defer s.imageMu.Unlock()
	src, err := s.repo.GetSourceByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get source for profile image: %w", err)
	}
	if err := src.ValidateProfileImageChange(); err != nil {
		return nil, err
	}
	old := src.ProfileImageID
	if old == "" {
		return src, nil
	}
	if err := s.repo.SetProfileImage(ctx, id, ""); err != nil {
		return nil, fmt.Errorf("remove profile image association: %w", err)
	}
	_ = src.SetProfileImage("")
	if s.files == nil {
		slog.Error("cleanup old profile image", "error", "file storage unavailable")
	} else if err := s.files.Delete(ctx, old); err != nil {
		slog.Error("cleanup old profile image", "error", err)
	}
	return src, nil
}

func (s *Service) GetProfileImage(ctx context.Context, id uuid.UUID) ([]byte, error) {
	src, err := s.repo.GetSourceByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get source for profile image: %w", err)
	}
	if src.ProfileImageID == "" {
		return nil, apperr.ResourceNotFound.New("profile image not found")
	}
	if s.files == nil {
		return nil, fmt.Errorf("file storage unavailable")
	}
	data, err := s.files.Read(ctx, src.ProfileImageID)
	if err != nil {
		return nil, fmt.Errorf("read profile image: %w", err)
	}
	return data, nil
}

func (s *Service) GetDeletionSource(ctx context.Context, id uuid.UUID) (sourceapi.SourceType, error) {
	src, err := s.repo.GetSourceByID(ctx, id)
	if err != nil {
		return "", err
	}
	if err := src.CanDelete(); err != nil {
		return "", err
	}
	return sourceapi.SourceType(src.Type), nil
}

func (s *Service) PrepareDeletion(ctx context.Context, id uuid.UUID) error {
	src, err := s.repo.GetSourceByID(ctx, id)
	if err != nil {
		return err
	}
	if err := src.CanDelete(); err != nil {
		return err
	}
	imageID := src.ProfileImageID
	if imageID == "" {
		return nil
	}
	return database.AfterCommit(ctx, func(ctx context.Context) error {
		if s.files == nil {
			return fmt.Errorf("file storage unavailable")
		}
		return s.files.Delete(ctx, imageID)
	})
}

func (s *Service) DeleteForSource(ctx context.Context, id uuid.UUID) error {
	err := s.db.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.removePin(ctx, id); err != nil {
			return err
		}
		return s.repo.DeleteForSource(ctx, id)
	})
	if err != nil {
		return fmt.Errorf("delete Source and remove pin: %w", err)
	}
	return nil
}
