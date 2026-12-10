// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/G-Core/gcore-go/internal/apijson"
	"github.com/G-Core/gcore-go/internal/requestconfig"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/param"
)

// PricingRouterService contains methods and other services that help with
// interacting with the gcore API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPricingRouterService] method instead.
type PricingRouterService struct {
	Options []option.RequestOption
}

// NewPricingRouterService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewPricingRouterService(opts ...option.RequestOption) (r PricingRouterService) {
	r = PricingRouterService{}
	r.Options = opts
	return
}

// Get the price of a router before you create it. The price depends only on
// `region_id` and `external_gateway`. The API ignores other fields. The router is
// free. Only the outgoing traffic through the router gateway has a price.
func (r *PricingRouterService) Preview(ctx context.Context, params PricingRouterPreviewParams, opts ...option.RequestOption) (res *RouterPrice, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.ProjectID, precfg.CloudProjectID)
	if !params.ProjectID.Valid() {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cloud/v1/projects/%v/pricing/routers", params.ProjectID.Value)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type PricingRouterPreviewParams struct {
	// Project ID.
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region to create the router in.
	RegionID int64 `json:"region_id" api:"required"`
	// External gateway of the router. Omit it, or send `null`, to create the router
	// without a gateway. Send an empty object to let the platform select the public
	// network.
	ExternalGateway PricingRouterPreviewParamsExternalGateway `json:"external_gateway,omitzero"`
	paramObj
}

func (r PricingRouterPreviewParams) MarshalJSON() (data []byte, err error) {
	type shadow PricingRouterPreviewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PricingRouterPreviewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// External gateway of the router. Omit it, or send `null`, to create the router
// without a gateway. Send an empty object to let the platform select the public
// network.
type PricingRouterPreviewParamsExternalGateway struct {
	// ID of the public network to connect the router to. If omitted, the platform
	// selects one.
	NetworkID param.Opt[string] `json:"network_id,omitzero" format:"uuid4"`
	// Is SNAT enabled. Defaults to true.
	SnatEnabled param.Opt[bool] `json:"snat_enabled,omitzero"`
	paramObj
}

func (r PricingRouterPreviewParamsExternalGateway) MarshalJSON() (data []byte, err error) {
	type shadow PricingRouterPreviewParamsExternalGateway
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PricingRouterPreviewParamsExternalGateway) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
