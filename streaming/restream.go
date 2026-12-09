// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package streaming

import (
	"context"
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
)

// RestreamService contains methods and other services that help with interacting
// with the gcore API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRestreamService] method instead.
type RestreamService struct {
	Options []option.RequestOption
}

// NewRestreamService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewRestreamService(opts ...option.RequestOption) (r RestreamService) {
	r = RestreamService{}
	r.Options = opts
	return
}

// Creates a new restream for a specified live stream.
//
// Specify the target platform's URI (RTMP, RTMPS, or SRT) and the ID of the source
// stream.
//
// Restreaming allows you to broadcast a single live stream to multiple platforms
// or servers simultaneously (e.g., Facebook, YouTube, or a custom media server).
//
// **How it works:**
//
//  1. Get credentials (stream URL/key or SRT URL) from the target platform.
//  2. Create a restream in the Gcore system by specifying the target URI and the
//     source live stream.
//  3. Start your live stream; it will be automatically pushed to the target
//     destination.
//
// ```text
//
//	+-----------------------+
//
// RTMP/RTMPS      |                       | -------->  Facebook (RTMP)
//
//	or  ------> |    Gcore Streaming    | -------->  YouTube (RTMPS)
//
// SRT             |                       | -------->  Media server (SRT)
//
//	+-----------------------+ -------->  Other RTMP/SRT targets
//
// ```
//
// **Supported combinations:** RTMP → RTMP, RTMPS → RTMPS, RTMP → SRT, SRT → SRT,
// SRT → RTMP. For SRT targets, only `mode=caller` is supported (Gcore initiates a
// PUSH connection).
//
// Source stream parameters (bitrate, codecs, resolution) are sent "as is". Ensure
// they match the destination requirements.
//
// For **SRT restreams**, specify `&latency=N` explicitly in the SRT target URL
// instead of relying on a default value. It helps size the recovery buffer for
// round-trip time, jitter, and packet loss on the route to the target site.
// Selecting the right latency is crucial for delivering a smooth live stream. It
// depends on the geographic distance and network conditions between Gcore and your
// target platform, especially if they located on different continents.
//
// ```text
// | Network Conditions      | Recommended Latency |
// |-------------------------|---------------------|
// | Cross-region            | 1-2 seconds         |
// | Public internet         | 2-5 seconds         |
// ```
//
// Your target SRT server can accept latency format in seconds, milliseconds, or
// microseconds. Find out what format your target SRT server accepts in its
// documentation.
//
// Learn more about SRT latency in product documentation.
func (r *RestreamService) New(ctx context.Context, body RestreamNewParams, opts ...option.RequestOption) (res *Restream, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "streaming/restreams"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Updates restream settings, such as the target URI or active status
func (r *RestreamService) Update(ctx context.Context, restreamID int64, body RestreamUpdateParams, opts ...option.RequestOption) (res *Restream, err error) {
	opts = slices.Concat(r.Options, opts)
	path := fmt.Sprintf("streaming/restreams/%v", restreamID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Returns a list of all restreams created in your account
func (r *RestreamService) List(ctx context.Context, query RestreamListParams, opts ...option.RequestOption) (res *pagination.PageStreaming[Restream], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "streaming/restreams"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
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

// Returns a list of all restreams created in your account
func (r *RestreamService) ListAutoPaging(ctx context.Context, query RestreamListParams, opts ...option.RequestOption) *pagination.PageStreamingAutoPager[Restream] {
	return pagination.NewPageStreamingAutoPager(r.List(ctx, query, opts...))
}

// Deletes a restream and stops the broadcast to the target destination
func (r *RestreamService) Delete(ctx context.Context, restreamID int64, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := fmt.Sprintf("streaming/restreams/%v", restreamID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Returns configuration and status details for a specific restream
func (r *RestreamService) Get(ctx context.Context, restreamID int64, opts ...option.RequestOption) (res *Restream, err error) {
	opts = slices.Concat(r.Options, opts)
	path := fmt.Sprintf("streaming/restreams/%v", restreamID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type Restream struct {
	// Restream ID
	ID int64 `json:"id"`
	// Enables/Disables restream. Has two possible values:
	//
	// - **true** — restream is enabled and can be started
	// - **false** — restream is disabled.
	//
	// Default is true.
	// Only active restreams count toward the restreams limit of your account. Creating
	// or enabling an active restream over the limit returns HTTP 422 with
	// `restreams_limit_exceeded`. Restreams with `active=false` are never counted.
	Active bool `json:"active"`
	// Client ID
	ClientID int64 `json:"client_id"`
	// Custom field where you can specify user ID in your system
	ClientUserID int64 `json:"client_user_id"`
	// Indicates that the stream is being published. Has two possible values:
	//
	// - **true** — stream is being published
	// - **false** — stream isn't published
	Live bool `json:"live"`
	// Restream name
	Name string `json:"name"`
	// Removes the source audio track from the restream. Has two possible values:
	//
	// - false – the source audio track is forwarded to the target as is (default)
	// - true – the audio track is removed or replaced, depending on `no_audio_mode`
	//
	// Useful to avoid copyright claims on platforms like YouTube when the source
	// stream contains licensed music or other copyrighted audio.
	//
	// Only strict boolean values (`true`/`false`) are accepted; any other value
	// returns a 422 error.
	NoAudio bool `json:"no_audio"`
	// Defines how the audio track is handled when `no_audio` is `true`. Ignored when
	// `no_audio` is `false`.
	//
	// Types:
	//
	//   - "drop" – removes the audio track entirely.
	//   - "silence" – replaces the audio track with a silent track instead of removing
	//     it.
	//
	// > **Note:** YouTube rejects incoming streams with no audio track at all. Use
	// > `no_audio_mode=silence` when restreaming to YouTube.
	//
	// Any of "drop", "silence".
	NoAudioMode RestreamNoAudioMode `json:"no_audio_mode"`
	// ID of the playlist used as source for the restream, if applicable
	PlaylistID int64 `json:"playlist_id" api:"nullable"`
	// ID of the specific transcoded quality used as source for the restream, if
	// applicable
	QualityID int64 `json:"quality_id" api:"nullable"`
	// Selects which version of the stream is used as the source for the restream.
	//
	// Types:
	//
	//   - "original" – uses the original ingested stream without any modifications
	//     (default).
	//   - "transcoded" – uses the transcoded output, including overlays. Use it when you
	//     want to restream the stream with enabled overlays.
	//
	// > **Note:** For `transcoded`, the highest quality available in the stream's
	// > quality ladder is used. For example, if the ladder is 480p/720p/1080p, 1080p
	// > is used; if the ladder goes up to 4K, 4K is used.
	//
	// Any of "original", "transcoded".
	Source RestreamSource `json:"source"`
	// ID of the stream to restream
	StreamID int64 `json:"stream_id"`
	// A URL to push the stream to. Supported protocols: rtmp, rtmps, srt. For SRT
	// target URLs, only `mode=caller` is supported.
	Uri string `json:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Active       respjson.Field
		ClientID     respjson.Field
		ClientUserID respjson.Field
		Live         respjson.Field
		Name         respjson.Field
		NoAudio      respjson.Field
		NoAudioMode  respjson.Field
		PlaylistID   respjson.Field
		QualityID    respjson.Field
		Source       respjson.Field
		StreamID     respjson.Field
		Uri          respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Restream) RawJSON() string { return r.JSON.raw }
func (r *Restream) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Defines how the audio track is handled when `no_audio` is `true`. Ignored when
// `no_audio` is `false`.
//
// Types:
//
//   - "drop" – removes the audio track entirely.
//   - "silence" – replaces the audio track with a silent track instead of removing
//     it.
//
// > **Note:** YouTube rejects incoming streams with no audio track at all. Use
// > `no_audio_mode=silence` when restreaming to YouTube.
type RestreamNoAudioMode string

const (
	RestreamNoAudioModeDrop    RestreamNoAudioMode = "drop"
	RestreamNoAudioModeSilence RestreamNoAudioMode = "silence"
)

// Selects which version of the stream is used as the source for the restream.
//
// Types:
//
//   - "original" – uses the original ingested stream without any modifications
//     (default).
//   - "transcoded" – uses the transcoded output, including overlays. Use it when you
//     want to restream the stream with enabled overlays.
//
// > **Note:** For `transcoded`, the highest quality available in the stream's
// > quality ladder is used. For example, if the ladder is 480p/720p/1080p, 1080p
// > is used; if the ladder goes up to 4K, 4K is used.
type RestreamSource string

const (
	RestreamSourceOriginal   RestreamSource = "original"
	RestreamSourceTranscoded RestreamSource = "transcoded"
)

type RestreamNewParams struct {
	Restream RestreamNewParamsRestream `json:"restream,omitzero"`
	paramObj
}

func (r RestreamNewParams) MarshalJSON() (data []byte, err error) {
	type shadow RestreamNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RestreamNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RestreamNewParamsRestream struct {
	// Enables/Disables restream. Has two possible values:
	//
	// - **true** — restream is enabled and can be started
	// - **false** — restream is disabled.
	//
	// Default is true.
	// Only active restreams count toward the restreams limit of your account. Creating
	// or enabling an active restream over the limit returns HTTP 422 with
	// `restreams_limit_exceeded`. Restreams with `active=false` are never counted.
	Active param.Opt[bool] `json:"active,omitzero"`
	// Custom field where you can specify user ID in your system
	ClientUserID param.Opt[int64] `json:"client_user_id,omitzero"`
	// Indicates that the stream is being published. Has two possible values:
	//
	// - **true** — stream is being published
	// - **false** — stream isn't published
	Live param.Opt[bool] `json:"live,omitzero"`
	// Restream name
	Name param.Opt[string] `json:"name,omitzero"`
	// Removes the source audio track from the restream. Has two possible values:
	//
	// - false – the source audio track is forwarded to the target as is (default)
	// - true – the audio track is removed or replaced, depending on `no_audio_mode`
	//
	// Useful to avoid copyright claims on platforms like YouTube when the source
	// stream contains licensed music or other copyrighted audio.
	//
	// Only strict boolean values (`true`/`false`) are accepted; any other value
	// returns a 422 error.
	NoAudio param.Opt[bool] `json:"no_audio,omitzero"`
	// ID of the stream to restream
	StreamID param.Opt[int64] `json:"stream_id,omitzero"`
	// A URL to push the stream to. Supported protocols: rtmp, rtmps, srt. For SRT
	// target URLs, only `mode=caller` is supported.
	Uri param.Opt[string] `json:"uri,omitzero"`
	// Defines how the audio track is handled when `no_audio` is `true`. Ignored when
	// `no_audio` is `false`.
	//
	// Types:
	//
	//   - "drop" – removes the audio track entirely.
	//   - "silence" – replaces the audio track with a silent track instead of removing
	//     it.
	//
	// > **Note:** YouTube rejects incoming streams with no audio track at all. Use
	// > `no_audio_mode=silence` when restreaming to YouTube.
	//
	// Any of "drop", "silence".
	NoAudioMode string `json:"no_audio_mode,omitzero"`
	// Selects which version of the stream is used as the source for the restream.
	//
	// Types:
	//
	//   - "original" – uses the original ingested stream without any modifications
	//     (default).
	//   - "transcoded" – uses the transcoded output, including overlays. Use it when you
	//     want to restream the stream with enabled overlays.
	//
	// > **Note:** For `transcoded`, the highest quality available in the stream's
	// > quality ladder is used. For example, if the ladder is 480p/720p/1080p, 1080p
	// > is used; if the ladder goes up to 4K, 4K is used.
	//
	// Any of "original", "transcoded".
	Source string `json:"source,omitzero"`
	paramObj
}

func (r RestreamNewParamsRestream) MarshalJSON() (data []byte, err error) {
	type shadow RestreamNewParamsRestream
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RestreamNewParamsRestream) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RestreamNewParamsRestream](
		"no_audio_mode", "drop", "silence",
	)
	apijson.RegisterFieldValidator[RestreamNewParamsRestream](
		"source", "original", "transcoded",
	)
}

type RestreamUpdateParams struct {
	Restream RestreamUpdateParamsRestream `json:"restream,omitzero"`
	paramObj
}

func (r RestreamUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow RestreamUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RestreamUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RestreamUpdateParamsRestream struct {
	// Enables/Disables restream. Has two possible values:
	//
	// - **true** — restream is enabled and can be started
	// - **false** — restream is disabled.
	//
	// Default is true.
	// Only active restreams count toward the restreams limit of your account. Creating
	// or enabling an active restream over the limit returns HTTP 422 with
	// `restreams_limit_exceeded`. Restreams with `active=false` are never counted.
	Active param.Opt[bool] `json:"active,omitzero"`
	// Custom field where you can specify user ID in your system
	ClientUserID param.Opt[int64] `json:"client_user_id,omitzero"`
	// Indicates that the stream is being published. Has two possible values:
	//
	// - **true** — stream is being published
	// - **false** — stream isn't published
	Live param.Opt[bool] `json:"live,omitzero"`
	// Restream name
	Name param.Opt[string] `json:"name,omitzero"`
	// Removes the source audio track from the restream. Has two possible values:
	//
	// - false – the source audio track is forwarded to the target as is (default)
	// - true – the audio track is removed or replaced, depending on `no_audio_mode`
	//
	// Useful to avoid copyright claims on platforms like YouTube when the source
	// stream contains licensed music or other copyrighted audio.
	//
	// Only strict boolean values (`true`/`false`) are accepted; any other value
	// returns a 422 error.
	NoAudio param.Opt[bool] `json:"no_audio,omitzero"`
	// ID of the stream to restream
	StreamID param.Opt[int64] `json:"stream_id,omitzero"`
	// A URL to push the stream to. Supported protocols: rtmp, rtmps, srt. For SRT
	// target URLs, only `mode=caller` is supported.
	Uri param.Opt[string] `json:"uri,omitzero"`
	// Defines how the audio track is handled when `no_audio` is `true`. Ignored when
	// `no_audio` is `false`.
	//
	// Types:
	//
	//   - "drop" – removes the audio track entirely.
	//   - "silence" – replaces the audio track with a silent track instead of removing
	//     it.
	//
	// > **Note:** YouTube rejects incoming streams with no audio track at all. Use
	// > `no_audio_mode=silence` when restreaming to YouTube.
	//
	// Any of "drop", "silence".
	NoAudioMode string `json:"no_audio_mode,omitzero"`
	// Selects which version of the stream is used as the source for the restream.
	//
	// Types:
	//
	//   - "original" – uses the original ingested stream without any modifications
	//     (default).
	//   - "transcoded" – uses the transcoded output, including overlays. Use it when you
	//     want to restream the stream with enabled overlays.
	//
	// > **Note:** For `transcoded`, the highest quality available in the stream's
	// > quality ladder is used. For example, if the ladder is 480p/720p/1080p, 1080p
	// > is used; if the ladder goes up to 4K, 4K is used.
	//
	// Any of "original", "transcoded".
	Source string `json:"source,omitzero"`
	paramObj
}

func (r RestreamUpdateParamsRestream) MarshalJSON() (data []byte, err error) {
	type shadow RestreamUpdateParamsRestream
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RestreamUpdateParamsRestream) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RestreamUpdateParamsRestream](
		"no_audio_mode", "drop", "silence",
	)
	apijson.RegisterFieldValidator[RestreamUpdateParamsRestream](
		"source", "original", "transcoded",
	)
}

type RestreamListParams struct {
	// Use it to list the paginated content
	Page param.Opt[int64] `query:"page,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [RestreamListParams]'s query parameters as `url.Values`.
func (r RestreamListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
