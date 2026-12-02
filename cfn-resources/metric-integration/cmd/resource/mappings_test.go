// Copyright 2026 MongoDB Inc
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package resource_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/atlas-sdk/v20250312028/admin"

	"github.com/mongodb/mongodbatlas-cloudformation-resources/metric-integration/cmd/resource"
)

const (
	projectID           = "5e84b929d4384362067fc721"
	metricIntegrationID = "6b0d7f965d4665b3b2f52322"
	endpoint            = "https://otlp.datadoghq.com/v1/metrics"
	tokenEndpoint       = "https://auth.example.test/oauth2/token" //nolint:gosec // test data
	headerName          = "dd-api-key"
	headerValue         = "1c92497d62f881746ccf5b34f36d4f32"
	clientSecretValue   = "client-secret-value"
	redactedHeaderValue = "****************************4f32"
	oauthClientID       = "atlas-metrics-client"
)

func headerModel() resource.Model {
	return resource.Model{
		Profile:                aws.String("default"),
		ProjectId:              aws.String(projectID),
		IntegrationType:        aws.String("OTEL"),
		ProviderType:           aws.String("CUSTOM"),
		AuthType:               aws.String("HEADER"),
		Endpoint:               aws.String(endpoint),
		AggregationTemporality: aws.String("DELTA"),
		MetricSelection:        []string{"ATLAS_STREAM_PROCESSING"},
		Headers: []resource.Header{
			{Name: aws.String(headerName), Value: aws.String(headerValue)},
		},
	}
}

func oauthModel(clientAuthMethod string) resource.Model {
	return resource.Model{
		Profile:                aws.String("default"),
		ProjectId:              aws.String(projectID),
		IntegrationType:        aws.String("OTEL"),
		ProviderType:           aws.String("CUSTOM"),
		AuthType:               aws.String("OAUTH2"),
		Endpoint:               aws.String(endpoint),
		AggregationTemporality: aws.String("CUMULATIVE"),
		MetricSelection:        []string{"MONGODB_METRICS"},
		Oauth: &resource.Oauth{
			ClientAuthMethod: aws.String(clientAuthMethod),
			ClientId:         aws.String(oauthClientID),
			TokenEndpoint:    aws.String(tokenEndpoint),
		},
	}
}

func TestNewMetricIntegrationCreateRequestHeaderAuth(t *testing.T) {
	model := headerModel()

	req := resource.NewMetricIntegrationCreateRequest(&model)

	require.NotNil(t, req)
	assert.Equal(t, "OTEL", req.IntegrationType)
	assert.Equal(t, "CUSTOM", req.ProviderType)
	assert.Equal(t, "HEADER", req.AuthType)
	assert.Equal(t, endpoint, req.Endpoint)
	assert.Equal(t, "DELTA", req.AggregationTemporality)
	assert.Equal(t, []string{"ATLAS_STREAM_PROCESSING"}, req.MetricSelection)
	require.NotNil(t, req.Headers)
	require.Len(t, *req.Headers, 1)
	assert.Equal(t, headerName, (*req.Headers)[0].Name)
	assert.Equal(t, headerValue, (*req.Headers)[0].Value)
	assert.Nil(t, req.Oauth)
}

func TestNewMetricIntegrationCreateRequestOauthClientSecret(t *testing.T) {
	model := oauthModel("CLIENT_SECRET")
	model.Oauth.ClientSecret = aws.String(clientSecretValue)

	req := resource.NewMetricIntegrationCreateRequest(&model)

	require.NotNil(t, req.Oauth)
	assert.Equal(t, "CLIENT_SECRET", req.Oauth.ClientAuthMethod)
	assert.Equal(t, oauthClientID, req.Oauth.ClientId)
	assert.Equal(t, tokenEndpoint, req.Oauth.TokenEndpoint)
	require.NotNil(t, req.Oauth.ClientSecret)
	assert.Equal(t, clientSecretValue, *req.Oauth.ClientSecret)
	assert.Nil(t, req.Headers)
}

func TestNewMetricIntegrationCreateRequestPrivateKeyJwtCarriesNoSecret(t *testing.T) {
	model := oauthModel("PRIVATE_KEY_JWT")

	req := resource.NewMetricIntegrationCreateRequest(&model)

	require.NotNil(t, req.Oauth)
	assert.Equal(t, "PRIVATE_KEY_JWT", req.Oauth.ClientAuthMethod)
	assert.Nil(t, req.Oauth.ClientSecret)
}

func TestNewMetricIntegrationUpdateRequestOmitsAbsentSecrets(t *testing.T) {
	model := oauthModel("CLIENT_SECRET")

	req := resource.NewMetricIntegrationUpdateRequest(&model)

	require.NotNil(t, req.Oauth)
	assert.Nil(t, req.Oauth.ClientSecret)
	assert.Nil(t, req.Headers)

	body, err := json.Marshal(req)
	require.NoError(t, err)
	assert.NotContains(t, string(body), "clientSecret")
	assert.NotContains(t, string(body), "headers")
}

