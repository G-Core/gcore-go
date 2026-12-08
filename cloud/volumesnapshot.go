// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/G-Core/gcore-go/internal/apijson"
	"github.com/G-Core/gcore-go/internal/apiquery"
	"github.com/G-Core/gcore-go/internal/requestconfig"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/pagination"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/gcore-go/packages/respjson"
)

// VolumeSnapshotService contains methods and other services that help with
// interacting with the gcore API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVolumeSnapshotService] method instead.
type VolumeSnapshotService struct {
	Options []option.RequestOption
}

// NewVolumeSnapshotService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewVolumeSnapshotService(opts ...option.RequestOption) (r VolumeSnapshotService) {
	r = VolumeSnapshotService{}
	r.Options = opts
	return
}

// Create a new snapshot from a volume.
func (r *VolumeSnapshotService) New(ctx context.Context, params VolumeSnapshotNewParams, opts ...option.RequestOption) (res *TaskIDList, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.ProjectID, precfg.CloudProjectID)
	requestconfig.UseDefaultParam(&params.RegionID, precfg.CloudRegionID)
	if !params.ProjectID.Valid() {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	if !params.RegionID.Valid() {
		err = errors.New("missing required region_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cloud/v1/snapshots/%v/%v", params.ProjectID.Value, params.RegionID.Value)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Rename snapshot or update tags.
func (r *VolumeSnapshotService) Update(ctx context.Context, snapshotID string, params VolumeSnapshotUpdateParams, opts ...option.RequestOption) (res *Snapshot, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.ProjectID, precfg.CloudProjectID)
	requestconfig.UseDefaultParam(&params.RegionID, precfg.CloudRegionID)
	if !params.ProjectID.Valid() {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	if !params.RegionID.Valid() {
		err = errors.New("missing required region_id parameter")
		return nil, err
	}
	if snapshotID == "" {
		err = errors.New("missing required snapshot_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cloud/v1/snapshots/%v/%v/%s", params.ProjectID.Value, params.RegionID.Value, snapshotID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// List all volume snapshots in the specified project and region. Results can be
// filtered by volume, instance, schedule, or lifecycle policy.
func (r *VolumeSnapshotService) List(ctx context.Context, params VolumeSnapshotListParams, opts ...option.RequestOption) (res *pagination.OffsetPage[Snapshot], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.ProjectID, precfg.CloudProjectID)
	requestconfig.UseDefaultParam(&params.RegionID, precfg.CloudRegionID)
	if !params.ProjectID.Valid() {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	if !params.RegionID.Valid() {
		err = errors.New("missing required region_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cloud/v1/snapshots/%v/%v", params.ProjectID.Value, params.RegionID.Value)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List all volume snapshots in the specified project and region. Results can be
// filtered by volume, instance, schedule, or lifecycle policy.
func (r *VolumeSnapshotService) ListAutoPaging(ctx context.Context, params VolumeSnapshotListParams, opts ...option.RequestOption) *pagination.OffsetPageAutoPager[Snapshot] {
	return pagination.NewOffsetPageAutoPager(r.List(ctx, params, opts...))
}

// Delete a specific snapshot.
func (r *VolumeSnapshotService) Delete(ctx context.Context, snapshotID string, body VolumeSnapshotDeleteParams, opts ...option.RequestOption) (res *TaskIDList, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&body.ProjectID, precfg.CloudProjectID)
	requestconfig.UseDefaultParam(&body.RegionID, precfg.CloudRegionID)
	if !body.ProjectID.Valid() {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	if !body.RegionID.Valid() {
		err = errors.New("missing required region_id parameter")
		return nil, err
	}
	if snapshotID == "" {
		err = errors.New("missing required snapshot_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cloud/v1/snapshots/%v/%v/%s", body.ProjectID.Value, body.RegionID.Value, snapshotID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Get detailed information about a specific snapshot.
func (r *VolumeSnapshotService) Get(ctx context.Context, snapshotID string, query VolumeSnapshotGetParams, opts ...option.RequestOption) (res *Snapshot, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&query.ProjectID, precfg.CloudProjectID)
	requestconfig.UseDefaultParam(&query.RegionID, precfg.CloudRegionID)
	if !query.ProjectID.Valid() {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	if !query.RegionID.Valid() {
		err = errors.New("missing required region_id parameter")
		return nil, err
	}
	if snapshotID == "" {
		err = errors.New("missing required snapshot_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cloud/v1/snapshots/%v/%v/%s", query.ProjectID.Value, query.RegionID.Value, snapshotID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type Snapshot struct {
	// Snapshot ID
	ID string `json:"id" api:"required" format:"uuid4"`
	// Datetime when the snapshot was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Task that created this entity
	CreatorTaskID string `json:"creator_task_id" api:"required" format:"uuid4"`
	// Snapshot description. The value is null if the snapshot has no description.
	Description string `json:"description" api:"required"`
	// Snapshot name
	Name string `json:"name" api:"required"`
	// Project ID
	ProjectID int64 `json:"project_id" api:"required"`
	// Region name
	Region string `json:"region" api:"required"`
	// Region ID
	RegionID int64 `json:"region_id" api:"required"`
	// Snapshot size, GiB
	Size int64 `json:"size" api:"required"`
	// Snapshot status
	//
	// Any of "available", "backing-up", "creating", "deleted", "deleting", "error",
	// "error_deleting", "restoring", "unmanaging".
	Status SnapshotStatus `json:"status" api:"required"`
	// List of key-value tags associated with the resource. A tag is a key-value pair
	// that can be associated with a resource, enabling efficient filtering and
	// grouping for better organization and management. Some tags are read-only and
	// cannot be modified by the user. Tags are also integrated with cost reports,
	// allowing cost data to be filtered based on tag keys or values.
	Tags []Tag `json:"tags" api:"required"`
	// The UUID of the active task that currently holds a lock on the resource. This
	// lock prevents concurrent modifications to ensure consistency. If `null`, the
	// resource is not locked.
	TaskID string `json:"task_id" api:"required" format:"uuid4"`
	// Datetime when the snapshot was last updated. The value is null if the snapshot
	// was never updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// ID of the volume this snapshot was made from
	VolumeID string `json:"volume_id" api:"required" format:"uuid4"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		CreatorTaskID respjson.Field
		Description   respjson.Field
		Name          respjson.Field
		ProjectID     respjson.Field
		Region        respjson.Field
		RegionID      respjson.Field
		Size          respjson.Field
		Status        respjson.Field
		Tags          respjson.Field
		TaskID        respjson.Field
		UpdatedAt     respjson.Field
		VolumeID      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Snapshot) RawJSON() string { return r.JSON.raw }
func (r *Snapshot) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Snapshot status
type SnapshotStatus string

const (
	SnapshotStatusAvailable     SnapshotStatus = "available"
	SnapshotStatusBackingUp     SnapshotStatus = "backing-up"
	SnapshotStatusCreating      SnapshotStatus = "creating"
	SnapshotStatusDeleted       SnapshotStatus = "deleted"
	SnapshotStatusDeleting      SnapshotStatus = "deleting"
	SnapshotStatusError         SnapshotStatus = "error"
	SnapshotStatusErrorDeleting SnapshotStatus = "error_deleting"
	SnapshotStatusRestoring     SnapshotStatus = "restoring"
	SnapshotStatusUnmanaging    SnapshotStatus = "unmanaging"
)

type VolumeSnapshotNewParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`
	// Snapshot name
	Name string `json:"name" api:"required"`
	// Volume ID to make snapshot of
	VolumeID string `json:"volume_id" api:"required" format:"uuid4"`
	// Snapshot description. Cannot contain characters above U+FFFF.
	Description param.Opt[string] `json:"description,omitzero"`
	// Key-value tags to associate with the resource. A tag is a key-value pair that
	// can be associated with a resource, enabling efficient filtering and grouping for
	// better organization and management. Both tag keys and values have a maximum
	// length of 255 characters. Tag keys and values cannot contain characters from
	// U+0080 to U+00FF or above U+FFFF. Some tags are read-only and cannot be modified
	// by the user. Tags are also integrated with cost reports, allowing cost data to
	// be filtered based on tag keys or values.
	Tags map[string]string `json:"tags,omitzero"`
	paramObj
}

func (r VolumeSnapshotNewParams) MarshalJSON() (data []byte, err error) {
	type shadow VolumeSnapshotNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VolumeSnapshotNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VolumeSnapshotUpdateParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`
	// Display name for the snapshot (3-63 chars). Used in customer portal and API.
	// Does not affect snapshot data.
	Name param.Opt[string] `json:"name,omitzero"`
	// Update key-value tags using JSON Merge Patch semantics (RFC 7396). Provide
	// key-value pairs to add or update tags. Set tag values to `null` to remove tags.
	// Unspecified tags remain unchanged. Read-only tags are always preserved and
	// cannot be modified.
	//
	// **Examples:**
	//
	//   - **Add/update tags:**
	//     `{'tags': {'environment': 'production', 'team': 'backend'}}` adds new tags or
	//     updates existing ones.
	//   - **Delete tags:** `{'tags': {'old_tag': null}}` removes specific tags.
	//   - **Remove all tags:** `{'tags': null}` removes all user-managed tags (read-only
	//     tags are preserved).
	//   - **Partial update:** `{'tags': {'environment': 'staging'}}` only updates
	//     specified tags.
	//   - **Mixed operations:**
	//     `{'tags': {'environment': 'production', 'cost_center': 'engineering', 'deprecated_tag': null}}`
	//     adds/updates 'environment' and 'cost_center' while removing 'deprecated_tag',
	//     preserving other existing tags.
	//   - **Replace all:** first delete existing tags with null values, then add new
	//     ones in the same request.
	Tags TagUpdateMap `json:"tags,omitzero"`
	paramObj
}

func (r VolumeSnapshotUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow VolumeSnapshotUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VolumeSnapshotUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VolumeSnapshotListParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`
	// Optional. Filter snapshots by the instance whose volumes were snapshotted
	InstanceID param.Opt[string] `query:"instance_id,omitzero" json:"-"`
	// Optional. Filter by lifecycle policy ID
	LifecyclePolicyID param.Opt[int64] `query:"lifecycle_policy_id,omitzero" json:"-"`
	// Limit of items on a single page
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Offset in results list
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	// Optional. Filter by schedule ID
	ScheduleID param.Opt[string] `query:"schedule_id,omitzero" json:"-"`
	// Optional. Filter by volume ID
	VolumeID param.Opt[string] `query:"volume_id,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VolumeSnapshotListParams]'s query parameters as
// `url.Values`.
func (r VolumeSnapshotListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VolumeSnapshotDeleteParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`
	paramObj
}

type VolumeSnapshotGetParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`
	paramObj
}
