package theme

import "strings"

// Role is a color role. Its name is the CSS custom property without the
// leading dashes, for example "on-surface" is var(--on-surface).
type Role string

// The roles that a theme sets. They are a subset of the Material roles.
const (
	Primary                 Role = "primary"
	OnPrimary               Role = "on-primary"
	PrimaryContainer        Role = "primary-container"
	OnPrimaryContainer      Role = "on-primary-container"
	Secondary               Role = "secondary"
	OnSecondary             Role = "on-secondary"
	SecondaryContainer      Role = "secondary-container"
	OnSecondaryContainer    Role = "on-secondary-container"
	Tertiary                Role = "tertiary"
	OnTertiary              Role = "on-tertiary"
	TertiaryContainer       Role = "tertiary-container"
	OnTertiaryContainer     Role = "on-tertiary-container"
	Error                   Role = "error"
	OnError                 Role = "on-error"
	ErrorContainer          Role = "error-container"
	OnErrorContainer        Role = "on-error-container"
	Surface                 Role = "surface"
	SurfaceDim              Role = "surface-dim"
	SurfaceBright           Role = "surface-bright"
	SurfaceContainerLowest  Role = "surface-container-lowest"
	SurfaceContainerLow     Role = "surface-container-low"
	SurfaceContainer        Role = "surface-container"
	SurfaceContainerHigh    Role = "surface-container-high"
	SurfaceContainerHighest Role = "surface-container-highest"
	OnSurface               Role = "on-surface"
	OnSurfaceVariant        Role = "on-surface-variant"
	Outline                 Role = "outline"
	OutlineVariant          Role = "outline-variant"
	InverseSurface          Role = "inverse-surface"
	InverseOnSurface        Role = "inverse-on-surface"
	InversePrimary          Role = "inverse-primary"
	Scrim                   Role = "scrim"
)

// Roles lists every role in the order that the CSS output uses.
var Roles = []Role{
	Primary, OnPrimary, PrimaryContainer, OnPrimaryContainer,
	Secondary, OnSecondary, SecondaryContainer, OnSecondaryContainer,
	Tertiary, OnTertiary, TertiaryContainer, OnTertiaryContainer,
	Error, OnError, ErrorContainer, OnErrorContainer,
	Surface, SurfaceDim, SurfaceBright,
	SurfaceContainerLowest, SurfaceContainerLow, SurfaceContainer,
	SurfaceContainerHigh, SurfaceContainerHighest,
	OnSurface, OnSurfaceVariant, Outline, OutlineVariant,
	InverseSurface, InverseOnSurface, InversePrimary, Scrim,
}

// material is the role's key in the Material color map.
func (r Role) material() string {
	return strings.ReplaceAll(string(r), "-", "_")
}