func TestNewMetricIntegrationUpdateRequestIncludesProvidedSecrets(t *testing.T) {
	model := oauthModel("CLIENT_SECRET")
	model.Oauth.ClientSecret = aws.String(clientSecretValue)
	model.Headers = headerModel().Headers

	req := resource.NewMetricIntegrationUpdateRequest(&model)

	require.NotNil(t, req.Oauth.ClientSecret)
	assert.Equal(t, clientSecretValue, *req.Oauth.ClientSecret)
	require.NotNil(t, req.Headers)
	require.Len(t, *req.Headers, 1)
	assert.Equal(t, headerValue, (*req.Headers)[0].Value)
}

func TestNewMetricIntegrationCreateRequestKeepsExplicitEmptyCollections(t *testing.T) {
	model := oauthModel("CLIENT_SECRET")
	model.Oauth.Scopes = []string{}
	model.Oauth.TokenRequestParams = map[string]string{}

	req := resource.NewMetricIntegrationCreateRequest(&model)

	require.NotNil(t, req.Oauth.Scopes)
	assert.Empty(t, *req.Oauth.Scopes)
	require.NotNil(t, req.Oauth.TokenRequestParams)
	assert.Empty(t, *req.Oauth.TokenRequestParams)
}

func TestNewMetricIntegrationUpdateRequestPassesCollectionsThrough(t *testing.T) {
	model := oauthModel("CLIENT_SECRET")
	model.Oauth.Scopes = []string{"metrics.write"}
	model.Oauth.TokenRequestParams = map[string]string{"resource": "api://metrics"}

	req := resource.NewMetricIntegrationUpdateRequest(&model)

	require.NotNil(t, req.Oauth.Scopes)
	assert.Equal(t, []string{"metrics.write"}, *req.Oauth.Scopes)
	require.NotNil(t, req.Oauth.TokenRequestParams)
	assert.Equal(t, map[string]string{"resource": "api://metrics"}, *req.Oauth.TokenRequestParams)
}

// Atlas keeps stored collections that an update omits, so removing them from the template must
// send empty ones.
func TestNewMetricIntegrationUpdateRequestClearsAbsentCollections(t *testing.T) {
	model := oauthModel("CLIENT_SECRET")

	req := resource.NewMetricIntegrationUpdateRequest(&model)

	body, err := json.Marshal(req)
	require.NoError(t, err)
	assert.Contains(t, string(body), `"scopes":[]`)
	assert.Contains(t, string(body), `"tokenRequestParams":{}`)
}

func TestNewMetricIntegrationCreateRequestOmitsNilCollections(t *testing.T) {
	model := oauthModel("CLIENT_SECRET")

	req := resource.NewMetricIntegrationCreateRequest(&model)

	assert.Nil(t, req.Oauth.Scopes)
	assert.Nil(t, req.Oauth.TokenRequestParams)
}

// An empty non-nil slice is omitted rather than sent, since Atlas rejects an empty header set.
func TestMetricIntegrationRequestsOmitEmptyHeaders(t *testing.T) {
	model := headerModel()
	model.Headers = []resource.Header{}

	assert.Nil(t, resource.NewMetricIntegrationCreateRequest(&model).Headers)
	assert.Nil(t, resource.NewMetricIntegrationUpdateRequest(&model).Headers)
}

// The write-only inputs must survive a Read, since the response carries the redacted headers
// and no client secret at all.
func TestUpdateMetricIntegrationModelPreservesHeaderValue(t *testing.T) {
	model := headerModel()
	model.MetricIntegrationId = aws.String(metricIntegrationID)
	resp := &admin.MetricIntegrationResponse{
		AggregationTemporality: "CUMULATIVE",
		AuthType:               "HEADER",
		Endpoint:               endpoint,
		IntegrationType:        "OTEL",
		MetricIntegrationId:    metricIntegrationID,
		MetricSelection:        []string{"MONGODB_METRICS"},
		ProviderType:           "CUSTOM",
		HeadersRedacted: &[]admin.RedactedHeader{
			{Name: headerName, Value: redactedHeaderValue},
		},
	}

	resource.UpdateMetricIntegrationModel(&model, resp)

	assert.Equal(t, "CUMULATIVE", aws.ToString(model.AggregationTemporality))
	assert.Equal(t, []string{"MONGODB_METRICS"}, model.MetricSelection)
	require.Len(t, model.HeadersRedacted, 1)
	assert.Equal(t, headerName, aws.ToString(model.HeadersRedacted[0].Name))
	assert.Equal(t, redactedHeaderValue, aws.ToString(model.HeadersRedacted[0].Value))

	require.Len(t, model.Headers, 1)
	assert.Equal(t, headerName, aws.ToString(model.Headers[0].Name))
	assert.Equal(t, headerValue, aws.ToString(model.Headers[0].Value))
	assert.Equal(t, aws.String("default"), model.Profile)
	assert.Equal(t, aws.String(projectID), model.ProjectId)
}

