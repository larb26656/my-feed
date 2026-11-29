package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/runtime"
	"github.com/larb26656/my-feed/backend/internal/modules/fetch/domain"
	fetchrepomocks "github.com/larb26656/my-feed/backend/internal/modules/fetch/repository/mocks"
	"github.com/larb26656/my-feed/backend/internal/modules/fetch/service"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourceapimocks "github.com/larb26656/my-feed/backend/internal/modules/source/api/mocks"
	obtainapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
)

func TestScheduleRoundCreatesPendingJobPerEligibleSource(t *testing.T) {
	// Arrange
	h := newHarness(t)
	a := seedActiveRSS(h.sources)
	b := seedActiveRSS(h.sources)

	jobs, err := h.svc.ScheduleRound(context.Background())
	require.NoError(t, err)
	require.Len(t, jobs, 2)

	bySource := map[uuid.UUID]*domain.FetchJob{}
	for _, job := range jobs {
		require.Equal(t, domain.StatusPending, job.Status)
		require.Equal(t, domain.DefaultMaxAttempts, job.MaxAttempts)
		bySource[job.SourceID] = job
	}
	require.Contains(t, bySource, a)
	require.Contains(t, bySource, b)

	storedA, err := h.jobs.GetUnfinishedFetchJobBySourceID(context.Background(), a)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, storedA.Status)
	storedB, err := h.jobs.GetUnfinishedFetchJobBySourceID(context.Background(), b)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, storedB.Status)
}

func TestScheduleRoundSkipsSourcesWithUnfinishedJob(t *testing.T) {
	// Arrange
	h := newHarness(t)
	busy := seedActiveRSS(h.sources)
	free := seedActiveRSS(h.sources)

	existing, err := h.svc.CreateManualFetchJob(context.Background(), busy)
	require.NoError(t, err)

	jobs, err := h.svc.ScheduleRound(context.Background())
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	require.Equal(t, free, jobs[0].SourceID)
	require.Equal(t, domain.StatusPending, jobs[0].Status)

	still, err := h.jobs.GetUnfinishedFetchJobBySourceID(context.Background(), busy)
	require.NoError(t, err)
	require.Equal(t, existing.ID, still.ID)
}

func TestScheduleRoundExcludesDeactivatedAndManualSources(t *testing.T) {
	// Arrange
	h := newHarness(t)
	active := seedActiveRSS(h.sources)

	deactivated := uuid.New()
	h.sources.seed(deactivated, sourceapi.SourceTypeRSS, false, "https://example.com/off.xml")
	manual := uuid.New()
	h.sources.seed(manual, sourceapi.SourceTypeManual, true, "")

	jobs, err := h.svc.ScheduleRound(context.Background())
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	require.Equal(t, active, jobs[0].SourceID)

	_, err = h.jobs.GetUnfinishedFetchJobBySourceID(context.Background(), deactivated)
	require.Error(t, err)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.ResourceNotFound.Code, ae.Code)

	_, err = h.jobs.GetUnfinishedFetchJobBySourceID(context.Background(), manual)
	// Act
	require.Error(t, err)
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.ResourceNotFound.Code, ae.Code)
}

func TestScheduleIntervalDefaultsToFifteenMinutes(t *testing.T) {
	// Arrange
	svc := newValidationHarness(t, nil)
	require.Equal(t, 15*time.Minute, svc.ScheduleInterval())
	require.Equal(t, service.DefaultScheduleInterval, svc.ScheduleInterval())
}

func TestCreateManualFetchJobStartsPending(t *testing.T) {
	// Act
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)

	job, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, job.Status)
	require.Equal(t, sourceID, job.SourceID)
	require.Equal(t, domain.DefaultMaxAttempts, job.MaxAttempts)

	stored, err := h.jobs.GetFetchJobByID(context.Background(), job.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, stored.Status)
}

func TestCreateManualFetchJobRejectsWhenPendingJobExists(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)

	first, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, first.Status)

	_, err = h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.Error(t, err)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.ResourceConflict.Code, ae.Code)
}

func TestCreateManualFetchJobRejectsWhenRunningJobExists(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	_, err = h.jobs.ClaimFetchJob(context.Background(), created.ID, h.clock.Now())
	require.NoError(t, err)

	_, err = h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.Error(t, err)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.ResourceConflict.Code, ae.Code)
}

