// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package streaming_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/internal/testutil"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/streaming"
)

func TestAITaskNewWithOptionalParams(t *testing.T) {
	t.Skip("Skipping test due to 422 Unprocessable Entity {\"error\":\"Feature is disabled. Contact support to enable.\"}")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := gcore.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Streaming.AITasks.New(context.TODO(), streaming.AITaskNewParams{
		OfAIContentModerationNsfwTaskData: &streaming.AIContentmoderationNsfwParam{
			Category:         streaming.AIContentmoderationNsfwCategoryNsfw,
			TaskName:         streaming.AIContentmoderationNsfwTaskNameContentModeration,
			URL:              "https://demo-files.gvideo.io/ai_demo_subtitles_nudity_detection.mp4",
			ClientEntityData: gcore.String("client_entity_data"),
			ClientUserID:     gcore.String("client_user_id"),
		},
	})
	if err != nil {
		var apierr *gcore.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAITaskListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := gcore.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Streaming.AITasks.List(context.TODO(), streaming.AITaskListParams{
		DateCreated: gcore.String("date_created"),
		Limit:       gcore.Int(100),
		Ordering:    streaming.AITaskListParamsOrderingTaskID,
		Page:        gcore.Int(1),
		Search:      gcore.String("search"),
		Status:      streaming.AITaskListParamsStatusFailure,
		TaskID:      gcore.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		TaskName:    streaming.AITaskListParamsTaskNameTranscription,
	})
	if err != nil {
		var apierr *gcore.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAITaskCancel(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := gcore.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Streaming.AITasks.Cancel(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *gcore.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAITaskGet(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := gcore.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Streaming.AITasks.Get(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *gcore.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAITaskGetAISettingsWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := gcore.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Streaming.AITasks.GetAISettings(context.TODO(), streaming.AITaskGetAISettingsParams{
		Type:              streaming.AITaskGetAISettingsParamsTypeLanguageSupport,
		AudioLanguage:     gcore.String("audio_language"),
		SubtitlesLanguage: gcore.String("subtitles_language"),
	})
	if err != nil {
		var apierr *gcore.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
