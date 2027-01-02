package repositories

import (
	"context"
	"strings"

	"eventin/internal/lib/storefront"
)

// PublicSite holds the published organizer identity and storefront config used
// to render the public SPA shell head.
type PublicSite struct {
	AppName     string
	Description string
	LogoFile    string
	IconFile    string
	HeroFile    string
	HeroHidden  bool
	Storefront  storefront.Config
}

// PublicSiteRepository reads the public site identity and live storefront
// revision in a single query.
type PublicSiteRepository struct {
	BaseRepository
}

// Get returns the live site identity and storefront config. Missing organizer
// data or an unset live revision fall back to empty strings and
// storefront.Default(). Stored configs are read with storefront.Load so a
// stricter future palette rule never takes down an already-published site.
func (r *PublicSiteRepository) Get(ctx context.Context) (PublicSite, error) {
	var (
		appName     string
		description string
		logoFile    string
		iconFile    string
		heroFile    string
		heroHidden  bool
		rawConfig   []byte
	)
	err := r.queryRowContext(ctx, `
		SELECT
			COALESCE((SELECT app_name FROM organizer WHERE singleton), ''),
			COALESCE((SELECT description FROM organizer WHERE singleton), ''),
			COALESCE((SELECT logo_file FROM organizer WHERE singleton), ''),
			COALESCE((SELECT icon_file FROM organizer WHERE singleton), ''),
			COALESCE((SELECT hero_file FROM organizer WHERE singleton), ''),
			COALESCE((SELECT hero_hidden FROM organizer WHERE singleton), false),
			(SELECT r.config
			 FROM storefront_state s
			 JOIN storefront_revisions r ON r.number = s.live_number
			 WHERE s.singleton)`).
		Scan(&appName, &description, &logoFile, &iconFile, &heroFile, &heroHidden, &rawConfig)
	if err != nil {
		return PublicSite{}, err
	}

	site, err := decodePublicSite(appName, description, rawConfig)
	if err != nil {
		return PublicSite{}, err
	}
	site.LogoFile, site.IconFile = logoFile, iconFile
	site.HeroFile, site.HeroHidden = heroFile, heroHidden
	return site, nil
}

func decodePublicSite(appName, description string, rawConfig []byte) (PublicSite, error) {
	cfg := storefront.Default()
	if len(rawConfig) > 0 {
		loaded, err := storefront.Load(rawConfig)
		if err != nil {
			return PublicSite{}, err
		}
		cfg = loaded
	}

	return PublicSite{
		AppName:     strings.TrimSpace(appName),
		Description: strings.TrimSpace(description),
		Storefront:  cfg,
	}, nil
}
