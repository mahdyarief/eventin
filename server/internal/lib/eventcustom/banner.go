package eventcustom

import "regexp"

// BannerURLPrefix is where the API serves uploaded event banners.
const BannerURLPrefix = "/api/v1/media/events/"

// BannerFilenamePattern accepts only server-generated banner names, so a stored
// value can never point outside the banner directory.
var BannerFilenamePattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.(jpg|png|webp)$`)

// BannerURL returns the site-relative banner URL, or "" for a missing or invalid file name.
func BannerURL(filename string) string {
	if filename == "" || !BannerFilenamePattern.MatchString(filename) {
		return ""
	}
	return BannerURLPrefix + filename
}
