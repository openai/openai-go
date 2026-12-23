package pagination

import (
	"crypto/sha256"
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/packages/respjson"
)

// aliased to make [param.APIObject] private when embedding
type paramObj = param.APIObject

type Page[T any] struct {
	Data   []T    `json:"data"`
	Object string `json:"object" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r Page[T]) RawJSON() string { return r.JSON.raw }
func (r *Page[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns nil because Page represents a response that is not
// paginated at the API level.
func (*Page[T]) GetNextPage() (*Page[T], error) {
	return nil, nil
}

func (r *Page[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &Page[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type PageAutoPager[T any] struct {
	cursor *ConversationCursorPage[T]
	seen   *tokenHistory
	page   *Page[T]
	cur    T
	idx    int
	run    int
	err    error
	paramObj
}

func NewPageAutoPager[T any](page *Page[T], err error) *PageAutoPager[T] {
	return &PageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *PageAutoPager[T]) Next() bool {
	if r.err != nil || r.page == nil {
		return false
	}
	if r.idx >= len(r.page.Data) {
		if r.cursor == nil || !r.cursor.HasMore {
			return false
		}
		r.err = r.advanceCursor()
		if r.err != nil || r.idx >= len(r.page.Data) {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *PageAutoPager[T]) advanceCursor() error {
	page := r.cursor
	if page.LastID == "" || len(page.Data) == 0 {
		return errors.New("pagination: missing cursor or page data")
	}
	if !r.seen.remember(page.LastID) {
		return ErrRepeatedContinuationToken
	}
	next, err := page.GetNextPage()
	if err != nil {
		return err
	}
	if next == nil || (next.HasMore && len(next.Data) == 0) {
		return errors.New("pagination: missing next page")
	}
	r.idx = 0
	r.cursor = next
	r.page.Data = next.Data
	return nil
}

func (r *PageAutoPager[T]) Current() T {
	return r.cur
}

func (r *PageAutoPager[T]) Err() error {
	return r.err
}

func (r *PageAutoPager[T]) Index() int {
	return r.run
}

type CursorPage[T any] struct {
	Data    []T  `json:"data"`
	HasMore bool `json:"has_more"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		HasMore     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorPage[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorPage[T]) GetNextPage() (res *CursorPage[T], err error) {
	if len(r.Data) == 0 {
		return nil, nil
	}

	if r.JSON.HasMore.Valid() && r.HasMore == false {
		return nil, nil
	}
	items := r.Data
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorPageAutoPager[T any] struct {
	page *CursorPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorPageAutoPager[T any](page *CursorPage[T], err error) *CursorPageAutoPager[T] {
	return &CursorPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Data) == 0 {
		return false
	}
	if r.idx >= len(r.page.Data) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Data) == 0 {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorPageAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorPageAutoPager[T]) Index() int {
	return r.run
}

type ConversationCursorPage[T any] struct {
	Data    []T    `json:"data"`
	HasMore bool   `json:"has_more"`
	LastID  string `json:"last_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		HasMore     respjson.Field
		LastID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r ConversationCursorPage[T]) RawJSON() string { return r.JSON.raw }
func (r *ConversationCursorPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *ConversationCursorPage[T]) GetNextPage() (res *ConversationCursorPage[T], err error) {
	if len(r.Data) == 0 {
		return nil, nil
	}

	if r.JSON.HasMore.Valid() && r.HasMore == false {
		return nil, nil
	}
	next := r.LastID
	if len(next) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	err = cfg.Apply(option.WithQuery("after", next))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	// A legacy /models response ignores the cursor and repeats the entire catalog.
	if strings.HasSuffix(cfg.Request.URL.Path, "/models") && (res == nil || !res.JSON.HasMore.Valid()) {
		return nil, errors.New("pagination: missing has_more on model list continuation")
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *ConversationCursorPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &ConversationCursorPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type ConversationCursorPageAutoPager[T any] struct {
	page *ConversationCursorPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewConversationCursorPageAutoPager[T any](page *ConversationCursorPage[T], err error) *ConversationCursorPageAutoPager[T] {
	return &ConversationCursorPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

// AsPageAutoPager returns a separate iterator at the current position.
// It preserves the original return type of services that gained pagination.
func (r *ConversationCursorPageAutoPager[T]) AsPageAutoPager() *PageAutoPager[T] {
	pager := &PageAutoPager[T]{cur: r.cur, idx: r.idx, run: r.run, err: r.err}
	if r.page != nil {
		pager.page = &Page[T]{Data: r.page.Data}
		pager.cursor = r.page
		pager.seen = new(tokenHistory)
	}
	return pager
}

func (r *ConversationCursorPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Data) == 0 {
		return false
	}
	if r.idx >= len(r.page.Data) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Data) == 0 {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *ConversationCursorPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *ConversationCursorPageAutoPager[T]) Err() error {
	return r.err
}

func (r *ConversationCursorPageAutoPager[T]) Index() int {
	return r.run
}

type NextCursorPage[T any] struct {
	Data    []T    `json:"data"`
	HasMore bool   `json:"has_more"`
	Next    string `json:"next" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		HasMore     respjson.Field
		Next        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r NextCursorPage[T]) RawJSON() string { return r.JSON.raw }
func (r *NextCursorPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *NextCursorPage[T]) nextCursor() string {
	if r.JSON.HasMore.Valid() && !r.HasMore {
		return ""
	}
	return r.Next
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *NextCursorPage[T]) GetNextPage() (res *NextCursorPage[T], err error) {
	next := r.nextCursor()
	if len(next) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	err = cfg.Apply(option.WithQuery("after", next))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *NextCursorPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &NextCursorPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type NextCursorPageAutoPager[T any] struct {
	page *NextCursorPage[T]
	seen *tokenHistory
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewNextCursorPageAutoPager[T any](page *NextCursorPage[T], err error) *NextCursorPageAutoPager[T] {
	seen := new(tokenHistory)
	if page != nil && page.cfg != nil && page.cfg.Request != nil {
		if token := page.cfg.Request.URL.Query().Get("after"); token != "" {
			seen.remember(token)
		}
	}
	return &NextCursorPageAutoPager[T]{
		seen: seen,
		page: page,
		err:  err,
	}
}

// Next advances to the next item. It follows up to 100 consecutive empty
// pages with continuation tokens before stopping with an error in Err().
func (r *NextCursorPageAutoPager[T]) Next() bool {
	const maxEmptyPages = 100
	emptyPages := 0
	for r.err == nil && r.page != nil && r.idx >= len(r.page.Data) {
		if token := r.page.nextCursor(); token != "" {
			if !r.seen.remember(token) {
				r.err = ErrRepeatedContinuationToken
				return false
			}
			if len(r.page.Data) == 0 {
				emptyPages++
				if emptyPages > maxEmptyPages {
					r.err = errors.New("pagination: too many consecutive empty pages")
					return false
				}
			}
		}
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
	}
	if r.err != nil || r.page == nil {
		return false
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *NextCursorPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *NextCursorPageAutoPager[T]) Err() error {
	return r.err
}

func (r *NextCursorPageAutoPager[T]) Index() int {
	return r.run
}

type TokenPage[T any] struct {
	Data    []T    `json:"data"`
	HasMore bool   `json:"has_more"`
	Next    string `json:"next" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		HasMore     respjson.Field
		Next        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r TokenPage[T]) RawJSON() string { return r.JSON.raw }
func (r *TokenPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *TokenPage[T]) nextToken() string {
	if len(r.Data) == 0 && !r.HasMore {
		return ""
	}

	if r.JSON.HasMore.Valid() && r.HasMore == false {
		return ""
	}
	return r.Next
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *TokenPage[T]) GetNextPage() (res *TokenPage[T], err error) {
	next := r.nextToken()
	if len(next) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	err = cfg.Apply(option.WithQuery("page", next))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *TokenPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &TokenPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

// ErrRepeatedContinuationToken indicates that fetching the next page would revisit a token.
var ErrRepeatedContinuationToken = errors.New("pagination: repeated continuation token")

// tokenHistory detects repeats within the last 128 requests before refetching.
// For longer cycles, Brent's cycle detector keeps one checkpoint for intervals
// of doubling length. A sustained cycle eventually revisits the checkpoint,
// though items may already have been yielded again by then.
type tokenHistory struct {
	recent     [][sha256.Size]byte
	count      uint64
	checkpoint [sha256.Size]byte
}

func (h *tokenHistory) remember(token string) bool {
	const window = 128
	digest := sha256.Sum256([]byte(token))
	if h.count != 0 && digest == h.checkpoint {
		return false
	}
	for _, previous := range h.recent {
		if digest == previous {
			return false
		}
	}
	if len(h.recent) < window {
		h.recent = append(h.recent, digest)
	} else {
		h.recent[h.count%window] = digest
	}
	h.count++
	if h.count&(h.count-1) == 0 { // checkpoint at powers of two
		h.checkpoint = digest
	}
	return true
}

type TokenPageAutoPager[T any] struct {
	page *TokenPage[T]
	seen tokenHistory
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewTokenPageAutoPager[T any](page *TokenPage[T], err error) *TokenPageAutoPager[T] {
	var seen tokenHistory
	if page != nil && page.cfg != nil && page.cfg.Request != nil {
		if token := page.cfg.Request.URL.Query().Get("page"); token != "" {
			seen.remember(token)
		}
	}
	return &TokenPageAutoPager[T]{
		seen: seen,
		page: page,
		err:  err,
	}
}

// Next advances to the next item. It follows up to 100 consecutive empty
// pages with continuation tokens before stopping with an error in Err().
func (r *TokenPageAutoPager[T]) Next() bool {
	const maxEmptyPages = 100
	emptyPages := 0
	for r.err == nil && r.page != nil && r.idx >= len(r.page.Data) {
		if token := r.page.nextToken(); token != "" {
			if !r.seen.remember(token) {
				r.err = ErrRepeatedContinuationToken
				return false
			}
			if len(r.page.Data) == 0 {
				emptyPages++
				if emptyPages > maxEmptyPages {
					r.err = errors.New("pagination: too many consecutive empty pages")
					return false
				}
			}
		}
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
	}
	if r.err != nil || r.page == nil {
		return false
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *TokenPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *TokenPageAutoPager[T]) Err() error {
	return r.err
}

func (r *TokenPageAutoPager[T]) Index() int {
	return r.run
}
