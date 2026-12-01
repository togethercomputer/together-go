// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package together_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/togethercomputer/together-go"
	"github.com/togethercomputer/together-go/internal/testutil"
	"github.com/togethercomputer/together-go/option"
)

func TestEndpointNewWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := together.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Endpoints.New(context.TODO(), together.EndpointNewParams{
		ProjectID: together.String("projectId"),
		Name:      "name",
		IPAllowlist: together.EndpointIPAllowlistParam{
			Cidrs: []string{"string"},
		},
		Visibility: together.EndpointNewParamsVisibilityVisibilityPrivate,
	})
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEndpointGet(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := together.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Endpoints.Get(
		context.TODO(),
		"id",
		together.EndpointGetParams{
			ProjectID: together.String("projectId"),
		},
	)
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEndpointUpdateWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := together.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Endpoints.Update(
		context.TODO(),
		"id",
		together.EndpointUpdateParams{
			ProjectID:  together.String("projectId"),
			UpdateMask: together.String("updateMask"),
			Etag:       together.String("etag"),
			IPAllowlist: together.EndpointIPAllowlistParam{
				Cidrs: []string{"string"},
			},
			Name: together.String("name"),
			TrafficSplit: []together.EndpointTrafficSplitEntryParam{{
				DeploymentID: "deploymentId",
				Weight:       0,
			}},
			Visibility: together.EndpointUpdateParamsVisibilityVisibilityPrivate,
		},
	)
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEndpointListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := together.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Endpoints.List(context.TODO(), together.EndpointListParams{
		ProjectID: together.String("projectId"),
		After:     together.String("after"),
		Filter:    together.String("filter"),
		Limit:     together.Int(0),
		OrderBy:   together.String("orderBy"),
	})
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEndpointDeleteWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := together.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Endpoints.Delete(
		context.TODO(),
		"id",
		together.EndpointDeleteParams{
			ProjectID: together.String("projectId"),
			Etag:      together.String("etag"),
		},
	)
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEndpointAnalyticsWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := together.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Endpoints.Analytics(
		context.TODO(),
		"id",
		together.EndpointAnalyticsParams{
			ProjectID:         together.String("projectId"),
			DeploymentID:      together.String("deploymentId"),
			EndTime:           together.Time(time.Now()),
			Granularity:       together.String("granularity"),
			IncludeTimeSeries: together.Bool(true),
			StartTime:         together.Time(time.Now()),
		},
	)
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEndpointListEventsWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := together.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Endpoints.ListEvents(
		context.TODO(),
		"id",
		together.EndpointListEventsParams{
			ProjectID:     together.String("projectId"),
			After:         together.String("after"),
			DeploymentIDs: []string{"string"},
			Limit:         together.Int(0),
			MinLevel:      together.EndpointListEventsParamsMinLevelLevelDebug,
			Since:         together.Time(time.Now()),
			SourceKinds:   []string{"SOURCE_KIND_ENDPOINT"},
			SubjectID:     together.String("subjectId"),
			Types:         []string{"string"},
			Until:         together.Time(time.Now()),
		},
	)
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEndpointListOrgScopedWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := together.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Endpoints.ListOrgScoped(
		context.TODO(),
		"organizationId",
		together.EndpointListOrgScopedParams{
			After:   together.String("after"),
			Filter:  together.String("filter"),
			Limit:   together.Int(0),
			OrderBy: together.String("orderBy"),
		},
	)
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
