// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud

import (
	"github.com/G-Core/gcore-go/internal/apijson"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/respjson"
)

// K8SService contains methods and other services that help with interacting with
// the gcore API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewK8SService] method instead.
type K8SService struct {
	Options  []option.RequestOption
	Versions K8SVersionService
	Flavors  K8SFlavorService
	// Managed Kubernetes clusters with configurable worker node pools, networking, and
	// cluster add-ons.
	Clusters K8SClusterService
}

// NewK8SService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewK8SService(opts ...option.RequestOption) (r K8SService) {
	r = K8SService{}
	r.Options = opts
	r.Versions = NewK8SVersionService(opts...)
	r.Flavors = NewK8SFlavorService(opts...)
	r.Clusters = NewK8SClusterService(opts...)
	return
}

type K8SClusterVersion struct {
	// List of supported Kubernetes cluster versions
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r K8SClusterVersion) RawJSON() string { return r.JSON.raw }
func (r *K8SClusterVersion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
