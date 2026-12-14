package mailerlite_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/mailerlite/mailerlite-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCanCreateCampaignWithSimpleEditor(t *testing.T) {
	client := mailerlite.NewClient(testKey)

	testClient := NewTestClient(func(req *http.Request) *http.Response {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, "https://connect.mailerlite.com/api/campaigns", req.URL.String())
		b, _ := io.ReadAll(req.Body)
		assert.Equal(t, `{"name":"Simple editor campaign","type":"regular","emails":[{"subject":"Subject","from_name":"Your Name","from":"your@domain.com","reply_to":"reply@domain.com","editor":"simple","template_id":40001}]}`, strings.TrimRight(string(b), "\r\n"))
		return &http.Response{
			StatusCode: http.StatusCreated,
			Body:       io.NopCloser(bytes.NewBufferString(`{"data":{"id":"1","name":"Simple editor campaign","type":"regular","emails":[{"id":"123","type":"builder_inline_email"}]}}`)),
		}
	})

	client.SetHttpClient(testClient)

	campaign := &mailerlite.CreateCampaign{
		Name: "Simple editor campaign",
		Type: mailerlite.CampaignTypeRegular,
		Emails: []mailerlite.Emails{{
			Subject:    "Subject",
			FromName:   "Your Name",
			From:       "your@domain.com",
			ReplyTo:    "reply@domain.com",
			Editor:     mailerlite.EmailEditorSimple,
			TemplateID: 40001,
		}},
	}

	root, _, err := client.Campaign.Create(context.TODO(), campaign)
	require.NoError(t, err)

	require.Len(t, root.Data.Emails, 1)
	assert.Equal(t, "123", root.Data.Emails[0].ID)
	assert.Equal(t, "builder_inline_email", root.Data.Emails[0].Type)
}

func TestCreateCampaignOmitsEmptyEmailFields(t *testing.T) {
	client := mailerlite.NewClient(testKey)

	testClient := NewTestClient(func(req *http.Request) *http.Response {
		b, _ := io.ReadAll(req.Body)
		assert.Equal(t, `{"name":"Campaign Name","type":"regular","emails":[{"subject":"Subject","from_name":"Your Name","from":"your@domain.com"}]}`, strings.TrimRight(string(b), "\r\n"))
		return &http.Response{
			StatusCode: http.StatusCreated,
			Body:       io.NopCloser(bytes.NewBufferString(`{"data":{"id":"1"}}`)),
		}
	})

	client.SetHttpClient(testClient)

	campaign := &mailerlite.CreateCampaign{
		Name: "Campaign Name",
		Type: mailerlite.CampaignTypeRegular,
		Emails: []mailerlite.Emails{{
			Subject:  "Subject",
			FromName: "Your Name",
			From:     "your@domain.com",
		}},
	}

	_, _, err := client.Campaign.Create(context.TODO(), campaign)
	require.NoError(t, err)
}

func TestCanCancelCampaignWithoutBody(t *testing.T) {
	client := mailerlite.NewClient(testKey)

	testClient := NewTestClient(func(req *http.Request) *http.Response {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, "https://connect.mailerlite.com/api/campaigns/1/cancel", req.URL.String())
		b, err := io.ReadAll(req.Body)
		assert.NoError(t, err)
		assert.Len(t, b, 0)
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewBufferString(`{"data":{"id":"1"}}`)),
		}
	})

	client.SetHttpClient(testClient)

	_, _, err := client.Campaign.Cancel(context.TODO(), "1")
	require.NoError(t, err)
}

func TestCanDeleteCampaignWithoutBody(t *testing.T) {
	client := mailerlite.NewClient(testKey)

	testClient := NewTestClient(func(req *http.Request) *http.Response {
		assert.Equal(t, http.MethodDelete, req.Method)
		assert.Equal(t, "https://connect.mailerlite.com/api/campaigns/1", req.URL.String())
		b, err := io.ReadAll(req.Body)
		assert.NoError(t, err)
		assert.Len(t, b, 0)
		return &http.Response{
			StatusCode: http.StatusNoContent,
			Body:       io.NopCloser(bytes.NewBufferString(``)),
		}
	})

	client.SetHttpClient(testClient)

	_, err := client.Campaign.Delete(context.TODO(), "1")
	require.NoError(t, err)
}

const testDeliverabilityCheckStarted = `{"data":{"id":"1","campaign_id":"42","status":"pending","checked_at":"2026-12-08 10:00:00","completed_at":null,"is_outdated":false,"has_sending_domain":true,"score":null,"checks":[],"placement":{"status":"pending","completed_at":null,"weighted":false,"percentages":{"inbox":0,"spam":0,"not_checked":0},"untested_audience_share":null,"providers":[],"spam_warnings":[]}}}`

