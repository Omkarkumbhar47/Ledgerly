package avatars

import (
	"github.com/omkarkumbhar47/ledgerly/pkg/core"
	"github.com/omkarkumbhar47/ledgerly/pkg/errs"
	"github.com/omkarkumbhar47/ledgerly/pkg/models"
	"github.com/omkarkumbhar47/ledgerly/pkg/settings"
)

// AvatarProviderContainer contains the current user avatar provider
type AvatarProviderContainer struct {
	current AvatarProvider
}

// Initialize a user avatar provider container singleton instance
var (
	Container = &AvatarProviderContainer{}
)

// InitializeAvatarProvider initializes the current user avatar provider according to the config
func InitializeAvatarProvider(config *settings.Config) error {
	if config.AvatarProvider == core.USER_AVATAR_PROVIDER_INTERNAL {
		Container.current = NewInternalStorageAvatarProvider(config)
		return nil
	} else if config.AvatarProvider == core.USER_AVATAR_PROVIDER_GRAVATAR {
		Container.current = NewGravatarAvatarProvider()
		return nil
	} else if config.AvatarProvider == "" {
		Container.current = NewNullAvatarProvider()
		return nil
	}

	return errs.ErrInvalidAvatarProvider
}

// NeedAvatarToken returns whether the current avatar provider requires a avatar token
func (p *AvatarProviderContainer) NeedAvatarToken() bool {
	return p.current != nil && p.current.NeedAvatarToken()
}

// GetAvatarUrl returns the avatar url by the current user avatar provider
func (p *AvatarProviderContainer) GetAvatarUrl(user *models.User) string {
	if p.current == nil {
		return ""
	}

	return p.current.GetAvatarUrl(user)
}
