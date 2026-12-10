// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package together

import (
	"encoding/json"
	"time"

	"github.com/togethercomputer/together-go/internal/apijson"
	"github.com/togethercomputer/together-go/option"
	"github.com/togethercomputer/together-go/packages/respjson"
	"github.com/togethercomputer/together-go/shared/constant"
)

// OrganizationUsageService contains methods and other services that help with
// interacting with the together API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationUsageService] method instead.
type OrganizationUsageService struct {
	Options []option.RequestOption
	Costs   OrganizationUsageCostService
}

// NewOrganizationUsageService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewOrganizationUsageService(opts ...option.RequestOption) (r OrganizationUsageService) {
	r = OrganizationUsageService{}
	r.Options = opts
	r.Costs = NewOrganizationUsageCostService(opts...)
	return
}

// BillingUsageLineItemUnion contains all possible properties and values from
// [UsageBillingLineItem], [FixedBillingLineItem].
//
// Use the [BillingUsageLineItemUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BillingUsageLineItemUnion struct {
	Attributes        string `json:"attributes"`
	Cost              string `json:"cost"`
	PricingDimensions string `json:"pricing_dimensions"`
	ProductName       string `json:"product_name"`
	// This field is from variant [UsageBillingLineItem].
	Quantity string `json:"quantity"`
	// Any of "usage", "fixed".
	Type string `json:"type"`
	// This field is from variant [UsageBillingLineItem].
	UnitPrice string `json:"unit_price"`
	// This field is a union of [UsageBillingLineItemAppliedCredit],
	// [FixedBillingLineItemAppliedCredit]
	AppliedCredit BillingUsageLineItemUnionAppliedCredit `json:"applied_credit"`
	// This field is from variant [FixedBillingLineItem].
	Prorated bool `json:"prorated"`
	JSON     struct {
		Attributes        respjson.Field
		Cost              respjson.Field
		PricingDimensions respjson.Field
		ProductName       respjson.Field
		Quantity          respjson.Field
		Type              respjson.Field
		UnitPrice         respjson.Field
		AppliedCredit     respjson.Field
		Prorated          respjson.Field
		raw               string
	} `json:"-"`
}

// anyBillingUsageLineItem is implemented by each variant of
// [BillingUsageLineItemUnion] to add type safety for the return type of
// [BillingUsageLineItemUnion.AsAny]
type anyBillingUsageLineItem interface {
	implBillingUsageLineItemUnion()
}

func (UsageBillingLineItem) implBillingUsageLineItemUnion() {}
func (FixedBillingLineItem) implBillingUsageLineItemUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BillingUsageLineItemUnion.AsAny().(type) {
//	case together.UsageBillingLineItem:
//	case together.FixedBillingLineItem:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BillingUsageLineItemUnion) AsAny() anyBillingUsageLineItem {
	switch u.Type {
	case "usage":
		return u.AsUsage()
	case "fixed":
		return u.AsFixed()
	}
	return nil
}

func (u BillingUsageLineItemUnion) AsUsage() (v UsageBillingLineItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BillingUsageLineItemUnion) AsFixed() (v FixedBillingLineItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BillingUsageLineItemUnion) RawJSON() string { return u.JSON.raw }