func TestExecuteFetchJobRejectsWhenAlreadyClaimed(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	// Act
	h.obtain.items = nil

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	_, err = h.jobs.ClaimFetchJob(context.Background(), created.ID, h.clock.Now())
	require.NoError(t, err)

	_, err = h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.Error(t, err)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.ResourceConflict.Code, ae.Code)
}

func TestCreateManualFetchJobAllowedAfterTerminalJob(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.items = nil

	first, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	_, err = h.svc.ExecuteFetchJob(context.Background(), first.ID)
	require.NoError(t, err)

	second, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, second.Status)
	require.NotEqual(t, first.ID, second.ID)
}

func TestCreateManualFetchJobRejectsManualSource(t *testing.T) {
	// Arrange
	manualID := uuid.New()
	svc := newValidationHarness(t, func(reader *sourceapimocks.MockReader, _ *fetchrepomocks.MockRepository) {
		reader.EXPECT().Get(gomock.Any(), manualID).Return(&sourceapi.SourceRef{
			ID:     manualID,
			Type:   sourceapi.SourceTypeManual,
			Active: true,
		}, nil)
	})

	_, err := svc.CreateManualFetchJob(context.Background(), manualID)
	require.Error(t, err)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.InvalidInput.Code, ae.Code)
}

func TestCreateManualFetchJobRejectsPushSource(t *testing.T) {
	// Arrange
	pushID := uuid.New()
	svc := newValidationHarness(t, func(reader *sourceapimocks.MockReader, _ *fetchrepomocks.MockRepository) {
		reader.EXPECT().Get(gomock.Any(), pushID).Return(&sourceapi.SourceRef{
			ID:     pushID,
			Type:   sourceapi.SourceTypePush,
			Active: true,
		}, nil)
	})

	_, err := svc.CreateManualFetchJob(context.Background(), pushID)
	require.Error(t, err)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.InvalidInput.Code, ae.Code)
}

func TestScheduleRoundExcludesPushSources(t *testing.T) {
	// Arrange
	h := newHarness(t)
	active := seedActiveRSS(h.sources)
	pushID := uuid.New()
	h.sources.seed(pushID, sourceapi.SourceTypePush, true, "")

	jobs, err := h.svc.ScheduleRound(context.Background())
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	require.Equal(t, active, jobs[0].SourceID)

	_, err = h.jobs.GetUnfinishedFetchJobBySourceID(context.Background(), pushID)
	require.Error(t, err)
}

func TestCreateManualFetchJobRejectsMissingSource(t *testing.T) {
	// Arrange
	missing := uuid.New()
	svc := newValidationHarness(t, func(reader *sourceapimocks.MockReader, _ *fetchrepomocks.MockRepository) {
		reader.EXPECT().Get(gomock.Any(), missing).Return(nil, apperr.ResourceNotFound.New("source not found"))
	})

	_, err := svc.CreateManualFetchJob(context.Background(), missing)
	require.Error(t, err)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.ResourceNotFound.Code, ae.Code)
}

func TestCreateManualFetchJobRejectsDeactivatedSource(t *testing.T) {
	// Arrange
	sourceID := uuid.New()
	svc := newValidationHarness(t, func(reader *sourceapimocks.MockReader, _ *fetchrepomocks.MockRepository) {
		reader.EXPECT().Get(gomock.Any(), sourceID).Return(&sourceapi.SourceRef{
			ID:     sourceID,
			Type:   sourceapi.SourceTypeRSS,
			Active: false,
			RSSURL: "https://example.com/feed.xml",
		}, nil)
	})

	_, err := svc.CreateManualFetchJob(context.Background(), sourceID)
	require.Error(t, err)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.ResourceConflict.Code, ae.Code)
}

func TestHandleSourceDeactivatedFailsPendingJob(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, created.Status)

	require.NoError(t, h.svc.HandleSourceDeactivated(context.Background(), sourceID))

	stored, err := h.jobs.GetFetchJobByID(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusFailed, stored.Status)
}

