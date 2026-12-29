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

func TestClusterNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Clusters.New(context.TODO(), together.ClusterNewParams{
		OfGPUClusterCreateRequestNvidiaVersion: &together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersion{
			BillingType:     "RESERVED",
			ClusterName:     "cluster_name",
			GPUType:         "H100_SXM",
			NumGPUs:         0,
			NvidiaVersionID: "nvidia_version_id",
			Region:          "region",
			AcceptanceTestsParams: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionAcceptanceTestsParams{
				DcgmDiagLevel:         "DCGM_DIAG_LEVEL_SHORT",
				DcgmDiagSkipped:       together.Bool(true),
				Enabled:               together.Bool(true),
				GPUBurnDuration:       together.Int(0),
				GPUBurnSkipped:        together.Bool(true),
				NcclMultiNodeSkipped:  together.Bool(true),
				NcclSingleNodeSkipped: together.Bool(true),
				StorageSkipped:        together.Bool(true),
			},
			AddOns: []together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionAddOn{{
				AddOnType: "add_on_type",
				Name:      "name",
				Config: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionAddOnConfig{
					Dashboard: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionAddOnConfigDashboard{
						Enabled: together.Bool(true),
					},
					Headlamp: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionAddOnConfigHeadlamp{
						Enabled: together.Bool(true),
					},
					Ingress: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionAddOnConfigIngress{
						Enabled: together.Bool(true),
					},
					SlurmWeb: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionAddOnConfigSlurmWeb{
						Enabled: together.Bool(true),
					},
				},
			}},
			AutoScale:        together.Bool(true),
			AutoScaleMaxGPUs: together.Int(0),
			CapacityPoolID:   together.String("capacity_pool_id"),
			ClusterConfig: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionClusterConfig{
				LoadBalancer:       "NONE",
				GPUOperatorVersion: together.String("gpu_operator_version"),
				Ingress: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionClusterConfigIngress{
					Enabled: together.Bool(true),
				},
				JumphostEnabled:            together.Bool(true),
				KubernetesDashboardEnabled: together.Bool(true),
				NetworkOperatorVersion:     together.String("network_operator_version"),
				Observability: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionClusterConfigObservability{
					Enabled: together.Bool(true),
				},
				SlurmStartupScripts: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionClusterConfigSlurmStartupScripts{
					ControllerEpilog:  together.String("controller_epilog"),
					ControllerProlog:  together.String("controller_prolog"),
					ExtraSlurmConf:    together.String("extra_slurm_conf"),
					LoginInitScript:   together.String("login_init_script"),
					NodesetInitScript: together.String("nodeset_init_script"),
					WorkerEpilog:      together.String("worker_epilog"),
					WorkerProlog:      together.String("worker_prolog"),
				},
				SSHCaEnabled: together.Bool(true),
			},
			ClusterType:         "KUBERNETES",
			CudaVersion:         together.String("cuda_version"),
			DurationDays:        together.Int(0),
			InstallTraefik:      together.Bool(true),
			NumCapacityPoolGPUs: together.Int(0),
			NumPreemptibleGPUs:  together.Int(0),
			NumReservedGPUs:     together.Int(0),
			NvidiaDriverVersion: together.String("nvidia_driver_version"),
			OidcConfig: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionOidcConfig{
				ClientID:       "client_id",
				GroupClaim:     "group_claim",
				GroupPrefix:    "group_prefix",
				IssuerURL:      "issuer_url",
				UsernameClaim:  "username_claim",
				UsernamePrefix: "username_prefix",
				CaCert:         together.String("ca_cert"),
			},
			ProjectID:            together.String("project_id"),
			ReservationEndTime:   together.Time(time.Now()),
			ReservationStartTime: together.Time(time.Now()),
			SharedVolume: together.ClusterNewParamsBodyGPUClusterCreateRequestNvidiaVersionSharedVolume{
				Region:                 "region",
				SizeTib:                0,
				VolumeName:             "volume_name",
				InstanceClusterID:      together.String("instance_cluster_id"),
				IsLifecycleIndependent: together.Bool(true),
				ProjectID:              together.String("project_id"),
			},
			SlurmImage:      together.String("slurm_image"),
			SlurmShmSizeGib: together.Int(0),
			VolumeID:        together.String("volume_id"),
		},
	})
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestClusterGet(t *testing.T) {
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
	_, err := client.Clusters.Get(context.TODO(), "cluster_id")
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestClusterUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Clusters.Update(
		context.TODO(),
		"cluster_id",
		together.ClusterUpdateParams{
			AddOns: []together.ClusterUpdateParamsAddOn{{
				Name: "name",
				Config: together.ClusterUpdateParamsAddOnConfig{
					Dashboard: together.ClusterUpdateParamsAddOnConfigDashboard{
						Enabled: together.Bool(true),
					},
					Headlamp: together.ClusterUpdateParamsAddOnConfigHeadlamp{
						Enabled: together.Bool(true),
					},
					Ingress: together.ClusterUpdateParamsAddOnConfigIngress{
						Enabled: together.Bool(true),
					},
					SlurmWeb: together.ClusterUpdateParamsAddOnConfigSlurmWeb{
						Enabled: together.Bool(true),
					},
				},
			}},
			ClusterConfig: together.ClusterUpdateParamsClusterConfig{
				LoadBalancer:       "NONE",
				GPUOperatorVersion: together.String("gpu_operator_version"),
				Ingress: together.ClusterUpdateParamsClusterConfigIngress{
					Enabled: together.Bool(true),
				},
				JumphostEnabled:            together.Bool(true),
				KubernetesDashboardEnabled: together.Bool(true),
				NetworkOperatorVersion:     together.String("network_operator_version"),
				Observability: together.ClusterUpdateParamsClusterConfigObservability{
					Enabled: together.Bool(true),
				},
				SlurmStartupScripts: together.ClusterUpdateParamsClusterConfigSlurmStartupScripts{
					ControllerEpilog:  together.String("controller_epilog"),
					ControllerProlog:  together.String("controller_prolog"),
					ExtraSlurmConf:    together.String("extra_slurm_conf"),
					LoginInitScript:   together.String("login_init_script"),
					NodesetInitScript: together.String("nodeset_init_script"),
					WorkerEpilog:      together.String("worker_epilog"),
					WorkerProlog:      together.String("worker_prolog"),
				},
				SSHCaEnabled: together.Bool(true),
			},
			ClusterType:         together.ClusterUpdateParamsClusterTypeKubernetes,
			NumCapacityPoolGPUs: together.Int(0),
			NumGPUs:             together.Int(0),
			NumPreemptibleGPUs:  together.Int(0),
			NumReservedGPUs:     together.Int(0),
			ReservationEndTime:  together.Time(time.Now()),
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

func TestClusterListWithOptionalParams(t *testing.T) {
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
	_, err := client.Clusters.List(context.TODO(), together.ClusterListParams{
		ProjectID: together.String("projectId"),
	})
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestClusterDelete(t *testing.T) {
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
	_, err := client.Clusters.Delete(context.TODO(), "cluster_id")
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestClusterCheckCapacityWithOptionalParams(t *testing.T) {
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
	_, err := client.Clusters.CheckCapacity(context.TODO(), together.ClusterCheckCapacityParams{
		ProjectID:           "project_id",
		CapacityPoolID:      together.String("capacity_pool_id"),
		DecommissionAt:      together.Time(time.Now()),
		DurationDays:        together.Int(0),
		InstanceClusterID:   together.String("instance_cluster_id"),
		InstanceType:        together.String("instance_type"),
		NumGPUs:             together.Int(0),
		ProvisionAt:         together.Time(time.Now()),
		Region:              together.String("region"),
		SharedVolumeSizeGib: together.Int(0),
	})
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestClusterListRegions(t *testing.T) {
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
	_, err := client.Clusters.ListRegions(context.TODO())
	if err != nil {
		var apierr *together.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
