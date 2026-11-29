package taptap

import (
	"context"
	"iter"

	commonv1 "github.com/TapTap-Pay/sdk-go/gen/taptap/common/v1"
)

// Page is one chunk of items returned by a List endpoint, plus the
// cursor pagination response returned by the server. Used by Iter to
// expose every page of a List call as a Go 1.23 range-over-func iterator.
type Page[T any] struct {
	Items []T
	Page  *commonv1.PageResponse
}

// FetchPageFunc is the per-page callback the caller supplies to Iter.
// It receives a cursor page token (empty string for the first page) and
// returns the items on that page plus the server's pagination response.
type FetchPageFunc[T any] func(ctx context.Context, pageToken string) (items []T, page *commonv1.PageResponse, err error)

// Iter walks every page of a List endpoint, surfacing one Page at a
// time. Use Items if you'd rather flatten to individual items.
//
// Example:
//
//	for page, err := range taptap.Iter(ctx, func(ctx context.Context, pageToken string) ([]*marketplacev1.Subvendor, *commonv1.PageResponse, error) {
//	    resp, err := client.Subvendors.ListSubvendors(ctx, connect.NewRequest(&marketplacev1.ListSubvendorsRequest{
//	        VendorId: vendorID,
//	        Page:     &commonv1.PageRequest{PageToken: pageToken, PageSize: 50},
//	    }))
//	    if err != nil {
//	        return nil, nil, err
//	    }
//	    return resp.Msg.GetSubvendors(), resp.Msg.GetPage(), nil
//	}) {
//	    if err != nil {
//	        return err
//	    }
//	    for _, sv := range page.Items {
//	        fmt.Println(sv.GetId())
//	    }
//	}
func Iter[T any](ctx context.Context, fetch FetchPageFunc[T]) iter.Seq2[Page[T], error] {
	return func(yield func(Page[T], error) bool) {
		pageToken := ""
		for {
			items, pageResp, err := fetch(ctx, pageToken)
			if err != nil {
				yield(Page[T]{}, err)
				return
			}
			if !yield(Page[T]{Items: items, Page: pageResp}, nil) {
				return
			}
			if pageResp == nil || pageResp.GetNextPageToken() == "" {
				return
			}
			pageToken = pageResp.GetNextPageToken()
		}
	}
}

// Items flattens a paged iterator to one item at a time. Errors from
// the underlying fetch surface as a (zero, err) pair and terminate
// iteration.
//
// Example:
//
//	for link, err := range taptap.Items(taptap.Iter(ctx, fetch)) {
//	    if err != nil {
//	        return err
//	    }
//	    fmt.Println(link.Id)
//	}
func Items[T any](pages iter.Seq2[Page[T], error]) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for page, err := range pages {
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
		}
	}
}