func TestHandleSourceDeactivatedLeavesRunningJobUncancelledButIngestMayFail(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.items = []obtainapi.PreparedEntry{
		{Title: "One", Link: "https://example.com/1"},
	}
	// Act

	var statusDuringObtain domain.Status
	h.obtain.hook = func() {
		unfinished, err := h.jobs.GetUnfinishedFetchJobBySourceID(context.Background(), sourceID)
		require.NoError(t, err)
		require.Equal(t, domain.StatusRunning, unfinished.Status)

		require.NoError(t, h.svc.HandleSourceDeactivated(context.Background(), sourceID))

		still, err := h.jobs.GetFetchJobByID(context.Background(), unfinished.ID)
		require.NoError(t, err)
		statusDuringObtain = still.Status

		h.sources.seed(sourceID, sourceapi.SourceTypeRSS, false, "https://example.com/feed.xml")
	}

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	job, err := h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.Error(t, err)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.ResourceConflict.Code, ae.Code)
	require.Equal(t, domain.StatusRunning, statusDuringObtain)
	require.Equal(t, domain.StatusPending, job.Status)
	require.False(t, job.NextAttemptAt.IsZero())
	require.Equal(t, 1, job.Attempt)
	require.Len(t, h.ingest.calls, 1)
}

func TestDeactivatedSourceReceivesNoNewFetchJobs(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	require.NoError(t, h.svc.HandleSourceDeactivated(context.Background(), sourceID))

	h.sources.seed(sourceID, sourceapi.SourceTypeRSS, false, "https://example.com/feed.xml")

	_, err = h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.Error(t, err)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.ResourceConflict.Code, ae.Code)

	stored, err := h.jobs.GetFetchJobByID(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusFailed, stored.Status)
}

func TestExecuteFetchJobSucceedsWithCreatedCount(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.items = []obtainapi.PreparedEntry{
		{Title: "One", Link: "https://example.com/1"},
		{Title: "Two", Link: "https://example.com/2"},
	}
	h.ingest.createdByLink["https://example.com/1"] = true
	h.ingest.createdByLink["https://example.com/2"] = true

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	job, err := h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusSucceeded, job.Status)
	require.Equal(t, 2, job.EntriesCreated)
	require.Equal(t, 1, job.Attempt)
	requireObtainCalls(t, h.obtain, 1)
	require.Len(t, h.ingest.calls, 2)
	require.Equal(t, sourceID, h.ingest.calls[0].sourceID)
}

func TestExecuteFetchJobSucceedsWithZeroCreated(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.items = nil

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	job, err := h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusSucceeded, job.Status)
	require.Equal(t, 0, job.EntriesCreated)
}

func TestExecuteFetchJobRefreshDoesNotIncrementCreated(t *testing.T) {
	// Act
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.items = []obtainapi.PreparedEntry{
		{Title: "New", Link: "https://example.com/new"},
		{Title: "Seen", Link: "https://example.com/seen"},
	}
	h.ingest.createdByLink["https://example.com/new"] = true
	h.ingest.createdByLink["https://example.com/seen"] = false

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	job, err := h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusSucceeded, job.Status)
	require.Equal(t, 1, job.EntriesCreated)
}

func TestExecuteFetchJobObtainFailureSchedulesRetryOnSameJob(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.err = errors.New("origin unreachable")

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	job, err := h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.Error(t, err)
	require.Equal(t, created.ID, job.ID)
	require.Equal(t, domain.StatusPending, job.Status)
	require.Equal(t, 1, job.Attempt)
	require.Equal(t, domain.DefaultMaxAttempts, job.MaxAttempts)
	require.Equal(t, 0, job.EntriesCreated)
	require.Equal(t, h.clock.Now().Add(service.DefaultRetryBackoff), job.NextAttemptAt)
	require.Empty(t, h.ingest.calls)

	_, err = h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.Error(t, err)
	stored, err := h.jobs.GetFetchJobByID(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, stored.Status)
	require.Equal(t, 1, stored.Attempt)
}

func TestExecuteFetchJobRetriesAfterBackoffAndSucceeds(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.err = errors.New("origin unreachable")
	h.obtain.items = []obtainapi.PreparedEntry{
		{Title: "One", Link: "https://example.com/1"},
	}

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	_, err = h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.Error(t, err)
	requireObtainCalls(t, h.obtain, 1)

	h.obtain.err = nil
	h.clock.advance(service.DefaultRetryBackoff)

	job, err := h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, created.ID, job.ID)
	require.Equal(t, domain.StatusSucceeded, job.Status)
	require.Equal(t, 2, job.Attempt)
	require.Equal(t, 1, job.EntriesCreated)
	requireObtainCalls(t, h.obtain, 2)
	require.Len(t, h.ingest.calls, 1)
}

