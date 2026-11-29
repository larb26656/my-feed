// Package fx declares File composition providers for Uber Fx.
package fx

import (
	"go.uber.org/fx"

	fileapi "github.com/larb26656/my-feed/backend/internal/modules/file/api"
	filestorage "github.com/larb26656/my-feed/backend/internal/modules/file/service"
)

// UploadsDir is the directory used for profile-image object storage.
type UploadsDir string

// Module provides fileapi.Storage. The composition root must Supply or Provide UploadsDir.
var Module = fx.Module("file",
	fx.Provide(
		fx.Annotate(provideStorage, fx.As(new(fileapi.Storage))),
	),
)

func provideStorage(dir UploadsDir) *filestorage.Storage {
	return filestorage.New(string(dir))
}
