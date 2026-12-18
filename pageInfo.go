package toot

import (
	"net/http"
	"net/url"
	"strings"
)

// PageInfo is used to add pagination headers to a response
type PageInfo struct {
	MinID  string // If present, then a <prev> link header will be created
	MaxID  string // If present, then a <next> link header will be created
	Offset string // If present, then a <next> link header will be created
}

// SetHeader writes this page's "Link" header into the provided header map, using
// path as the base URL for each link. Nothing is written when there is neither a
// next nor a previous page. This is the method a SERVER wants.
func (p PageInfo) SetHeader(header http.Header, path string) {

	// RULE: There is nowhere to write the header.
	if header == nil {
		return
	}

	// RULE: Links are rebuilt from the parsed URL, so a path can never close the <...> or carry a line break,
	// a username, a password, or a fragment.  An address that does not parse gets no links at all.
	base, err := url.Parse(path)

	if err != nil {
		return
	}

	// Each link supplies its own paging cursor, but keeps the request's other parameters (such as
	// only_media or exclude_replies) so that the next page is filtered the same way as this one.
	filters, _ := url.ParseQuery(base.RawQuery)
	path = (&url.URL{Scheme: base.Scheme, Host: base.Host, Path: base.Path, RawPath: base.RawPath}).String()

	for _, cursor := range []string{"max_id", "min_id", "since_id", "offset"} {
		filters.Del(cursor)
	}

	links := make([]string, 0, 2)

	if next := p.GetNextPage(path); next != "" {
		links = append(links, "<"+withFilters(next, filters)+`>; rel="next"`)
	}

	if prev := p.GetPreviousPage(path); prev != "" {
		links = append(links, "<"+withFilters(prev, filters)+`>; rel="prev"`)
	}

	// RULE: A header with no links at all is not written.
	if len(links) == 0 {
		return
	}

	// RFC 8288 carries several link-values in ONE field, separated by commas.  Writing
	// them one at a time with Set would leave only the last one standing.
	header.Set("Link", strings.Join(links, ", "))
}

// SetHeaders adds pagination headers to a response.
//
// Note that http.Request.Response is only populated for a CLIENT following a
// redirect; it is always nil on the server side, where this call does nothing.
// Server code should call SetHeader instead.
func (p PageInfo) SetHeaders(response *http.Response) {

	// RULE: There is nowhere to write the header.
	if response == nil {
		return
	}

	// RULE: The originating request supplies the base URL of every link.
	if response.Request == nil {
		return
	}

	if response.Request.URL == nil {
		return
	}

	p.SetHeader(response.Header, response.Request.URL.String())
}

// GetPreviousPage returns a URL for the previous page of results.
// If there is no previous page, then an empty string is returned.
func (p PageInfo) GetPreviousPage(path string) string {

	if p.MinID == "" {
		return ""
	}

	return withCursor(path, "min_id", p.MinID)
}

// GetNextPage returns a URL for the next page of results.
// If there is no next page, then an empty string is returned.
func (p PageInfo) GetNextPage(path string) string {

	if p.MaxID != "" {
		return withCursor(path, "max_id", p.MaxID)
	}

	if p.Offset != "" {
		return withCursor(path, "offset", p.Offset)
	}

	return ""
}

// withCursor adds a paging cursor to a path, after any query the path already has
func withCursor(path string, name string, value string) string {

	separator := "?"

	if strings.Contains(path, "?") {
		separator = "&"
	}

	return path + separator + name + "=" + url.QueryEscape(value)
}

// withFilters adds query parameters to a link that already has its paging cursor.
func withFilters(link string, filters url.Values) string {

	if len(filters) == 0 {
		return link
	}

	return link + "&" + filters.Encode()
}