func TestExecuteFetchJobRecordFailureSchedulesRetry(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.items = []obtainapi.PreparedEntry{
		{Title: "One", Link: "https://example.com/1"},
	}
	h.ingest.err = errors.New("ingest blew up")

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	job, err := h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.Error(t, err)
	require.Equal(t, domain.StatusPending, job.Status)
	require.Equal(t, 1, job.Attempt)
	requireObtainCalls(t, h.obtain, 1)
}

func TestExecuteFetchJobReachesMaxAttemptsThenFailed(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.err = errors.New("origin unreachable")

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	require.Equal(t, 3, created.MaxAttempts)

	var job *domain.FetchJob
	for i := 1; i <= 3; i++ {
		job, err = h.svc.ExecuteFetchJob(context.Background(), created.ID)
		require.Error(t, err)
		if i < 3 {
			require.Equal(t, domain.StatusPending, job.Status)
			require.Equal(t, i, job.Attempt)
			h.clock.advance(service.DefaultRetryBackoff)
		}
	}
	require.Equal(t, domain.StatusFailed, job.Status)
	require.Equal(t, 3, job.Attempt)
	requireObtainCalls(t, h.obtain, 3)

	next, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	require.NotEqual(t, created.ID, next.ID)
	require.Equal(t, domain.StatusPending, next.Status)
	require.Equal(t, 0, next.Attempt)
	require.Equal(t, domain.DefaultMaxAttempts, next.MaxAttempts)
}

func TestExecuteFetchJobEachAttemptRerunsFullPath(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.items = []obtainapi.PreparedEntry{
		{Title: "One", Link: "https://example.com/1"},
	}
	// Act
	h.ingest.err = errors.New("ingest blew up")

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	_, err = h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.Error(t, err)
	requireObtainCalls(t, h.obtain, 1)
	require.Len(t, h.ingest.calls, 1)

	h.ingest.err = nil
	h.clock.advance(service.DefaultRetryBackoff)

	job, err := h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusSucceeded, job.Status)
	requireObtainCalls(t, h.obtain, 2)
	require.Len(t, h.ingest.calls, 2)
}

func TestExecuteFetchJobPassesPreparedFieldsToIngest(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	thumb := "https://example.com/t.png"
	published := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	h.obtain.items = []obtainapi.PreparedEntry{
		{
			Title:       "Full",
			Link:        "https://example.com/full",
			Description: "desc",
			Thumbnail:   &thumb,
			PublishedAt: &published,
		},
	}

	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	_, err = h.svc.ExecuteFetchJob(context.Background(), created.ID)
	require.NoError(t, err)
	require.Len(t, h.ingest.calls, 1)
	got := h.ingest.calls[0].item
	require.Equal(t, "Full", got.Title)
	require.Equal(t, "https://example.com/full", got.Link)
	require.Equal(t, "desc", got.Description)
	require.Equal(t, &thumb, got.Thumbnail)
	require.Equal(t, &published, got.PublishedAt)
}

func TestGetFetchJobReturnsStoredJob(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	created, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	got, err := h.svc.GetFetchJob(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, created.ID, got.ID)
	require.Equal(t, domain.StatusPending, got.Status)
}