const testDeliverabilityCheck = `{"data":{"id":"1","campaign_id":"42","status":"complete","checked_at":"2026-12-08 10:00:00","completed_at":"2026-12-08 10:00:20","is_outdated":false,"has_sending_domain":true,"score":82,"checks":[{"type":"spam_phrases","category":"content","status":"complete","conclusion":"warning","findings":[{"type":"spam_phrase","phrase":"act now","location":"subject"}]},{"type":"links_images","category":"content","status":"complete","conclusion":"warning","findings":[{"type":"image_missing_alt","src":"https://example.com/images/banner.png"},{"type":"broken_link","url":"https://example.com/old-page","status":404}]},{"type":"spam_assassin","category":"content","status":"complete","conclusion":"success","findings":[]},{"type":"spf","category":"auth","status":"complete","conclusion":"success","findings":[]},{"type":"dkim","category":"auth","status":"complete","conclusion":"success","findings":[]},{"type":"dmarc","category":"auth","status":"complete","conclusion":null,"findings":[{"type":"no_dmarc_policy","domain":"example.com","policy":"none"}]},{"type":"blacklist","category":"auth","status":"complete","conclusion":"success","findings":[]}],"placement":{"status":"pending","completed_at":null,"weighted":true,"percentages":{"inbox":88.5,"spam":11.5,"not_checked":0},"untested_audience_share":12.4,"providers":[{"provider":"gmail","status":"checked","audience_share":54.2,"percentages":{"inbox":100,"spam":0,"not_checked":0}},{"provider":"microsoft","status":"checked","audience_share":21.3,"percentages":{"inbox":50,"spam":50,"not_checked":0}},{"provider":"yahoo","status":"pending","audience_share":8.1,"percentages":{"inbox":0,"spam":0,"not_checked":0}},{"provider":"gmx","status":"not_checked","audience_share":4,"percentages":{"inbox":0,"spam":0,"not_checked":100}}],"spam_warnings":[]}}}`

func TestCanStartDeliverabilityCheck(t *testing.T) {
	client := mailerlite.NewClient(testKey)

	testClient := NewTestClient(func(req *http.Request) *http.Response {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, "https://connect.mailerlite.com/api/campaigns/42/deliverability-checks", req.URL.String())
		b, err := io.ReadAll(req.Body)
		assert.NoError(t, err)
		assert.Len(t, b, 0)
		return &http.Response{
			StatusCode: http.StatusAccepted,
			Body:       io.NopCloser(bytes.NewBufferString(testDeliverabilityCheckStarted)),
		}
	})

	client.SetHttpClient(testClient)

	root, _, err := client.Campaign.StartDeliverabilityCheck(context.TODO(), "42")
	require.NoError(t, err)
	assert.Equal(t, "pending", root.Data.Status)
	assert.Nil(t, root.Data.Score)
	assert.Equal(t, "pending", root.Data.Placement.Status)
}

func TestCanGetDeliverabilityCheck(t *testing.T) {
	client := mailerlite.NewClient(testKey)

	testClient := NewTestClient(func(req *http.Request) *http.Response {
		assert.Equal(t, http.MethodGet, req.Method)
		assert.Equal(t, "https://connect.mailerlite.com/api/campaigns/42/deliverability-checks/1", req.URL.String())
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewBufferString(testDeliverabilityCheck)),
		}
	})

	client.SetHttpClient(testClient)

	root, _, err := client.Campaign.GetDeliverabilityCheck(context.TODO(), "42", "1")
	require.NoError(t, err)

	check := root.Data
	require.NotNil(t, check.Score)
	assert.Equal(t, 82, *check.Score)
	assert.Equal(t, "act now", check.Checks[0].Findings[0].Phrase)
	require.NotNil(t, check.Checks[1].Findings[1].Status)
	assert.Equal(t, 404, *check.Checks[1].Findings[1].Status)
	assert.Nil(t, check.Checks[5].Conclusion)
	require.NotNil(t, check.Placement.UntestedAudienceShare)
	assert.Equal(t, 12.4, *check.Placement.UntestedAudienceShare)
	assert.Equal(t, "not_checked", check.Placement.Providers[3].Status)
	assert.Equal(t, 100.0, check.Placement.Providers[3].Percentages.NotChecked)
}

func TestDeliverabilityCheckRejectsNonNumericID(t *testing.T) {
	client := mailerlite.NewClient(testKey)

	testClient := NewTestClient(func(req *http.Request) *http.Response {
		t.Errorf("unexpected request: %v %v", req.Method, req.URL)
		return nil
	})

	client.SetHttpClient(testClient)

	ctx := context.TODO()
	_, _, err := client.Campaign.StartDeliverabilityCheck(ctx, "42/cancel")
	assert.ErrorIs(t, err, mailerlite.ErrInvalidID)

	_, _, err = client.Campaign.GetDeliverabilityCheck(ctx, "42", "../1")
	assert.ErrorIs(t, err, mailerlite.ErrInvalidID)

	_, _, err = client.Campaign.GetDeliverabilityCheck(ctx, "", "1")
	assert.ErrorIs(t, err, mailerlite.ErrEmptyID)
}
