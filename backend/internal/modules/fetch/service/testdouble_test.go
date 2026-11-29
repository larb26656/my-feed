package service_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	entryapimocks "github.com/larb26656/my-feed/backend/internal/modules/entry/api/mocks"
	"github.com/larb26656/my-feed/backend/internal/modules/fetch/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/fetch/repository"
	fetchrepomocks "github.com/larb26656/my-feed/backend/internal/modules/fetch/repository/mocks"
	"github.com/larb26656/my-feed/backend/internal/modules/fetch/service"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourceapimocks "github.com/larb26656/my-feed/backend/internal/modules/source/api/mocks"
	obtainapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	obtainapimocks "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api/mocks"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
)

// jobMem is an in-memory Fetch Job store used only to back gomock repo expectations in service tests.
type jobMem struct {
	mu   sync.Mutex
	jobs map[uuid.UUID]*domain.FetchJob
}

func newJobMem() *jobMem {
	return &jobMem{jobs: make(map[uuid.UUID]*domain.FetchJob)}
}

func cloneJob(j *domain.FetchJob) *domain.FetchJob {
	cp := *j
	return &cp
}

func (s *jobMem) CreateFetchJob(_ context.Context, job *domain.FetchJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.jobs[job.ID]; ok {
		return apperr.ResourceConflict.New("fetch job already exists")
	}
	s.jobs[job.ID] = cloneJob(job)
	return nil
}

func (s *jobMem) GetFetchJobByID(_ context.Context, id uuid.UUID) (*domain.FetchJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, ok := s.jobs[id]
	if !ok {
		return nil, apperr.ResourceNotFound.New("fetch job not found")
	}
	return cloneJob(job), nil
}

func (s *jobMem) ListFetchJobs(_ context.Context, after *repository.FetchJobListCursor, criteria repository.FetchJobListCriteria, limit int) ([]*domain.FetchJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = limit
	out := make([]*domain.FetchJob, 0)
	for _, job := range s.jobs {
		if criteria.SourceID != nil && job.SourceID != *criteria.SourceID || criteria.Status != nil && job.Status != *criteria.Status {
			continue
		}
		if after != nil {
			order := job.CreatedAt.Compare(after.CreatedAt)
			if order > 0 || (order == 0 && job.ID.String() >= after.ID.String()) {
				continue
			}
		}
		out = append(out, cloneJob(job))
	}
	return out, nil
}

func (s *jobMem) GetUnfinishedFetchJobBySourceID(_ context.Context, sourceID uuid.UUID) (*domain.FetchJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, job := range s.jobs {
		if job.SourceID == sourceID && (job.Status == domain.StatusPending || job.Status == domain.StatusRunning) {
			return cloneJob(job), nil
		}
	}
	return nil, apperr.ResourceNotFound.New("unfinished fetch job not found")
}

func (s *jobMem) ListClaimableFetchJobs(_ context.Context, now time.Time) ([]*domain.FetchJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*domain.FetchJob, 0)
	for _, job := range s.jobs {
		if job.Status != domain.StatusPending {
			continue
		}
		if !job.NextAttemptAt.IsZero() && now.Before(job.NextAttemptAt) {
			continue
		}
		out = append(out, cloneJob(job))
	}
	return out, nil
}

func (s *jobMem) ClaimFetchJob(_ context.Context, id uuid.UUID, now time.Time) (*domain.FetchJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	stored, ok := s.jobs[id]
	if !ok {
		return nil, apperr.ResourceNotFound.New("fetch job not found")
	}
	job := cloneJob(stored)
	if err := job.Claim(now); err != nil {
		return nil, err
	}
	if stored.Status != domain.StatusPending {
		return nil, apperr.ResourceConflict.New("fetch job was already claimed or not claimable")
	}
	if !stored.NextAttemptAt.IsZero() && now.Before(stored.NextAttemptAt) {
		return nil, apperr.ResourceConflict.New("fetch job was already claimed or not claimable")
	}
	s.jobs[id] = cloneJob(job)
	return cloneJob(job), nil
}

func (s *jobMem) UpdateFetchJob(_ context.Context, job *domain.FetchJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.jobs[job.ID]; !ok {
		return apperr.ResourceNotFound.New("fetch job not found")
	}
	s.jobs[job.ID] = cloneJob(job)
	return nil
}

