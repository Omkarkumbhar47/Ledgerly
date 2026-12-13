package avatars

import "github.com/omkarkumbhar47/ledgerly/pkg/models"

// AvatarProvider is user avatar provider interface
type AvatarProvider interface {
	NeedAvatarToken() bool
	GetAvatarUrl(user *models.User) string
}
