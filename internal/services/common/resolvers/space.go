package resolvers

import (
	"context"
	"errors"

	"github.com/weaveplatform/infraweave/pkg/client/api"
	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

// Parent resolves the root alias or an omitted parent to the account's top space slug.
func Parent(ctx context.Context, c *sdk.Client, id string) (string, error) {
	if id != "" && id != constants.RootSpaceAlias {
		return id, nil
	}
	p := &api.SpacesParams{}
	for {
		r, e := c.API.SpacesWithResponse(ctx, p)
		if e != nil {
			return "", e
		}
		if e = sdk.Check(r.HTTPResponse, r.Body); e != nil {
			return "", e
		}
		if r.JSON200 == nil {
			break
		}
		for _, s := range r.JSON200.Items {
			if s.ParentSpace == nil && s.Id != "" {
				return s.Id, nil
			}
		}
		if r.JSON200.NextCursor == nil {
			break
		}
		p.Cursor = r.JSON200.NextCursor
	}
	return "", errors.New("top space unavailable")
}