func wireJobRepo(ctrl *gomock.Controller, store *jobMem, updateFn func(context.Context, *domain.FetchJob) error) *fetchrepomocks.MockRepository {
	repo := fetchrepomocks.NewMockRepository(ctrl)
	repo.EXPECT().CreateFetchJob(gomock.Any(), gomock.Any()).DoAndReturn(store.CreateFetchJob).AnyTimes()
	repo.EXPECT().GetFetchJobByID(gomock.Any(), gomock.Any()).DoAndReturn(store.GetFetchJobByID).AnyTimes()
	repo.EXPECT().ListFetchJobs(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(store.ListFetchJobs).AnyTimes()
	repo.EXPECT().GetUnfinishedFetchJobBySourceID(gomock.Any(), gomock.Any()).DoAndReturn(store.GetUnfinishedFetchJobBySourceID).AnyTimes()
	repo.EXPECT().ListClaimableFetchJobs(gomock.Any(), gomock.Any()).DoAndReturn(store.ListClaimableFetchJobs).AnyTimes()
	repo.EXPECT().ClaimFetchJob(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(store.ClaimFetchJob).AnyTimes()
	update := store.UpdateFetchJob
	if updateFn != nil {
		update = updateFn
	}
	repo.EXPECT().UpdateFetchJob(gomock.Any(), gomock.Any()).DoAndReturn(update).AnyTimes()
	repo.EXPECT().DeleteForSource(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	return repo
}

type sourceSeed struct {
	id     uuid.UUID
	typ    sourceapi.SourceType
	active bool
	rssURL string
}

type sourceMem struct {
	byID            map[uuid.UUID]sourceSeed
	activeFetchable []uuid.UUID
}

func newSourceMem() *sourceMem {
	return &sourceMem{byID: make(map[uuid.UUID]sourceSeed)}
}

func (s *sourceMem) seed(id uuid.UUID, typ sourceapi.SourceType, active bool, rssURL string) {
	s.byID[id] = sourceSeed{id: id, typ: typ, active: active, rssURL: rssURL}
}

func (s *sourceMem) seedActiveFetchable(id uuid.UUID, rssURL string) {
	s.seed(id, sourceapi.SourceTypeRSS, true, rssURL)
	s.activeFetchable = append(s.activeFetchable, id)
}

func (s *sourceMem) Get(_ context.Context, id uuid.UUID) (*sourceapi.SourceRef, error) {
	src, ok := s.byID[id]
	if !ok {
		return nil, apperr.ResourceNotFound.New("source not found")
	}
	return &sourceapi.SourceRef{
		ID:     src.id,
		Type:   src.typ,
		Active: src.active,
		RSSURL: src.rssURL,
	}, nil
}

func (s *sourceMem) ListActiveFetchable(_ context.Context) ([]sourceapi.SourceRef, error) {
	out := make([]sourceapi.SourceRef, 0, len(s.activeFetchable))
	for _, id := range s.activeFetchable {
		src, ok := s.byID[id]
		if !ok {
			continue
		}
		out = append(out, sourceapi.SourceRef{
			ID:     src.id,
			Type:   src.typ,
			Active: src.active,
			RSSURL: src.rssURL,
		})
	}
	return out, nil
}

func wireSourceReader(ctrl *gomock.Controller, store *sourceMem) *sourceapimocks.MockReader {
	reader := sourceapimocks.NewMockReader(ctrl)
	reader.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(store.Get).AnyTimes()
	reader.EXPECT().ListActiveFetchable(gomock.Any()).DoAndReturn(store.ListActiveFetchable).AnyTimes()
	return reader
}

type ingestCall struct {
	sourceID uuid.UUID
	item     entryapi.IngestEntryInput
}

type obtainRecorder struct {
	mu    sync.Mutex
	items []obtainapi.PreparedEntry
	err   error
	calls int
	hook  func()
}

func (o *obtainRecorder) obtain(_ context.Context, _ *obtainapi.Input) ([]obtainapi.PreparedEntry, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.calls++
	if o.hook != nil {
		o.hook()
	}
	if o.err != nil {
		return nil, o.err
	}
	out := make([]obtainapi.PreparedEntry, len(o.items))
	copy(out, o.items)
	return out, nil
}

type ingestRecorder struct {
	mu            sync.Mutex
	sources       *sourceMem
	createdByLink map[string]bool
	err           error
	calls         []ingestCall
}

func (i *ingestRecorder) ingest(ctx context.Context, in entryapi.IngestEntryInput) (*entryapi.IngestEntryResult, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.calls = append(i.calls, ingestCall{sourceID: in.SourceID, item: in})
	if i.err != nil {
		return nil, i.err
	}
	if i.sources != nil {
		src, err := i.sources.Get(ctx, in.SourceID)
		if err != nil {
			return nil, err
		}
		if src.Type != sourceapi.SourceTypeRSS {
			return nil, apperr.InvalidInput.New("ingest can only record entries into rss sources")
		}
		if !src.Active {
			return nil, apperr.ResourceConflict.New("cannot ingest into a deactivated source")
		}
	}
	created, ok := i.createdByLink[in.Link]
	if !ok {
		created = true
	}
	return &entryapi.IngestEntryResult{Created: created}, nil
}

func wireObtain(ctrl *gomock.Controller, rec *obtainRecorder) *obtainapimocks.MockObtainer {
	obtain := obtainapimocks.NewMockObtainer(ctrl)
	obtain.EXPECT().Obtain(gomock.Any(), gomock.Any()).DoAndReturn(rec.obtain).AnyTimes()
	return obtain
}

func wireIngester(ctrl *gomock.Controller, rec *ingestRecorder) *entryapimocks.MockIngester {
	ingest := entryapimocks.NewMockIngester(ctrl)
	ingest.EXPECT().IngestEntry(gomock.Any(), gomock.Any()).DoAndReturn(rec.ingest).AnyTimes()
	return ingest
}

type fixedClock struct {
	now time.Time
}

func (c *fixedClock) Now() time.Time { return c.now }

func (c *fixedClock) advance(d time.Duration) { c.now = c.now.Add(d) }

type harness struct {
	ctrl    *gomock.Controller
	svc     *service.Service
	jobs    *jobMem
	sources *sourceMem
	obtain  *obtainRecorder
	ingest  *ingestRecorder
	clock   *fixedClock
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	ctrl := gomock.NewController(t)
	jobs := newJobMem()
	sources := newSourceMem()
	obtain := &obtainRecorder{}
	ingest := &ingestRecorder{sources: sources, createdByLink: make(map[string]bool)}
	clock := &fixedClock{now: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)}
	svc := service.New(
		wireJobRepo(ctrl, jobs, nil),
		wireSourceReader(ctrl, sources),
		wireObtain(ctrl, obtain),
		wireIngester(ctrl, ingest),
		clock,
		service.DefaultRetryBackoff,
		service.DefaultScheduleInterval,
	)
	return &harness{
		ctrl:    ctrl,
		svc:     svc,
		jobs:    jobs,
		sources: sources,
		obtain:  obtain,
		ingest:  ingest,
		clock:   clock,
	}
}

func seedActiveRSS(sources *sourceMem) uuid.UUID {
	id := uuid.New()
	sources.seedActiveFetchable(id, "https://example.com/feed.xml")
	return id
}

// newValidationHarness builds a fetch service with gomock stubs instead of the full in-memory job store.
func newValidationHarness(t *testing.T, setup func(reader *sourceapimocks.MockReader, repo *fetchrepomocks.MockRepository)) *service.Service {
	t.Helper()
	ctrl := gomock.NewController(t)
	reader := sourceapimocks.NewMockReader(ctrl)
	repo := fetchrepomocks.NewMockRepository(ctrl)
	if setup != nil {
		setup(reader, repo)
	}
	clock := &fixedClock{now: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)}
	return service.New(repo, reader, nil, nil, clock, service.DefaultRetryBackoff, service.DefaultScheduleInterval)
}

func requireObtainCalls(t *testing.T, rec *obtainRecorder, want int) {
	t.Helper()
	rec.mu.Lock()
	defer rec.mu.Unlock()
	require.Equal(t, want, rec.calls)
}

// linkIngest is a narrow ingest stub for provider integration tests (real Source + Obtainer).
type linkIngest struct {
	mu            sync.Mutex
	createdByLink map[string]bool
	calls         []ingestCall
}

func (f *linkIngest) IngestEntry(_ context.Context, in entryapi.IngestEntryInput) (*entryapi.IngestEntryResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, ingestCall{sourceID: in.SourceID, item: in})
	created, ok := f.createdByLink[in.Link]
	if !ok {
		created = true
	}
	return &entryapi.IngestEntryResult{Created: created}, nil
}