func TestExecuteReadyFetchJobsRunsPendingJobsAcrossSources(t *testing.T) {
	// Arrange
	h := newHarness(t)
	a := seedActiveRSS(h.sources)
	b := seedActiveRSS(h.sources)
	h.obtain.items = []obtainapi.PreparedEntry{
		{Title: "Shared", Link: "https://example.com/shared"},
	}
	// Act

	jobA, err := h.svc.CreateManualFetchJob(context.Background(), a)
	require.NoError(t, err)
	jobB, err := h.svc.CreateManualFetchJob(context.Background(), b)
	require.NoError(t, err)

	loops := runtime.NewLoops(h.svc, 5*time.Millisecond, time.Second, 2)
	require.NoError(t, loops.Start(context.Background()))
	defer loops.Stop(context.Background())
	require.Eventually(t, func() bool {
		a, _ := h.svc.GetFetchJob(context.Background(), jobA.ID)
		b, _ := h.svc.GetFetchJob(context.Background(), jobB.ID)
		return a.Status == domain.StatusSucceeded && b.Status == domain.StatusSucceeded
	}, time.Second, 5*time.Millisecond)

	gotA, err := h.svc.GetFetchJob(context.Background(), jobA.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusSucceeded, gotA.Status)
	gotB, err := h.svc.GetFetchJob(context.Background(), jobB.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusSucceeded, gotB.Status)

	requireObtainCalls(t, h.obtain, 2)
}

func TestExecuteReadyFetchJobsStillEnforcesOneUnfinishedPerSource(t *testing.T) {
	// Act
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	first, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)

	_, err = h.svc.CreateManualFetchJob(context.Background(), sourceID)
	var ae *apperr.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.ResourceConflict.Code, ae.Code)

	stored, err := h.svc.GetFetchJob(context.Background(), first.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, stored.Status)
}

func TestRecoverInterruptedFetchJobSchedulesRetry(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	job, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	_, err = h.jobs.ClaimFetchJob(context.Background(), job.ID, h.clock.Now())
	require.NoError(t, err)
	require.NoError(t, h.svc.RecoverInterruptedFetchJobs(context.Background()))
	recovered, err := h.svc.GetFetchJob(context.Background(), job.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, recovered.Status)
	require.Equal(t, 1, recovered.Attempt)
	require.Equal(t, h.clock.Now().Add(service.DefaultRetryBackoff), recovered.NextAttemptAt)
}

func TestRecoverInterruptedFetchJobsFailsExhaustedOrDeactivated(t *testing.T) {
	// Act
	for _, tc := range []struct {
		name    string
		active  bool
		attempt int
	}{
		{"exhausted", true, 3}, {"deactivated", false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			sourceID := seedActiveRSS(h.sources)
			job, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
			require.NoError(t, err)
			job.Status, job.Attempt = domain.StatusRunning, tc.attempt
			require.NoError(t, h.jobs.UpdateFetchJob(context.Background(), job))
			h.sources.seed(sourceID, sourceapi.SourceTypeRSS, tc.active, "https://example.com/feed")
			require.NoError(t, h.svc.RecoverInterruptedFetchJobs(context.Background()))
			got, err := h.svc.GetFetchJob(context.Background(), job.ID)
			require.NoError(t, err)
			require.Equal(t, domain.StatusFailed, got.Status)
			require.Equal(t, tc.attempt, got.Attempt)
		})
	}
}

type blockingObtain struct {
	started chan struct{}
	release chan struct{}
}

func (b *blockingObtain) Obtain(ctx context.Context, _ *obtainapi.Input) ([]obtainapi.PreparedEntry, error) {
	b.started <- struct{}{}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-b.release:
		return nil, nil
	}
}

func TestExecutorTimeoutReleasesSlotForAnotherJob(t *testing.T) {
	// Arrange
	h := newHarness(t)
	first, second := seedActiveRSS(h.sources), seedActiveRSS(h.sources)
	one, err := h.svc.CreateManualFetchJob(context.Background(), first)
	require.NoError(t, err)
	two, err := h.svc.CreateManualFetchJob(context.Background(), second)
	require.NoError(t, err)
	block := &blockingObtain{started: make(chan struct{}, 2), release: make(chan struct{})}
	svc := service.New(
		wireJobRepo(h.ctrl, h.jobs, nil),
		wireSourceReader(h.ctrl, h.sources),
		block,
		wireIngester(h.ctrl, h.ingest),
		h.clock,
		time.Hour,
		time.Hour,
	)
	loops := runtime.NewLoops(svc, 5*time.Millisecond, 50*time.Millisecond, 1)
	require.NoError(t, loops.Start(context.Background()))
	defer loops.Stop(context.Background())
	select {
	case <-block.started:
	case <-time.After(time.Second):
		t.Fatal("first job did not start")
	}
	select {
	case <-block.started:
	case <-time.After(time.Second):
		t.Fatal("second job did not start after timeout")
	}
	close(block.release)
	require.Eventually(t, func() bool {
		a, _ := svc.GetFetchJob(context.Background(), one.ID)
		b, _ := svc.GetFetchJob(context.Background(), two.ID)
		return (a.Status == domain.StatusPending && b.Status == domain.StatusSucceeded) || (b.Status == domain.StatusPending && a.Status == domain.StatusSucceeded)
	}, time.Second, 5*time.Millisecond)
}