// The write-only secret is not in the response, so it does not survive the mapping. Nothing
// depends on it: the update request is built from the model before this runs, and clearWriteOnly
// drops it again before the model is returned.
func TestUpdateMetricIntegrationModelDropsClientSecret(t *testing.T) {
	model := oauthModel("CLIENT_SECRET")
	model.Oauth.ClientSecret = aws.String(clientSecretValue)
	resp := &admin.MetricIntegrationResponse{
		IntegrationType: "OTEL",
		Oauth: &admin.OAuthConfigResponse{
			ClientAuthMethod: "CLIENT_SECRET",
			ClientId:         oauthClientID,
			TokenEndpoint:    tokenEndpoint,
		},
	}

	resource.UpdateMetricIntegrationModel(&model, resp)

	require.NotNil(t, model.Oauth)
	assert.Equal(t, oauthClientID, aws.ToString(model.Oauth.ClientId))
	assert.Equal(t, tokenEndpoint, aws.ToString(model.Oauth.TokenEndpoint))
	assert.Nil(t, model.Oauth.ClientSecret)
}

func TestUpdateMetricIntegrationModelMapsSigningKeyInfo(t *testing.T) {
	createdAt := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	model := oauthModel("PRIVATE_KEY_JWT")
	resp := &admin.MetricIntegrationResponse{
		IntegrationType: "OTEL",
		Oauth: &admin.OAuthConfigResponse{
			ClientAuthMethod: "PRIVATE_KEY_JWT",
			ClientId:         oauthClientID,
			TokenEndpoint:    tokenEndpoint,
			SigningKeyInfo: &admin.OAuthSigningKeyInfo{
				Algorithm: aws.String("RS256"),
				CreatedAt: &createdAt,
				JwksUri:   aws.String("https://cloud-dev.mongodb.com/api/atlas/v2/unauth/oauth/jwks"),
				Kid:       aws.String("ABC123"),
			},
		},
	}

	resource.UpdateMetricIntegrationModel(&model, resp)

	require.NotNil(t, model.Oauth.SigningKeyInfo)
	assert.Equal(t, "RS256", aws.ToString(model.Oauth.SigningKeyInfo.Algorithm))
	assert.Equal(t, "ABC123", aws.ToString(model.Oauth.SigningKeyInfo.Kid))
	assert.Contains(t, aws.ToString(model.Oauth.SigningKeyInfo.CreatedAt), "2026-11-30")
}

func TestUpdateMetricIntegrationModelLeavesHeadersWhenResponseHasNone(t *testing.T) {
	model := headerModel()
	resp := &admin.MetricIntegrationResponse{IntegrationType: "OTEL"}

	resource.UpdateMetricIntegrationModel(&model, resp)

	assert.Nil(t, model.HeadersRedacted)
	require.Len(t, model.Headers, 1)
	assert.Equal(t, headerValue, aws.ToString(model.Headers[0].Value))
}

// A field the response omits must not keep the value from a previous call, or a change made
// in Atlas would be invisible.
func TestUpdateMetricIntegrationModelClearsFieldsTheResponseOmits(t *testing.T) {
	model := oauthModel("CLIENT_SECRET")
	model.MetricSelection = []string{"MONGODB_METRICS"}
	model.HeadersRedacted = []resource.RedactedHeader{{Name: aws.String(headerName)}}
	model.Oauth.Scopes = []string{"metrics.write"}
	model.Oauth.TokenRequestParams = map[string]string{"resource": "TEST:URI:OTel"}
	model.Oauth.SigningKeyInfo = &resource.SigningKeyInfo{Algorithm: aws.String("RS256")}
	resp := &admin.MetricIntegrationResponse{
		IntegrationType: "OTEL",
		Oauth: &admin.OAuthConfigResponse{
			ClientAuthMethod: "CLIENT_SECRET",
			ClientId:         oauthClientID,
			TokenEndpoint:    tokenEndpoint,
		},
	}

	resource.UpdateMetricIntegrationModel(&model, resp)

	assert.Empty(t, model.MetricSelection)
	assert.Nil(t, model.HeadersRedacted)
	assert.Empty(t, model.Oauth.Scopes)
	assert.Empty(t, model.Oauth.TokenRequestParams)
	assert.Nil(t, model.Oauth.SigningKeyInfo)
}

func TestUpdateMetricIntegrationModelClearsOauthWhenResponseHasNone(t *testing.T) {
	model := oauthModel("CLIENT_SECRET")
	model.Oauth.ClientSecret = aws.String(clientSecretValue)
	resp := &admin.MetricIntegrationResponse{IntegrationType: "OTEL", AuthType: "HEADER"}

	resource.UpdateMetricIntegrationModel(&model, resp)

	assert.Nil(t, model.Oauth)
}
