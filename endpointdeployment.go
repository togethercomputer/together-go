// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package together

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/togethercomputer/together-go/internal/apijson"
	"github.com/togethercomputer/together-go/internal/apiquery"
	"github.com/togethercomputer/together-go/internal/requestconfig"
	"github.com/togethercomputer/together-go/option"
	"github.com/togethercomputer/together-go/packages/pagination"
	"github.com/togethercomputer/together-go/packages/param"
	"github.com/togethercomputer/together-go/packages/respjson"
)

// EndpointDeploymentService contains methods and other services that help with
// interacting with the together API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEndpointDeploymentService] method instead.
type EndpointDeploymentService struct {
	Options []option.RequestOption
}

// NewEndpointDeploymentService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewEndpointDeploymentService(opts ...option.RequestOption) (r EndpointDeploymentService) {
	r = EndpointDeploymentService{}
	r.Options = opts
	return
}

// Creates a model deployment under an endpoint. The deployment provisions
// asynchronously; monitor its status before routing live traffic to it.
func (r *EndpointDeploymentService) New(ctx context.Context, endpointID string, params EndpointDeploymentNewParams, opts ...option.RequestOption) (res *EndpointDeployment, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.ProjectID, precfg.ProjectID)
	if params.ProjectID.Value == "" {
		err = errors.New("missing required projectId parameter")
		return nil, err
	}
	if endpointID == "" {
		err = errors.New("missing required endpointId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/projects/%s/endpoints/%s/deployments", url.PathEscape(params.ProjectID.Value), url.PathEscape(endpointID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Retrieves a deployment's desired configuration, placement, runtime information,
// and current provisioning status.
func (r *EndpointDeploymentService) Get(ctx context.Context, id string, query EndpointDeploymentGetParams, opts ...option.RequestOption) (res *EndpointDeployment, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&query.ProjectID, precfg.ProjectID)
	if query.ProjectID.Value == "" {
		err = errors.New("missing required projectId parameter")
		return nil, err
	}
	if query.EndpointID == "" {
		err = errors.New("missing required endpointId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/projects/%s/endpoints/%s/deployments/%s", url.PathEscape(query.ProjectID.Value), url.PathEscape(query.EndpointID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates mutable deployment fields such as its model, configuration, autoscaling
// bounds, or LoRA support. Changes that affect serving may trigger asynchronous
// reprovisioning.
func (r *EndpointDeploymentService) Update(ctx context.Context, id string, params EndpointDeploymentUpdateParams, opts ...option.RequestOption) (res *EndpointDeployment, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.ProjectID, precfg.ProjectID)
	if params.ProjectID.Value == "" {
		err = errors.New("missing required projectId parameter")
		return nil, err
	}
	if params.EndpointID == "" {
		err = errors.New("missing required endpointId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/projects/%s/endpoints/%s/deployments/%s", url.PathEscape(params.ProjectID.Value), url.PathEscape(params.EndpointID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Lists the deployments attached to an endpoint, including their model,
// configuration, scaling settings, placement, and current status.
func (r *EndpointDeploymentService) List(ctx context.Context, endpointID string, params EndpointDeploymentListParams, opts ...option.RequestOption) (res *pagination.CursorPagination[EndpointDeployment], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.ProjectID, precfg.ProjectID)
	if params.ProjectID.Value == "" {
		err = errors.New("missing required projectId parameter")
		return nil, err
	}
	if endpointID == "" {
		err = errors.New("missing required endpointId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/projects/%s/endpoints/%s/deployments", url.PathEscape(params.ProjectID.Value), url.PathEscape(endpointID))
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

// Lists the deployments attached to an endpoint, including their model,
// configuration, scaling settings, placement, and current status.
func (r *EndpointDeploymentService) ListAutoPaging(ctx context.Context, endpointID string, params EndpointDeploymentListParams, opts ...option.RequestOption) *pagination.CursorPaginationAutoPager[EndpointDeployment] {
	return pagination.NewCursorPaginationAutoPager(r.List(ctx, endpointID, params, opts...))
}

// Permanently deletes a deployment from its endpoint. Remove the deployment from
// live traffic first; use `etag` to reject the request if it changed after it was
// read.
func (r *EndpointDeploymentService) Delete(ctx context.Context, id string, params EndpointDeploymentDeleteParams, opts ...option.RequestOption) (res *EndpointDeploymentDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.ProjectID, precfg.ProjectID)
	if params.ProjectID.Value == "" {
		err = errors.New("missing required projectId parameter")
		return nil, err
	}
	if params.EndpointID == "" {
		err = errors.New("missing required endpointId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/projects/%s/endpoints/%s/deployments/%s", url.PathEscape(params.ProjectID.Value), url.PathEscape(params.EndpointID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, params, &res, opts...)
	return res, err
}

// Empty response returned after a successful delete operation.
type EndpointDeploymentDeleteResponse struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EndpointDeploymentDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *EndpointDeploymentDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EndpointDeploymentNewParams struct {
	// ID of the project that owns the endpoint.
	//
	// Use [option.WithProjectID] on the client to set a global default for this field.
	ProjectID param.Opt[string] `path:"projectId,omitzero" api:"required" json:"-"`
	// Autoscaling configuration for a deployment.
	Autoscaling DeploymentAutoscalingParam `json:"autoscaling,omitzero" api:"required"`
	// Name for the deployment within its endpoint. Returned as a fully-qualified
	// endpoint string.
	Name string `json:"name" api:"required"`
	// When true, validates the request without creating or provisioning a deployment.
	ValidateOnly param.Opt[bool] `query:"validateOnly,omitzero" json:"-"`
	// Immutable config revision in the form
	// `projects/{projectId}/configs/{configRevisionId}`. The config must be compatible
	// with the model.
	Config param.Opt[string] `json:"config,omitzero"`
	// Deprecated. Use `config`. Config revision identifier to deploy, accepted when
	// `config` is unset.
	ConfigID param.Opt[string] `json:"configId,omitzero"`
	// Inactive timeout in minutes. Use 0 or omit to disable automatic stopping;
	// otherwise accepted values are 30 through 1440.
	InactiveTimeout param.Opt[int64] `json:"inactiveTimeout,omitzero"`
	// Maximum number of inference requests that may be in flight to a single replica.
	// If omitted, the platform uses one less than the config's per-replica concurrency
	// limit to reserve a health-check slot. Values above that maximum are reduced on
	// create; 0 means unlimited when the config limit is 1 or less.
	MaxConcurrentRequestsPerReplica param.Opt[string] `json:"maxConcurrentRequestsPerReplica,omitzero"`
	// Model resource name in the form
	// `projects/{projectId}/models/{modelId}[/revisions/{revisionId}]`. Omit the
	// revision segment to pin the latest revision at creation time.
	Model param.Opt[string] `json:"model,omitzero"`
	// Deprecated. Use `model`. Model identifier to serve, accepted when `model` is
	// unset.
	ModelID param.Opt[string] `json:"modelId,omitzero"`
	// Deprecated. Use `model` with a /revisions/{revisionId} segment. If omitted, the
	// latest revision is resolved at creation.
	ModelRevisionID param.Opt[string] `json:"modelRevisionId,omitzero"`
	// Placement controls where a deployment is scheduled.
	Placement EndpointDeploymentNewParamsPlacementUnion `json:"placement,omitzero"`
	paramObj
}

func (r EndpointDeploymentNewParams) MarshalJSON() (data []byte, err error) {
	type shadow EndpointDeploymentNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EndpointDeploymentNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [EndpointDeploymentNewParams]'s query parameters as
// `url.Values`.
func (r EndpointDeploymentNewParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type EndpointDeploymentNewParamsPlacementUnion struct {
	OfInline  *EndpointDeploymentNewParamsPlacementInline  `json:",omitzero,inline"`
	OfProfile *EndpointDeploymentNewParamsPlacementProfile `json:",omitzero,inline"`
	paramUnion
}

func (u EndpointDeploymentNewParamsPlacementUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInline, u.OfProfile)
}
func (u *EndpointDeploymentNewParamsPlacementUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *EndpointDeploymentNewParamsPlacementUnion) asAny() any {
	if !param.IsOmitted(u.OfInline) {
		return u.OfInline
	} else if !param.IsOmitted(u.OfProfile) {
		return u.OfProfile
	}
	return nil
}

// The property Inline is required.
type EndpointDeploymentNewParamsPlacementInline struct {
	// Inline placement parameters expanded into scheduling rules by the server.
	Inline DeploymentPlacementConfigParam `json:"inline,omitzero" api:"required"`
	paramObj
}

func (r EndpointDeploymentNewParamsPlacementInline) MarshalJSON() (data []byte, err error) {
	type shadow EndpointDeploymentNewParamsPlacementInline
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EndpointDeploymentNewParamsPlacementInline) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Profile is required.
type EndpointDeploymentNewParamsPlacementProfile struct {
	// UID of a saved placement profile.
	Profile string `json:"profile" api:"required"`
	paramObj
}

func (r EndpointDeploymentNewParamsPlacementProfile) MarshalJSON() (data []byte, err error) {
	type shadow EndpointDeploymentNewParamsPlacementProfile
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EndpointDeploymentNewParamsPlacementProfile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EndpointDeploymentGetParams struct {
	// Project identifier.
	//
	// Use [option.WithProjectID] on the client to set a global default for this field.
	ProjectID param.Opt[string] `path:"projectId,omitzero" api:"required" json:"-"`
	// Endpoint identifier.
	EndpointID string `path:"endpointId" api:"required" json:"-"`
	paramObj
}

type EndpointDeploymentUpdateParams struct {
	// Project identifier.
	//
	// Use [option.WithProjectID] on the client to set a global default for this field.
	ProjectID param.Opt[string] `path:"projectId,omitzero" api:"required" json:"-"`
	// Endpoint identifier.
	EndpointID string `path:"endpointId" api:"required" json:"-"`
	// Fields to update. If not set, the fields populated on `deployment` are updated.
	UpdateMask param.Opt[string] `query:"updateMask,omitzero" json:"-"`
	// Current deployment version. The update is rejected if this value no longer
	// matches.
	Etag param.Opt[string] `json:"etag,omitzero"`
	// Updated inactive timeout in minutes. Use 0 to disable automatic stopping;
	// otherwise accepted values are 30 through 1440.
	InactiveTimeout param.Opt[int64] `json:"inactiveTimeout,omitzero"`
	// Updated maximum number of inference requests that may be in flight to a single
	// replica. Values above the deployment config's per-replica concurrency limit
	// minus one are reduced on update; 0 means unlimited when the config limit is 1 or
	// less. Changes take effect without restarting replicas.
	MaxConcurrentRequestsPerReplica param.Opt[string] `json:"maxConcurrentRequestsPerReplica,omitzero"`
	// Updated endpoint string.
	Name param.Opt[string] `json:"name,omitzero"`
	// Autoscaling configuration for a deployment.
	Autoscaling DeploymentAutoscalingParam `json:"autoscaling,omitzero"`
	paramObj
}

func (r EndpointDeploymentUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow EndpointDeploymentUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EndpointDeploymentUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [EndpointDeploymentUpdateParams]'s query parameters as
// `url.Values`.
func (r EndpointDeploymentUpdateParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type EndpointDeploymentListParams struct {
	// ID of the project that owns the endpoint.
	//
	// Use [option.WithProjectID] on the client to set a global default for this field.
	ProjectID param.Opt[string] `path:"projectId,omitzero" api:"required" json:"-"`
	// Cursor from a previous deployment list response.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Filter expression using `name`, `state`, `model`, `created_at`, or `updated_at`
	// with comparison operators and AND/OR/NOT; `state` takes a DeploymentState enum
	// name and `model` takes a model resource name. `name` supports substring matching
	// with `:` and prefix/suffix wildcards with `*`, and accepts a bare deployment
	// name or `<project_slug>/<endpoint_name>/<deployment_name>`.
	Filter param.Opt[string] `query:"filter,omitzero" json:"-"`
	// Maximum number of deployments to return. Max 500, defaults to 50.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Sort field for the results. Supports `created_at` or `updated_at`, optionally
	// followed by `asc` or `desc`.
	OrderBy param.Opt[string] `query:"orderBy,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [EndpointDeploymentListParams]'s query parameters as
// `url.Values`.
func (r EndpointDeploymentListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type EndpointDeploymentDeleteParams struct {
	// Project identifier.
	//
	// Use [option.WithProjectID] on the client to set a global default for this field.
	ProjectID param.Opt[string] `path:"projectId,omitzero" api:"required" json:"-"`
	// Endpoint identifier.
	EndpointID string `path:"endpointId" api:"required" json:"-"`
	// Etag for optimistic concurrency. If set, the delete is rejected if the current
	// etag does not match.
	Etag param.Opt[string] `query:"etag,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [EndpointDeploymentDeleteParams]'s query parameters as
// `url.Values`.
func (r EndpointDeploymentDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
