// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/G-Core/gcore-go/internal/apijson"
	"github.com/G-Core/gcore-go/internal/apiquery"
	"github.com/G-Core/gcore-go/internal/requestconfig"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/pagination"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/gcore-go/packages/respjson"
	"github.com/G-Core/gcore-go/shared/constant"
)

// File shares provide NFS-based shared storage that can be mounted by virtual
// machines and Kubernetes clusters for persistent data.
//
// FileShareService contains methods and other services that help with interacting
// with the gcore API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewFileShareService] method instead.
type FileShareService struct {
	Options []option.RequestOption
	// File share access rules control which IP addresses can mount a file share and
	// their permissions (read-only or read-write).
	AccessRules FileShareAccessRuleService
}

// NewFileShareService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewFileShareService(opts ...option.RequestOption) (r FileShareService) {
	r = FileShareService{}
	r.Options = opts
	r.AccessRules = NewFileShareAccessRuleService(opts...)
	return
}

// Create file share
func (r *FileShareService) New(ctx context.Context, params FileShareNewParams, opts ...option.RequestOption) (res *TaskIDList, err error) {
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
	path := fmt.Sprintf("cloud/v1/file_shares/%v/%v", params.ProjectID.Value, params.RegionID.Value)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Rename file share, update tags or set share specific properties
func (r *FileShareService) Update(ctx context.Context, fileShareID string, params FileShareUpdateParams, opts ...option.RequestOption) (res *TaskIDList, err error) {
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
	if fileShareID == "" {
		err = errors.New("missing required file_share_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cloud/v3/file_shares/%v/%v/%s", params.ProjectID.Value, params.RegionID.Value, fileShareID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// List file shares
func (r *FileShareService) List(ctx context.Context, params FileShareListParams, opts ...option.RequestOption) (res *pagination.OffsetPage[FileShare], err error) {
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
	path := fmt.Sprintf("cloud/v1/file_shares/%v/%v", params.ProjectID.Value, params.RegionID.Value)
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

// List file shares
func (r *FileShareService) ListAutoPaging(ctx context.Context, params FileShareListParams, opts ...option.RequestOption) *pagination.OffsetPageAutoPager[FileShare] {
	return pagination.NewOffsetPageAutoPager(r.List(ctx, params, opts...))
}

// Delete file share
func (r *FileShareService) Delete(ctx context.Context, fileShareID string, body FileShareDeleteParams, opts ...option.RequestOption) (res *TaskIDList, err error) {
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
	if fileShareID == "" {
		err = errors.New("missing required file_share_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cloud/v1/file_shares/%v/%v/%s", body.ProjectID.Value, body.RegionID.Value, fileShareID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Get file share
func (r *FileShareService) Get(ctx context.Context, fileShareID string, query FileShareGetParams, opts ...option.RequestOption) (res *FileShare, err error) {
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
	if fileShareID == "" {
		err = errors.New("missing required file_share_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cloud/v1/file_shares/%v/%v/%s", query.ProjectID.Value, query.RegionID.Value, fileShareID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Resize file share
func (r *FileShareService) Resize(ctx context.Context, fileShareID string, params FileShareResizeParams, opts ...option.RequestOption) (res *TaskIDList, err error) {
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
	if fileShareID == "" {
		err = errors.New("missing required file_share_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cloud/v1/file_shares/%v/%v/%s/extend", params.ProjectID.Value, params.RegionID.Value, fileShareID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type FileShare struct {
	// File share ID
	ID string `json:"id" api:"required" format:"uuid4"`
	// Connection point. Can be null during File share creation
	ConnectionPoint string `json:"connection_point" api:"required"`
	// Datetime when the file share was created
	CreatedAt string `json:"created_at" api:"required"`
	// Task that created this entity
	CreatorTaskID string `json:"creator_task_id" api:"required" format:"uuid4"`
	// File share name
	Name string `json:"name" api:"required"`
	// Network and subnet of the file share.
	Network FileShareNetwork `json:"network" api:"required"`
	// Deprecated. Use `network.network_id` instead. Network ID.
	//
	// Deprecated: deprecated
	NetworkID string `json:"network_id" api:"required" format:"uuid4"`
	// Deprecated. Use `network.network_name` instead. Network name.
	//
	// Deprecated: deprecated
	NetworkName string `json:"network_name" api:"required"`
	// Project ID
	ProjectID int64 `json:"project_id" api:"required"`
	// File share protocol
	Protocol string `json:"protocol" api:"required"`
	// Region name
	Region string `json:"region" api:"required"`
	// Region ID
	RegionID int64 `json:"region_id" api:"required"`
	// Share network name. May be null if the file share was created with volume type
	// VAST
	ShareNetworkName string `json:"share_network_name" api:"required"`
	// Share settings specific to the file share type
	ShareSettings FileShareShareSettingsUnion `json:"share_settings" api:"required"`
	// File share size in GiB
	Size int64 `json:"size" api:"required"`
	// File share status
	//
	// Any of "available", "awaiting_transfer", "backup_creating", "backup_restoring",
	// "backup_restoring_error", "creating", "creating_from_snapshot", "deleted",
	// "deleting", "ensuring", "error", "error_deleting", "extending",
	// "extending_error", "inactive", "manage_error", "manage_starting", "migrating",
	// "migrating_to", "replication_change", "reverting", "reverting_error",
	// "shrinking", "shrinking_error", "shrinking_possible_data_loss_error",
	// "unmanage_error", "unmanage_starting", "unmanaged".
	Status FileShareStatus `json:"status" api:"required"`
	// Deprecated. Use `network.subnet_id` instead. Subnet ID.
	//
	// Deprecated: deprecated
	SubnetID string `json:"subnet_id" api:"required" format:"uuid4"`
	// Deprecated. Use `network.subnet_name` instead. Subnet name.
	//
	// Deprecated: deprecated
	SubnetName string `json:"subnet_name" api:"required"`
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
	// File share type name
	//
	// Any of "ddn", "standard", "vast".
	TypeName FileShareTypeName `json:"type_name" api:"required"`
	// Deprecated. Use `type_name` instead. File share disk type
	//
	// Any of "ddn_share_type", "default_share_type", "vast_share_type".
	//
	// Deprecated: deprecated
	VolumeType FileShareVolumeType `json:"volume_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		ConnectionPoint  respjson.Field
		CreatedAt        respjson.Field
		CreatorTaskID    respjson.Field
		Name             respjson.Field
		Network          respjson.Field
		NetworkID        respjson.Field
		NetworkName      respjson.Field
		ProjectID        respjson.Field
		Protocol         respjson.Field
		Region           respjson.Field
		RegionID         respjson.Field
		ShareNetworkName respjson.Field
		ShareSettings    respjson.Field
		Size             respjson.Field
		Status           respjson.Field
		SubnetID         respjson.Field
		SubnetName       respjson.Field
		Tags             respjson.Field
		TaskID           respjson.Field
		TypeName         respjson.Field
		VolumeType       respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileShare) RawJSON() string { return r.JSON.raw }
func (r *FileShare) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Network and subnet of the file share.
type FileShareNetwork struct {
	// Network ID.
	NetworkID string `json:"network_id" api:"required" format:"uuid4"`
	// Network name.
	NetworkName string `json:"network_name" api:"required"`
	// ID of the subnet that the file share uses.
	SubnetID string `json:"subnet_id" api:"required" format:"uuid4"`
	// Subnet name.
	SubnetName string `json:"subnet_name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		NetworkID   respjson.Field
		NetworkName respjson.Field
		SubnetID    respjson.Field
		SubnetName  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileShareNetwork) RawJSON() string { return r.JSON.raw }
func (r *FileShareNetwork) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FileShareShareSettingsUnion contains all possible properties and values from
// [FileShareShareSettingsStandard], [FileShareShareSettingsDdn],
// [FileShareShareSettingsVast].
//
// Use the [FileShareShareSettingsUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FileShareShareSettingsUnion struct {
	// Any of "standard", "ddn", "vast".
	TypeName string `json:"type_name"`
	// This field is from variant [FileShareShareSettingsDdn].
	Gid int64 `json:"gid"`
	// This field is from variant [FileShareShareSettingsDdn].
	Projid int64 `json:"projid"`
	// This field is from variant [FileShareShareSettingsDdn].
	Uid int64 `json:"uid"`
	// This field is from variant [FileShareShareSettingsVast].
	AllowedCharacters string `json:"allowed_characters"`
	// This field is from variant [FileShareShareSettingsVast].
	PathLength string `json:"path_length"`
	// This field is from variant [FileShareShareSettingsVast].
	Quota FileShareShareSettingsVastQuota `json:"quota"`
	// This field is from variant [FileShareShareSettingsVast].
	RootSquash bool `json:"root_squash"`
	// This field is from variant [FileShareShareSettingsVast].
	TrashAccess bool `json:"trash_access"`
	JSON        struct {
		TypeName          respjson.Field
		Gid               respjson.Field
		Projid            respjson.Field
		Uid               respjson.Field
		AllowedCharacters respjson.Field
		PathLength        respjson.Field
		Quota             respjson.Field
		RootSquash        respjson.Field
		TrashAccess       respjson.Field
		raw               string
	} `json:"-"`
}

// anyFileShareShareSettings is implemented by each variant of
// [FileShareShareSettingsUnion] to add type safety for the return type of
// [FileShareShareSettingsUnion.AsAny]
type anyFileShareShareSettings interface {
	implFileShareShareSettingsUnion()
}

func (FileShareShareSettingsStandard) implFileShareShareSettingsUnion() {}
func (FileShareShareSettingsDdn) implFileShareShareSettingsUnion()      {}
func (FileShareShareSettingsVast) implFileShareShareSettingsUnion()     {}

// Use the following switch statement to find the correct variant
//
//	switch variant := FileShareShareSettingsUnion.AsAny().(type) {
//	case cloud.FileShareShareSettingsStandard:
//	case cloud.FileShareShareSettingsDdn:
//	case cloud.FileShareShareSettingsVast:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u FileShareShareSettingsUnion) AsAny() anyFileShareShareSettings {
	switch u.TypeName {
	case "standard":
		return u.AsStandard()
	case "ddn":
		return u.AsDdn()
	case "vast":
		return u.AsVast()
	}
	return nil
}

func (u FileShareShareSettingsUnion) AsStandard() (v FileShareShareSettingsStandard) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FileShareShareSettingsUnion) AsDdn() (v FileShareShareSettingsDdn) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FileShareShareSettingsUnion) AsVast() (v FileShareShareSettingsVast) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FileShareShareSettingsUnion) RawJSON() string { return u.JSON.raw }

func (r *FileShareShareSettingsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileShareShareSettingsStandard struct {
	// Standard file share type
	TypeName constant.Standard `json:"type_name" default:"standard"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TypeName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileShareShareSettingsStandard) RawJSON() string { return r.JSON.raw }
func (r *FileShareShareSettingsStandard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileShareShareSettingsDdn struct {
	// Group ID being owner of the share. The value is null if the share has no group
	// owner.
	Gid int64 `json:"gid" api:"required"`
	// Exascaler project ID. The value is null if the share has no project ID.
	Projid int64 `json:"projid" api:"required"`
	// DDN file share type
	TypeName constant.Ddn `json:"type_name" default:"ddn"`
	// User ID being owner of the share. The value is null if the share has no user
	// owner.
	Uid int64 `json:"uid" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Gid         respjson.Field
		Projid      respjson.Field
		TypeName    respjson.Field
		Uid         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileShareShareSettingsDdn) RawJSON() string { return r.JSON.raw }
func (r *FileShareShareSettingsDdn) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileShareShareSettingsVast struct {
	// Allowed characters of the file share. The value is null if the share does not
	// set them.
	//
	// Any of "LCD", "NPL".
	AllowedCharacters string `json:"allowed_characters" api:"required"`
	// Path length rule of the file share. The value is null if the share does not set
	// a path length rule.
	//
	// Any of "LCD", "NPL".
	PathLength string `json:"path_length" api:"required"`
	// User and group quotas of the file share. The value is `null` if quotas are
	// disabled or if the quotas are not available.
	Quota FileShareShareSettingsVastQuota `json:"quota" api:"required"`
	// Enables or disables root squash for NFS clients.
	//
	//   - If `true`, root squash is enabled: the root user is mapped to nobody for all
	//     file and folder management operations on the export.
	//   - If `false`, root squash is disabled: the NFS client `root` user retains root
	//     privileges.
	RootSquash bool `json:"root_squash" api:"required"`
	// Shows whether clients within the share's access range can move files and folders
	// to the hidden `.vast_trash` folder for asynchronous deletion.
	TrashAccess bool `json:"trash_access" api:"required"`
	// Vast file share type
	TypeName constant.Vast `json:"type_name" default:"vast"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AllowedCharacters respjson.Field
		PathLength        respjson.Field
		Quota             respjson.Field
		RootSquash        respjson.Field
		TrashAccess       respjson.Field
		TypeName          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileShareShareSettingsVast) RawJSON() string { return r.JSON.raw }
func (r *FileShareShareSettingsVast) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// User and group quotas of the file share. The value is `null` if quotas are
// disabled or if the quotas are not available.
type FileShareShareSettingsVastQuota struct {
	// Quota for each group without an override. The value is `null` if there is no
	// default.
	DefaultGroupQuota FileShareShareSettingsVastQuotaDefaultGroupQuota `json:"default_group_quota" api:"required"`
	// Quota for each user without an override. The value is `null` if there is no
	// default.
	DefaultUserQuota FileShareShareSettingsVastQuotaDefaultUserQuota `json:"default_user_quota" api:"required"`
	// Quotas for specified users and groups.
	Overrides []FileShareShareSettingsVastQuotaOverride `json:"overrides" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultGroupQuota respjson.Field
		DefaultUserQuota  respjson.Field
		Overrides         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileShareShareSettingsVastQuota) RawJSON() string { return r.JSON.raw }
func (r *FileShareShareSettingsVastQuota) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Quota for each group without an override. The value is `null` if there is no
// default.
type FileShareShareSettingsVastQuotaDefaultGroupQuota struct {
	// Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format.
	GracePeriod string `json:"grace_period" api:"required"`
	// Maximum capacity in bytes. Write operations fail when the usage reaches this
	// limit.
	HardLimit int64 `json:"hard_limit" api:"required"`
	// Capacity in bytes that starts the grace period.
	SoftLimit int64 `json:"soft_limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GracePeriod respjson.Field
		HardLimit   respjson.Field
		SoftLimit   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileShareShareSettingsVastQuotaDefaultGroupQuota) RawJSON() string { return r.JSON.raw }
func (r *FileShareShareSettingsVastQuotaDefaultGroupQuota) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Quota for each user without an override. The value is `null` if there is no
// default.
type FileShareShareSettingsVastQuotaDefaultUserQuota struct {
	// Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format.
	GracePeriod string `json:"grace_period" api:"required"`
	// Maximum capacity in bytes. Write operations fail when the usage reaches this
	// limit.
	HardLimit int64 `json:"hard_limit" api:"required"`
	// Capacity in bytes that starts the grace period.
	SoftLimit int64 `json:"soft_limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GracePeriod respjson.Field
		HardLimit   respjson.Field
		SoftLimit   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileShareShareSettingsVastQuotaDefaultUserQuota) RawJSON() string { return r.JSON.raw }
func (r *FileShareShareSettingsVastQuotaDefaultUserQuota) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileShareShareSettingsVastQuotaOverride struct {
	// Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format.
	GracePeriod string `json:"grace_period" api:"required"`
	// Maximum capacity in bytes. Write operations fail when the usage reaches this
	// limit.
	HardLimit int64 `json:"hard_limit" api:"required"`
	// Numeric user ID or group ID.
	Identifier int64 `json:"identifier" api:"required"`
	// Type of `identifier`. The value `uid` is for a user and `gid` is for a group.
	//
	// Any of "gid", "uid".
	IdentifierType string `json:"identifier_type" api:"required"`
	// Capacity in bytes that starts the grace period.
	SoftLimit int64 `json:"soft_limit" api:"required"`
	// Usage state of the quota. `OK` means that the usage is below the limits.
	// `SOFT_EXCEEDED`, `INODE_SOFT_EXCEEDED` and `SOFT_BOTH_EXCEEDED` mean that the
	// capacity, the number of files or both are above the soft limit. `GRACE_EXPIRED`
	// means that the grace period is over and write operations fail. `HARD_EXCEEDED`,
	// `INODE_HARD_EXCEEDED` and `HARD_BOTH_EXCEEDED` mean that the capacity, the
	// number of files or both are at the hard limit and write operations fail.
	// `FAILED` means that the system cannot get the state. `UNKNOWN` means that the
	// state is not available.
	//
	// Any of "FAILED", "GRACE_EXPIRED", "HARD_BOTH_EXCEEDED", "HARD_EXCEEDED",
	// "INODE_HARD_EXCEEDED", "INODE_SOFT_EXCEEDED", "OK", "SOFT_BOTH_EXCEEDED",
	// "SOFT_EXCEEDED", "UNKNOWN".
	State string `json:"state" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GracePeriod    respjson.Field
		HardLimit      respjson.Field
		Identifier     respjson.Field
		IdentifierType respjson.Field
		SoftLimit      respjson.Field
		State          respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileShareShareSettingsVastQuotaOverride) RawJSON() string { return r.JSON.raw }
func (r *FileShareShareSettingsVastQuotaOverride) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// File share status
type FileShareStatus string

const (
	FileShareStatusAvailable                      FileShareStatus = "available"
	FileShareStatusAwaitingTransfer               FileShareStatus = "awaiting_transfer"
	FileShareStatusBackupCreating                 FileShareStatus = "backup_creating"
	FileShareStatusBackupRestoring                FileShareStatus = "backup_restoring"
	FileShareStatusBackupRestoringError           FileShareStatus = "backup_restoring_error"
	FileShareStatusCreating                       FileShareStatus = "creating"
	FileShareStatusCreatingFromSnapshot           FileShareStatus = "creating_from_snapshot"
	FileShareStatusDeleted                        FileShareStatus = "deleted"
	FileShareStatusDeleting                       FileShareStatus = "deleting"
	FileShareStatusEnsuring                       FileShareStatus = "ensuring"
	FileShareStatusError                          FileShareStatus = "error"
	FileShareStatusErrorDeleting                  FileShareStatus = "error_deleting"
	FileShareStatusExtending                      FileShareStatus = "extending"
	FileShareStatusExtendingError                 FileShareStatus = "extending_error"
	FileShareStatusInactive                       FileShareStatus = "inactive"
	FileShareStatusManageError                    FileShareStatus = "manage_error"
	FileShareStatusManageStarting                 FileShareStatus = "manage_starting"
	FileShareStatusMigrating                      FileShareStatus = "migrating"
	FileShareStatusMigratingTo                    FileShareStatus = "migrating_to"
	FileShareStatusReplicationChange              FileShareStatus = "replication_change"
	FileShareStatusReverting                      FileShareStatus = "reverting"
	FileShareStatusRevertingError                 FileShareStatus = "reverting_error"
	FileShareStatusShrinking                      FileShareStatus = "shrinking"
	FileShareStatusShrinkingError                 FileShareStatus = "shrinking_error"
	FileShareStatusShrinkingPossibleDataLossError FileShareStatus = "shrinking_possible_data_loss_error"
	FileShareStatusUnmanageError                  FileShareStatus = "unmanage_error"
	FileShareStatusUnmanageStarting               FileShareStatus = "unmanage_starting"
	FileShareStatusUnmanaged                      FileShareStatus = "unmanaged"
)

// File share type name
type FileShareTypeName string

const (
	FileShareTypeNameDdn      FileShareTypeName = "ddn"
	FileShareTypeNameStandard FileShareTypeName = "standard"
	FileShareTypeNameVast     FileShareTypeName = "vast"
)

// Deprecated. Use `type_name` instead. File share disk type
type FileShareVolumeType string

const (
	FileShareVolumeTypeDdnShareType     FileShareVolumeType = "ddn_share_type"
	FileShareVolumeTypeDefaultShareType FileShareVolumeType = "default_share_type"
	FileShareVolumeTypeVastShareType    FileShareVolumeType = "vast_share_type"
)

type FileShareNewParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set.
	OfCreateStandardFileShareSerializer *FileShareNewParamsBodyCreateStandardFileShareSerializer `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfCreateDdnFileShareSerializer *FileShareNewParamsBodyCreateDdnFileShareSerializer `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfCreateVastFileShareSerializer *FileShareNewParamsBodyCreateVastFileShareSerializer `json:",inline"`

	paramObj
}

func (u FileShareNewParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfCreateStandardFileShareSerializer, u.OfCreateDdnFileShareSerializer, u.OfCreateVastFileShareSerializer)
}
func (r *FileShareNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Name, Network, Protocol, Size are required.
type FileShareNewParamsBodyCreateStandardFileShareSerializer struct {
	// File share name
	Name string `json:"name" api:"required"`
	// File share network configuration
	Network FileShareNewParamsBodyCreateStandardFileShareSerializerNetwork `json:"network,omitzero" api:"required"`
	// File share size in GiB
	Size int64 `json:"size" api:"required"`
	// Access Rules
	Access []FileShareNewParamsBodyCreateStandardFileShareSerializerAccess `json:"access,omitzero"`
	// Key-value tags to associate with the resource. A tag is a key-value pair that
	// can be associated with a resource, enabling efficient filtering and grouping for
	// better organization and management. Both tag keys and values have a maximum
	// length of 255 characters. Tag keys and values cannot contain characters from
	// U+0080 to U+00FF or above U+FFFF. Some tags are read-only and cannot be modified
	// by the user. Tags are also integrated with cost reports, allowing cost data to
	// be filtered based on tag keys or values.
	Tags map[string]string `json:"tags,omitzero"`
	// Standard file share type
	//
	// Any of "standard".
	TypeName string `json:"type_name,omitzero"`
	// Deprecated. Use `type_name` instead.
	//
	// Any of "default_share_type".
	//
	// Deprecated: deprecated
	VolumeType string `json:"volume_type,omitzero"`
	// File share protocol
	//
	// This field can be elided, and will marshal its zero value as "NFS".
	Protocol constant.Nfs `json:"protocol" default:"NFS"`
	paramObj
}

func (r FileShareNewParamsBodyCreateStandardFileShareSerializer) MarshalJSON() (data []byte, err error) {
	type shadow FileShareNewParamsBodyCreateStandardFileShareSerializer
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareNewParamsBodyCreateStandardFileShareSerializer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FileShareNewParamsBodyCreateStandardFileShareSerializer](
		"type_name", "standard",
	)
	apijson.RegisterFieldValidator[FileShareNewParamsBodyCreateStandardFileShareSerializer](
		"volume_type", "default_share_type",
	)
}

// File share network configuration
//
// The property NetworkID is required.
type FileShareNewParamsBodyCreateStandardFileShareSerializerNetwork struct {
	// Network ID.
	NetworkID string `json:"network_id" api:"required" format:"uuid4"`
	// Subnetwork ID. If the subnet is not selected, it will be selected automatically.
	SubnetID param.Opt[string] `json:"subnet_id,omitzero" format:"uuid4"`
	paramObj
}

func (r FileShareNewParamsBodyCreateStandardFileShareSerializerNetwork) MarshalJSON() (data []byte, err error) {
	type shadow FileShareNewParamsBodyCreateStandardFileShareSerializerNetwork
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareNewParamsBodyCreateStandardFileShareSerializerNetwork) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties AccessMode, IPAddress are required.
type FileShareNewParamsBodyCreateStandardFileShareSerializerAccess struct {
	// Access mode
	//
	// Any of "ro", "rw".
	AccessMode string `json:"access_mode,omitzero" api:"required"`
	// Source IP or network
	IPAddress string `json:"ip_address" api:"required" format:"ipvanyaddress"`
	paramObj
}

func (r FileShareNewParamsBodyCreateStandardFileShareSerializerAccess) MarshalJSON() (data []byte, err error) {
	type shadow FileShareNewParamsBodyCreateStandardFileShareSerializerAccess
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareNewParamsBodyCreateStandardFileShareSerializerAccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FileShareNewParamsBodyCreateStandardFileShareSerializerAccess](
		"access_mode", "ro", "rw",
	)
}

// The properties Name, Protocol, Size are required.
type FileShareNewParamsBodyCreateDdnFileShareSerializer struct {
	// File share name
	Name string `json:"name" api:"required"`
	// File share size in GiB
	Size int64 `json:"size" api:"required"`
	// Configuration settings for the share
	ShareSettings FileShareNewParamsBodyCreateDdnFileShareSerializerShareSettings `json:"share_settings,omitzero"`
	// Key-value tags to associate with the resource. A tag is a key-value pair that
	// can be associated with a resource, enabling efficient filtering and grouping for
	// better organization and management. Both tag keys and values have a maximum
	// length of 255 characters. Tag keys and values cannot contain characters from
	// U+0080 to U+00FF or above U+FFFF. Some tags are read-only and cannot be modified
	// by the user. Tags are also integrated with cost reports, allowing cost data to
	// be filtered based on tag keys or values.
	Tags map[string]string `json:"tags,omitzero"`
	// DDN file share type
	//
	// Any of "ddn".
	TypeName string `json:"type_name,omitzero"`
	// Deprecated. Use `type_name` instead.
	//
	// Any of "ddn_share_type".
	//
	// Deprecated: deprecated
	VolumeType string `json:"volume_type,omitzero"`
	// File share protocol
	//
	// This field can be elided, and will marshal its zero value as "LUSTRE".
	Protocol constant.Lustre `json:"protocol" default:"LUSTRE"`
	paramObj
}

func (r FileShareNewParamsBodyCreateDdnFileShareSerializer) MarshalJSON() (data []byte, err error) {
	type shadow FileShareNewParamsBodyCreateDdnFileShareSerializer
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareNewParamsBodyCreateDdnFileShareSerializer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FileShareNewParamsBodyCreateDdnFileShareSerializer](
		"type_name", "ddn",
	)
	apijson.RegisterFieldValidator[FileShareNewParamsBodyCreateDdnFileShareSerializer](
		"volume_type", "ddn_share_type",
	)
}

// Configuration settings for the share
type FileShareNewParamsBodyCreateDdnFileShareSerializerShareSettings struct {
	// When set created file share will be owned by user with given GID
	Gid param.Opt[int64] `json:"gid,omitzero"`
	// When set created file share will be owned by group with given UID
	Uid param.Opt[int64] `json:"uid,omitzero"`
	paramObj
}

func (r FileShareNewParamsBodyCreateDdnFileShareSerializerShareSettings) MarshalJSON() (data []byte, err error) {
	type shadow FileShareNewParamsBodyCreateDdnFileShareSerializerShareSettings
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareNewParamsBodyCreateDdnFileShareSerializerShareSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Name, Protocol, Size are required.
type FileShareNewParamsBodyCreateVastFileShareSerializer struct {
	// File share name
	Name string `json:"name" api:"required"`
	// File share size in GiB
	Size int64 `json:"size" api:"required"`
	// Configuration settings for the share
	ShareSettings FileShareNewParamsBodyCreateVastFileShareSerializerShareSettings `json:"share_settings,omitzero"`
	// Key-value tags to associate with the resource. A tag is a key-value pair that
	// can be associated with a resource, enabling efficient filtering and grouping for
	// better organization and management. Both tag keys and values have a maximum
	// length of 255 characters. Tag keys and values cannot contain characters from
	// U+0080 to U+00FF or above U+FFFF. Some tags are read-only and cannot be modified
	// by the user. Tags are also integrated with cost reports, allowing cost data to
	// be filtered based on tag keys or values.
	Tags map[string]string `json:"tags,omitzero"`
	// Vast file share type
	//
	// Any of "vast".
	TypeName string `json:"type_name,omitzero"`
	// Deprecated. Use `type_name` instead.
	//
	// Any of "vast_share_type".
	//
	// Deprecated: deprecated
	VolumeType string `json:"volume_type,omitzero"`
	// File share protocol
	//
	// This field can be elided, and will marshal its zero value as "NFS".
	Protocol constant.Nfs `json:"protocol" default:"NFS"`
	paramObj
}

func (r FileShareNewParamsBodyCreateVastFileShareSerializer) MarshalJSON() (data []byte, err error) {
	type shadow FileShareNewParamsBodyCreateVastFileShareSerializer
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareNewParamsBodyCreateVastFileShareSerializer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FileShareNewParamsBodyCreateVastFileShareSerializer](
		"type_name", "vast",
	)
	apijson.RegisterFieldValidator[FileShareNewParamsBodyCreateVastFileShareSerializer](
		"volume_type", "vast_share_type",
	)
}

// Configuration settings for the share
type FileShareNewParamsBodyCreateVastFileShareSerializerShareSettings struct {
	// Enables or disables root squash for NFS clients.
	//
	//   - If `true`, root squash is enabled: the root user is mapped to nobody for all
	//     file and folder management operations on the export.
	//   - If `false`, root squash is disabled: the NFS client `root` user retains root
	//     privileges. Use this option if you trust the root user not to perform
	//     operations that will corrupt data.
	RootSquash param.Opt[bool] `json:"root_squash,omitzero"`
	// Enables or disables access to the hidden `.vast_trash` folder of the share.
	//
	//   - If `false`, the folder is not accessible.
	//   - If `true`, clients within the share's access range can move files and folders
	//     to `.vast_trash` for asynchronous deletion, which is much faster than deleting
	//     large directory trees in place.
	//
	// Requires `root_squash` to be disabled, because VAST ignores trash folder access
	// for hosts that are under root squash.
	TrashAccess param.Opt[bool] `json:"trash_access,omitzero"`
	// Determines which characters are allowed in file names. Choose between:
	//
	//   - Lowest Common Denominator (LCD), allows only characters allowed by all VAST
	//     Cluster-supported protocols
	//   - Native Protocol Limit (NPL), imposes no limitation beyond that of the client
	//     protocol.
	//
	// Any of "LCD", "NPL".
	AllowedCharacters string `json:"allowed_characters,omitzero"`
	// Affects the maximum limit of file path component name length. Choose between:
	//
	//   - Lowest Common Denominator (LCD), imposes the lowest common denominator file
	//     length limit of all VAST Cluster-supported protocols. With this option, the
	//     limitation on the length of a single component of the path is 255 characters
	//   - Native Protocol Limit (NPL), imposes no limitation beyond that of the client
	//     protocol.
	//
	// Any of "LCD", "NPL".
	PathLength string `json:"path_length,omitzero"`
	// Default user and group quotas. Use the update request to add quotas for
	// specified users and groups after they write to the file share.
	Quota FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuota `json:"quota,omitzero"`
	paramObj
}

func (r FileShareNewParamsBodyCreateVastFileShareSerializerShareSettings) MarshalJSON() (data []byte, err error) {
	type shadow FileShareNewParamsBodyCreateVastFileShareSerializerShareSettings
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareNewParamsBodyCreateVastFileShareSerializerShareSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FileShareNewParamsBodyCreateVastFileShareSerializerShareSettings](
		"allowed_characters", "LCD", "NPL",
	)
	apijson.RegisterFieldValidator[FileShareNewParamsBodyCreateVastFileShareSerializerShareSettings](
		"path_length", "LCD", "NPL",
	)
}

// Default user and group quotas. Use the update request to add quotas for
// specified users and groups after they write to the file share.
type FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuota struct {
	// Quota for each group without an override.
	DefaultGroupQuota FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuotaDefaultGroupQuota `json:"default_group_quota,omitzero"`
	// Quota for each user without an override.
	DefaultUserQuota FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuotaDefaultUserQuota `json:"default_user_quota,omitzero"`
	paramObj
}

func (r FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuota) MarshalJSON() (data []byte, err error) {
	type shadow FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuota
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuota) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Quota for each group without an override.
//
// The property HardLimit is required.
type FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuotaDefaultGroupQuota struct {
	// Maximum capacity in bytes. Write operations fail when the usage reaches this
	// limit. It must not be more than the file share size.
	HardLimit int64 `json:"hard_limit" api:"required"`
	// Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format. The
	// maximum is 365 days. You must also specify `soft_limit`.
	GracePeriod param.Opt[string] `json:"grace_period,omitzero"`
	// Capacity in bytes that starts the grace period. Write operations fail when the
	// grace period ends and the usage is still above this limit. It must not be more
	// than `hard_limit`.
	SoftLimit param.Opt[int64] `json:"soft_limit,omitzero"`
	paramObj
}

func (r FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuotaDefaultGroupQuota) MarshalJSON() (data []byte, err error) {
	type shadow FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuotaDefaultGroupQuota
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuotaDefaultGroupQuota) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Quota for each user without an override.
//
// The property HardLimit is required.
type FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuotaDefaultUserQuota struct {
	// Maximum capacity in bytes. Write operations fail when the usage reaches this
	// limit. It must not be more than the file share size.
	HardLimit int64 `json:"hard_limit" api:"required"`
	// Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format. The
	// maximum is 365 days. You must also specify `soft_limit`.
	GracePeriod param.Opt[string] `json:"grace_period,omitzero"`
	// Capacity in bytes that starts the grace period. Write operations fail when the
	// grace period ends and the usage is still above this limit. It must not be more
	// than `hard_limit`.
	SoftLimit param.Opt[int64] `json:"soft_limit,omitzero"`
	paramObj
}

func (r FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuotaDefaultUserQuota) MarshalJSON() (data []byte, err error) {
	type shadow FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuotaDefaultUserQuota
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareNewParamsBodyCreateVastFileShareSerializerShareSettingsQuotaDefaultUserQuota) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileShareUpdateParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`
	// Name
	Name param.Opt[string] `json:"name,omitzero"`
	// Configuration settings for the share
	ShareSettings FileShareUpdateParamsShareSettingsUnion `json:"share_settings,omitzero"`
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

func (r FileShareUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow FileShareUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type FileShareUpdateParamsShareSettingsUnion struct {
	OfDdnFileShareSettingsInputSerializer   *FileShareUpdateParamsShareSettingsDdnFileShareSettingsInputSerializer   `json:",omitzero,inline"`
	OfUpdateVastFileShareSettingsSerializer *FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializer `json:",omitzero,inline"`
	paramUnion
}

func (u FileShareUpdateParamsShareSettingsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfDdnFileShareSettingsInputSerializer, u.OfUpdateVastFileShareSettingsSerializer)
}
func (u *FileShareUpdateParamsShareSettingsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *FileShareUpdateParamsShareSettingsUnion) asAny() any {
	if !param.IsOmitted(u.OfDdnFileShareSettingsInputSerializer) {
		return u.OfDdnFileShareSettingsInputSerializer
	} else if !param.IsOmitted(u.OfUpdateVastFileShareSettingsSerializer) {
		return u.OfUpdateVastFileShareSettingsSerializer
	}
	return nil
}

type FileShareUpdateParamsShareSettingsDdnFileShareSettingsInputSerializer struct {
	// When set created file share will be owned by user with given GID
	Gid param.Opt[int64] `json:"gid,omitzero"`
	// When set created file share will be owned by group with given UID
	Uid param.Opt[int64] `json:"uid,omitzero"`
	paramObj
}

func (r FileShareUpdateParamsShareSettingsDdnFileShareSettingsInputSerializer) MarshalJSON() (data []byte, err error) {
	type shadow FileShareUpdateParamsShareSettingsDdnFileShareSettingsInputSerializer
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareUpdateParamsShareSettingsDdnFileShareSettingsInputSerializer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializer struct {
	// Enables or disables root squash for NFS clients.
	//
	//   - If `true`, root squash is enabled: the root user is mapped to nobody for all
	//     file and folder management operations on the export.
	//   - If `false`, root squash is disabled: the NFS client `root` user retains root
	//     privileges. Use this option if you trust the root user not to perform
	//     operations that will corrupt data.
	//
	// Omit this field to keep the current setting.
	RootSquash param.Opt[bool] `json:"root_squash,omitzero"`
	// Enables or disables access to the hidden `.vast_trash` folder of the share.
	//
	//   - If `false`, the folder is not accessible.
	//   - If `true`, clients within the share's access range can move files and folders
	//     to `.vast_trash` for asynchronous deletion, which is much faster than deleting
	//     large directory trees in place.
	//
	// Requires `root_squash` to be disabled, because VAST ignores trash folder access
	// for hosts that are under root squash.
	//
	// Omit this field to keep the current setting.
	TrashAccess param.Opt[bool] `json:"trash_access,omitzero"`
	// User and group quotas. Send an object to enable quotas and change the specified
	// fields. Send `null` to disable quotas. When you disable quotas, the system
	// removes the default quotas and all overrides. You cannot restore them.
	//
	// Omit this field to keep the current setting.
	Quota FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuota `json:"quota,omitzero"`
	// Determines which characters are allowed in file names. Choose between:
	//
	//   - Lowest Common Denominator (LCD), allows only characters allowed by all VAST
	//     Cluster-supported protocols
	//   - Native Protocol Limit (NPL), imposes no limitation beyond that of the client
	//     protocol.
	//
	// Omit this field to keep the current setting.
	//
	// Any of "LCD", "NPL".
	AllowedCharacters string `json:"allowed_characters,omitzero"`
	// Affects the maximum limit of file path component name length. Choose between:
	//
	//   - Lowest Common Denominator (LCD), imposes the lowest common denominator file
	//     length limit of all VAST Cluster-supported protocols. With this option, the
	//     limitation on the length of a single component of the path is 255 characters
	//   - Native Protocol Limit (NPL), imposes no limitation beyond that of the client
	//     protocol.
	//
	// Omit this field to keep the current setting.
	//
	// Any of "LCD", "NPL".
	PathLength string `json:"path_length,omitzero"`
	paramObj
}

func (r FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializer) MarshalJSON() (data []byte, err error) {
	type shadow FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializer
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializer](
		"allowed_characters", "LCD", "NPL",
	)
	apijson.RegisterFieldValidator[FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializer](
		"path_length", "LCD", "NPL",
	)
}

// User and group quotas. Send an object to enable quotas and change the specified
// fields. Send `null` to disable quotas. When you disable quotas, the system
// removes the default quotas and all overrides. You cannot restore them.
//
// Omit this field to keep the current setting.
type FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuota struct {
	// Quota for each group without an override. The specified fields change and the
	// other fields keep their current values. Set it to `null` to remove the default.
	DefaultGroupQuota FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaDefaultGroupQuota `json:"default_group_quota,omitzero"`
	// Quota for each user without an override. The specified fields change and the
	// other fields keep their current values. Set it to `null` to remove the default.
	DefaultUserQuota FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaDefaultUserQuota `json:"default_user_quota,omitzero"`
	// Quotas for specified users and groups. This list replaces all current overrides.
	// Send an empty list to remove all overrides.
	OverrideItems []FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaOverride `json:"overrides,omitzero"`
	paramObj
}

func (r FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuota) MarshalJSON() (data []byte, err error) {
	type shadow FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuota
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuota) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Quota for each group without an override. The specified fields change and the
// other fields keep their current values. Set it to `null` to remove the default.
type FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaDefaultGroupQuota struct {
	// Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format. The
	// maximum is 365 days. The quota must have a `soft_limit`. Set it to `null` to
	// remove the grace period.
	//
	// Omit this field to keep the current setting.
	GracePeriod param.Opt[string] `json:"grace_period,omitzero"`
	// Capacity in bytes that starts the grace period. Write operations fail when the
	// grace period ends and the usage is still above this limit. It must not be more
	// than `hard_limit`. Set it to `null` to remove the soft limit and the grace
	// period.
	//
	// Omit this field to keep the current setting.
	SoftLimit param.Opt[int64] `json:"soft_limit,omitzero"`
	// Maximum capacity in bytes. Write operations fail when the usage reaches this
	// limit. It must not be more than the file share size. It is necessary if the file
	// share does not have this quota yet.
	//
	// Omit this field to keep the current setting.
	HardLimit param.Opt[int64] `json:"hard_limit,omitzero"`
	paramObj
}

func (r FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaDefaultGroupQuota) MarshalJSON() (data []byte, err error) {
	type shadow FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaDefaultGroupQuota
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaDefaultGroupQuota) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Quota for each user without an override. The specified fields change and the
// other fields keep their current values. Set it to `null` to remove the default.
type FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaDefaultUserQuota struct {
	// Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format. The
	// maximum is 365 days. The quota must have a `soft_limit`. Set it to `null` to
	// remove the grace period.
	//
	// Omit this field to keep the current setting.
	GracePeriod param.Opt[string] `json:"grace_period,omitzero"`
	// Capacity in bytes that starts the grace period. Write operations fail when the
	// grace period ends and the usage is still above this limit. It must not be more
	// than `hard_limit`. Set it to `null` to remove the soft limit and the grace
	// period.
	//
	// Omit this field to keep the current setting.
	SoftLimit param.Opt[int64] `json:"soft_limit,omitzero"`
	// Maximum capacity in bytes. Write operations fail when the usage reaches this
	// limit. It must not be more than the file share size. It is necessary if the file
	// share does not have this quota yet.
	//
	// Omit this field to keep the current setting.
	HardLimit param.Opt[int64] `json:"hard_limit,omitzero"`
	paramObj
}

func (r FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaDefaultUserQuota) MarshalJSON() (data []byte, err error) {
	type shadow FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaDefaultUserQuota
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaDefaultUserQuota) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties HardLimit, Identifier, IdentifierType are required.
type FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaOverride struct {
	// Maximum capacity in bytes. Write operations fail when the usage reaches this
	// limit. It must not be more than the file share size.
	HardLimit int64 `json:"hard_limit" api:"required"`
	// Numeric user ID or group ID. Before you set a quota for a user or group, it must
	// write a file to the file share. If it did not write a file, the update task
	// fails.
	Identifier int64 `json:"identifier" api:"required"`
	// Type of `identifier`. Use `uid` for a user and `gid` for a group.
	//
	// Any of "gid", "uid".
	IdentifierType string `json:"identifier_type,omitzero" api:"required"`
	// Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format. The
	// maximum is 365 days. You must also specify `soft_limit`.
	GracePeriod param.Opt[string] `json:"grace_period,omitzero"`
	// Capacity in bytes that starts the grace period. Write operations fail when the
	// grace period ends and the usage is still above this limit. It must not be more
	// than `hard_limit`.
	SoftLimit param.Opt[int64] `json:"soft_limit,omitzero"`
	paramObj
}

func (r FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaOverride) MarshalJSON() (data []byte, err error) {
	type shadow FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaOverride
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaOverride) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FileShareUpdateParamsShareSettingsUpdateVastFileShareSettingsSerializerQuotaOverride](
		"identifier_type", "gid", "uid",
	)
}

type FileShareListParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`
	// Optional. Limit the number of returned items
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// File share name. Uses partial match.
	Name param.Opt[string] `query:"name,omitzero" json:"-"`
	// Optional. Offset value is used to exclude the first set of records from the
	// result
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	// File share type name
	//
	// Any of "ddn", "standard", "vast".
	TypeName FileShareListParamsTypeName `query:"type_name,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FileShareListParams]'s query parameters as `url.Values`.
func (r FileShareListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// File share type name
type FileShareListParamsTypeName string

const (
	FileShareListParamsTypeNameDdn      FileShareListParamsTypeName = "ddn"
	FileShareListParamsTypeNameStandard FileShareListParamsTypeName = "standard"
	FileShareListParamsTypeNameVast     FileShareListParamsTypeName = "vast"
)

type FileShareDeleteParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`
	paramObj
}

type FileShareGetParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`
	paramObj
}

type FileShareResizeParams struct {
	// Project ID
	ProjectID param.Opt[int64] `path:"project_id,omitzero" api:"required" json:"-"`
	// Region ID
	RegionID param.Opt[int64] `path:"region_id,omitzero" api:"required" json:"-"`
	// File Share new size in GiB.
	Size int64 `json:"size" api:"required"`
	paramObj
}

func (r FileShareResizeParams) MarshalJSON() (data []byte, err error) {
	type shadow FileShareResizeParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileShareResizeParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