func (r *BillingUsageLineItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BillingUsageLineItemUnionAppliedCredit is an implicit subunion of
// [BillingUsageLineItemUnion]. BillingUsageLineItemUnionAppliedCredit provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BillingUsageLineItemUnion].
type BillingUsageLineItemUnionAppliedCredit struct {
	Type string `json:"type"`
	JSON struct {
		Type respjson.Field
		raw  string
	} `json:"-"`
}

func (r *BillingUsageLineItemUnionAppliedCredit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Paginated billing usage for one organization and month.
type BillingUsageReport struct {
	// Billing month (YYYY-MM).
	BillingPeriod string `json:"billing_period" api:"required"`
	// Currency of the reported costs. Always `USD`.
	Currency constant.Usd `json:"currency" default:"USD"`
	// Time windows containing usage line items.
	Data []BillingUsageWindow `json:"data" api:"required"`
	// Start of the earliest time window with usage in the month (UTC, ISO 8601); null
	// when the month has no usage.
	EarliestWindowStart time.Time `json:"earliest_window_start" api:"required" format:"date-time"`
	// Exclusive end of the latest time window with usage in the month (UTC, ISO 8601);
	// null when the month has no usage. Describes the whole month, not the current
	// page.
	LatestWindowEnd time.Time `json:"latest_window_end" api:"required" format:"date-time"`
	// Opaque cursor for the next page; null when this is the last page.
	NextCursor string `json:"next_cursor" api:"required"`
	// Object type. Always `list`.
	Object constant.List `json:"object" default:"list"`
	// ID of the organization the report belongs to.
	OrganizationID string `json:"organization_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BillingPeriod       respjson.Field
		Currency            respjson.Field
		Data                respjson.Field
		EarliestWindowStart respjson.Field
		LatestWindowEnd     respjson.Field
		NextCursor          respjson.Field
		Object              respjson.Field
		OrganizationID      respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BillingUsageReport) RawJSON() string { return r.JSON.raw }
func (r *BillingUsageReport) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Usage line items for one time window.
type BillingUsageWindow struct {
	// Day this window covers (UTC, YYYY-MM-DD). Present for both granularities.
	Date string `json:"date" api:"required"`
	// Window end (UTC, ISO 8601), exclusive. Start of the next day (daily) or hour
	// (hourly).
	EndTime time.Time `json:"end_time" api:"required" format:"date-time"`
	// Usage line items in this time window.
	LineItems []BillingUsageLineItemUnion `json:"line_items" api:"required"`
	// Window start (UTC, ISO 8601). Start of the day (daily) or hour (hourly).
	StartTime time.Time `json:"start_time" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Date        respjson.Field
		EndTime     respjson.Field
		LineItems   respjson.Field
		StartTime   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BillingUsageWindow) RawJSON() string { return r.JSON.raw }
func (r *BillingUsageWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A fixed commitment charge in a billing window, such as a reservation.
type FixedBillingLineItem struct {
	// Resource identifiers for attribution, varying by product.
	Attributes map[string]string `json:"attributes" api:"required"`
	// Total cost for this line item in USD as a decimal string.
	Cost string `json:"cost" api:"required"`
	// Rate-determining dimensions (varies by product). Passthrough from Metronome
	// pricing group values.
	PricingDimensions map[string]string `json:"pricing_dimensions" api:"required"`
	// Metronome product name (e.g. 'Serverless Inference - Input Tokens').
	ProductName string `json:"product_name" api:"required"`
	// A fixed commitment charge, such as a reservation.
	Type constant.Fixed `json:"type" default:"fixed"`
	// Credit covering this usage. Omitted for uncovered usage.
	AppliedCredit FixedBillingLineItemAppliedCredit `json:"applied_credit"`
	// True when the line item is one window's share of a fixed commitment spread
	// across its billing period.
	Prorated bool `json:"prorated"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attributes        respjson.Field
		Cost              respjson.Field
		PricingDimensions respjson.Field
		ProductName       respjson.Field
		Type              respjson.Field
		AppliedCredit     respjson.Field
		Prorated          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FixedBillingLineItem) RawJSON() string { return r.JSON.raw }
func (r *FixedBillingLineItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Credit covering this usage. Omitted for uncovered usage.
type FixedBillingLineItemAppliedCredit struct {
	// Kind of credit covering this line item.
	//
	// Any of "PREPAID", "POSTPAID", "CREDIT".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FixedBillingLineItemAppliedCredit) RawJSON() string { return r.JSON.raw }
func (r *FixedBillingLineItemAppliedCredit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metered spend in a billing window.
type UsageBillingLineItem struct {
	// Resource identifiers for attribution, varying by product.
	Attributes map[string]string `json:"attributes" api:"required"`
	// Total cost for this line item in USD as a decimal string.
	Cost string `json:"cost" api:"required"`
	// Rate-determining dimensions (varies by product). Passthrough from Metronome
	// pricing group values.
	PricingDimensions map[string]string `json:"pricing_dimensions" api:"required"`
	// Metronome product name (e.g. 'Serverless Inference - Input Tokens').
	ProductName string `json:"product_name" api:"required"`
	// Total usage for the window in the product's native unit (GPU-hours, tokens, ...)
	// as a decimal string.
	Quantity string `json:"quantity" api:"required"`
	// Metered spend.
	Type constant.Usage `json:"type" default:"usage"`
	// Per-unit price in USD as a decimal string.
	UnitPrice string `json:"unit_price" api:"required"`
	// Credit covering this usage. Omitted for uncovered usage.
	AppliedCredit UsageBillingLineItemAppliedCredit `json:"applied_credit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attributes        respjson.Field
		Cost              respjson.Field
		PricingDimensions respjson.Field
		ProductName       respjson.Field
		Quantity          respjson.Field
		Type              respjson.Field
		UnitPrice         respjson.Field
		AppliedCredit     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageBillingLineItem) RawJSON() string { return r.JSON.raw }
func (r *UsageBillingLineItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Credit covering this usage. Omitted for uncovered usage.
type UsageBillingLineItemAppliedCredit struct {
	// Kind of credit covering this line item.
	//
	// Any of "PREPAID", "POSTPAID", "CREDIT".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageBillingLineItemAppliedCredit) RawJSON() string { return r.JSON.raw }
func (r *UsageBillingLineItemAppliedCredit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