func TestExecutorShutdownWaitsForRunningAttempt(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	job, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	block := &blockingObtain{started: make(chan struct{}, 1), release: make(chan struct{})}
	svc := service.New(
		wireJobRepo(h.ctrl, h.jobs, nil),
		wireSourceReader(h.ctrl, h.sources),
		block,
		wireIngester(h.ctrl, h.ingest),
		h.clock,
		time.Hour,
		time.Hour,
	)
	loops := runtime.NewLoops(svc, 5*time.Millisecond, time.Minute, 1)
	require.NoError(t, loops.Start(context.Background()))
	select {
	case <-block.started:
	case <-time.After(time.Second):
		t.Fatal("job did not start")
	}
	stopped := make(chan struct{})
	go func() { loops.Stop(context.Background()); close(stopped) }()
	select {
	case <-stopped:
		t.Fatal("shutdown did not wait")
	case <-time.After(20 * time.Millisecond):
	}
	close(block.release)
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("shutdown did not finish")
	}
	got, err := svc.GetFetchJob(context.Background(), job.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusSucceeded, got.Status)
}

func TestShutdownInterruptionRemainsRunningForRecovery(t *testing.T) {
	// Arrange
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	job, err := h.svc.CreateManualFetchJob(context.Background(), sourceID)
	require.NoError(t, err)
	block := &blockingObtain{started: make(chan struct{}, 1), release: make(chan struct{})}
	svc := service.New(
		wireJobRepo(h.ctrl, h.jobs, nil),
		wireSourceReader(h.ctrl, h.sources),
		block,
		wireIngester(h.ctrl, h.ingest),
		h.clock,
		time.Hour,
		time.Hour,
	)
	loops := runtime.NewLoops(svc, 5*time.Millisecond, time.Minute, 1)
	require.NoError(t, loops.Start(context.Background()))
	select {
	case <-block.started:
	case <-time.After(time.Second):
		t.Fatal("job did not start")
	}
	stopCtx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	loops.Stop(stopCtx)
	require.Eventually(t, func() bool {
		got, _ := svc.GetFetchJob(context.Background(), job.ID)
		return got.Status == domain.StatusRunning
	}, time.Second, 5*time.Millisecond)
	h.sources.seed(sourceID, sourceapi.SourceTypeRSS, false, "https://example.com/feed")
	require.NoError(t, svc.RecoverInterruptedFetchJobs(context.Background()))
	got, err := svc.GetFetchJob(context.Background(), job.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusFailed, got.Status)
}

func TestTimeoutDuringSuccessUpdateSchedulesRetry(t *testing.T) {
	// Act
	h := newHarness(t)
	sourceID := seedActiveRSS(h.sources)
	h.obtain.items = []obtainapi.PreparedEntry{{Title: "Entry", Link: "https://example.com/entry"}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	repo := wireJobRepo(h.ctrl, h.jobs, func(_ context.Context, job *domain.FetchJob) error {
		if job.Status == domain.StatusSucceeded {
			cancel()
			return context.Canceled
		}
		return h.jobs.UpdateFetchJob(context.Background(), job)
	})

	svc := service.New(
		repo,
		wireSourceReader(h.ctrl, h.sources),
		wireObtain(h.ctrl, h.obtain),
		wireIngester(h.ctrl, h.ingest),
		h.clock,
		time.Minute,
		time.Hour,
	)
	job, err := svc.CreateManualFetchJob(ctx, sourceID)
	require.NoError(t, err)
	_, err = svc.ExecuteFetchJob(ctx, job.ID)
	require.Error(t, err)
	got, err := svc.GetFetchJob(context.Background(), job.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPending, got.Status)
	require.Equal(t, 0, got.EntriesCreated)
	require.Equal(t, h.clock.Now().Add(time.Minute), got.NextAttemptAt)
}
