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
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/aws-cloudformation/cloudformation-cli-go-plugin/cfn/handler"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/atlas-sdk/v20250312029/admin"

	"github.com/mongodb/mongodbatlas-cloudformation-resources/metric-integration/cmd/resource"
	"github.com/mongodb/mongodbatlas-cloudformation-resources/util"
)

const integrationPath = "/api/atlas/v2/groups/" + projectID + "/metricIntegrations"

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func metricIntegrationClient(t *testing.T, transport roundTripFunc) *util.MongoDBClient {
	t.Helper()
	client, err := admin.NewClient(
		admin.UseBaseURL("https://atlas.example.test/"),
		admin.UseHTTPClient(&http.Client{Transport: transport}),
	)
	require.NoError(t, err)
	return &util.MongoDBClient{AtlasSDK: client}
}

func atlasResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func integrationResponseJSON() string {
	return `{"metricIntegrationId":"` + metricIntegrationID + `","integrationType":"OTEL",` +
		`"providerType":"CUSTOM","authType":"HEADER","endpoint":"` + endpoint + `",` +
		`"aggregationTemporality":"DELTA","metricSelection":["ATLAS_STREAM_PROCESSING"],` +
		`"headersRedacted":[{"name":"` + headerName + `","value":"` + redactedHeaderValue + `"}]}`
}

func oauthIntegrationResponseJSON() string {
	return `{"metricIntegrationId":"` + metricIntegrationID + `","integrationType":"OTEL",` +
		`"providerType":"CUSTOM","authType":"OAUTH2","endpoint":"` + endpoint + `",` +
		`"aggregationTemporality":"CUMULATIVE","metricSelection":["MONGODB_METRICS"],` +
		`"oauth":{"clientAuthMethod":"CLIENT_SECRET","clientId":"` + oauthClientID + `",` +
		`"tokenEndpoint":"` + tokenEndpoint + `"}}`
}

// requestBody reads the outgoing request body so a test can assert on the exact JSON sent.
func requestBody(t *testing.T, req *http.Request) string {
	t.Helper()
	body, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	return string(body)
}

func TestHandleCreateSendsHeaderValueAndStoresRedacted(t *testing.T) {
	var calls []string
	client := metricIntegrationClient(t, func(req *http.Request) (*http.Response, error) {
		calls = append(calls, req.Method+" "+req.URL.Path)
		body := requestBody(t, req)
		assert.Contains(t, body, `"value":"`+headerValue+`"`)
		assert.NotContains(t, body, "headersRedacted")
		return atlasResponse(http.StatusCreated, integrationResponseJSON()), nil
	})
	model := headerModel()

	event := resource.HandleCreate(client, &model)

	require.Equal(t, handler.Success, event.OperationStatus)
	assert.Equal(t, "Create Complete", event.Message)
	created, ok := event.ResourceModel.(*resource.Model)
	require.True(t, ok)
	assert.Equal(t, metricIntegrationID, aws.ToString(created.MetricIntegrationId))
	require.Len(t, created.HeadersRedacted, 1)
	assert.Equal(t, redactedHeaderValue, aws.ToString(created.HeadersRedacted[0].Value))
	assert.Nil(t, created.Headers, "write-only headers must not be returned")
	assert.Equal(t, []string{"POST " + integrationPath}, calls)
}

func TestHandleCreateDoesNotReturnClientSecret(t *testing.T) {
	client := metricIntegrationClient(t, func(req *http.Request) (*http.Response, error) {
		assert.Contains(t, requestBody(t, req), `"clientSecret":"`+clientSecretValue+`"`)
		return atlasResponse(http.StatusCreated, oauthIntegrationResponseJSON()), nil
	})
	model := oauthModel("CLIENT_SECRET")
	model.Oauth.ClientSecret = aws.String(clientSecretValue)

	event := resource.HandleCreate(client, &model)

	require.Equal(t, handler.Success, event.OperationStatus)
	created, ok := event.ResourceModel.(*resource.Model)
	require.True(t, ok)
	require.NotNil(t, created.Oauth)
	assert.Nil(t, created.Oauth.ClientSecret, "write-only client secret must not be returned")
}

func TestHandleCreateFailsWhenAtlasReturnsNoId(t *testing.T) {
	client := metricIntegrationClient(t, func(_ *http.Request) (*http.Response, error) {
		return atlasResponse(http.StatusCreated, `{"integrationType":"OTEL"}`), nil
	})
	model := headerModel()

	event := resource.HandleCreate(client, &model)

	assert.Equal(t, handler.Failed, event.OperationStatus)
	assert.Equal(t, string(types.HandlerErrorCodeInternalFailure), event.HandlerErrorCode)
}

func TestHandleUpdateSendsHeadersAndReturnsNone(t *testing.T) {
	var calls []string
	client := metricIntegrationClient(t, func(req *http.Request) (*http.Response, error) {
		calls = append(calls, req.Method+" "+req.URL.Path)
		assert.Contains(t, requestBody(t, req), `"value":"`+headerValue+`"`)
		return atlasResponse(http.StatusOK, integrationResponseJSON()), nil
	})
	model := headerModel()
	model.MetricIntegrationId = aws.String(metricIntegrationID)

	event := resource.HandleUpdate(client, &model)

	require.Equal(t, handler.Success, event.OperationStatus)
	assert.Equal(t, "Update Complete", event.Message)
	updated, ok := event.ResourceModel.(*resource.Model)
	require.True(t, ok)
	assert.Nil(t, updated.Headers, "write-only headers must not be returned")
	require.Len(t, updated.HeadersRedacted, 1)
	assert.Equal(t, []string{"PUT " + integrationPath + "/" + metricIntegrationID}, calls)
}

func TestHandleUpdateOmitsAbsentClientSecret(t *testing.T) {
	client := metricIntegrationClient(t, func(req *http.Request) (*http.Response, error) {
		assert.NotContains(t, requestBody(t, req), "clientSecret")
		return atlasResponse(http.StatusOK, oauthIntegrationResponseJSON()), nil
	})
	model := oauthModel("CLIENT_SECRET")
	model.MetricIntegrationId = aws.String(metricIntegrationID)

	event := resource.HandleUpdate(client, &model)

	require.Equal(t, handler.Success, event.OperationStatus)
	updated, ok := event.ResourceModel.(*resource.Model)
	require.True(t, ok)
	assert.Nil(t, updated.Oauth.ClientSecret)
}

func TestHandleReadReturnsRedactedHeadersOnly(t *testing.T) {
	var calls []string
	client := metricIntegrationClient(t, func(req *http.Request) (*http.Response, error) {
		calls = append(calls, req.Method+" "+req.URL.Path)
		return atlasResponse(http.StatusOK, integrationResponseJSON()), nil
	})
	model := headerModel()
	model.MetricIntegrationId = aws.String(metricIntegrationID)

	event := resource.HandleRead(client, &model)

	require.Equal(t, handler.Success, event.OperationStatus)
	read, ok := event.ResourceModel.(*resource.Model)
	require.True(t, ok)
	assert.Nil(t, read.Headers, "write-only headers must not be returned")
	require.Len(t, read.HeadersRedacted, 1)
	assert.Equal(t, redactedHeaderValue, aws.ToString(read.HeadersRedacted[0].Value))
	assert.Equal(t, []string{"GET " + integrationPath + "/" + metricIntegrationID}, calls)
}

// The contract requires FAILED with NotFound when the integration was already gone.
func TestHandleDeleteReportsNotFound(t *testing.T) {
	client := metricIntegrationClient(t, func(_ *http.Request) (*http.Response, error) {
		return atlasResponse(http.StatusNotFound, `{"error":404,"errorCode":"INTEGRATION_NOT_FOUND","detail":"The specified integrationId `+
			metricIntegrationID+` does not correspond to an integration."}`), nil
	})
	model := headerModel()
	model.MetricIntegrationId = aws.String(metricIntegrationID)

	event := resource.HandleDelete(client, &model)

	assert.Equal(t, handler.Failed, event.OperationStatus)
	assert.Equal(t, string(types.HandlerErrorCodeNotFound), event.HandlerErrorCode)
}

func TestHandleDeleteFailsOnOtherErrors(t *testing.T) {
	client := metricIntegrationClient(t, func(_ *http.Request) (*http.Response, error) {
		return atlasResponse(http.StatusBadRequest, `{"error":400,"detail":"Invalid group id."}`), nil
	})
	model := headerModel()
	model.MetricIntegrationId = aws.String(metricIntegrationID)

	event := resource.HandleDelete(client, &model)

	assert.Equal(t, handler.Failed, event.OperationStatus)
}

func TestHandleListReturnsEveryIntegration(t *testing.T) {
	client := metricIntegrationClient(t, func(req *http.Request) (*http.Response, error) {
		assert.Equal(t, http.MethodGet, req.Method)
		return atlasResponse(http.StatusOK,
			`{"results":[`+integrationResponseJSON()+`],"totalCount":1}`), nil
	})
	model := headerModel()

	event := resource.HandleList(client, &model)

	require.Equal(t, handler.Success, event.OperationStatus)
	require.Len(t, event.ResourceModels, 1)
	listed, ok := event.ResourceModels[0].(*resource.Model)
	require.True(t, ok)
	assert.Equal(t, metricIntegrationID, aws.ToString(listed.MetricIntegrationId))
	assert.Equal(t, aws.String(projectID), listed.ProjectId)
	assert.Equal(t, aws.String("default"), listed.Profile)
}

func TestHandleListPassesSetFilters(t *testing.T) {
	var query url.Values
	client := metricIntegrationClient(t, func(req *http.Request) (*http.Response, error) {
		query = req.URL.Query()
		return atlasResponse(http.StatusOK, `{"results":[],"totalCount":0}`), nil
	})
	model := headerModel()

	event := resource.HandleList(client, &model)

	require.Equal(t, handler.Success, event.OperationStatus)
	assert.Equal(t, "OTEL", query.Get("integrationType"))
	assert.Equal(t, "CUSTOM", query.Get("providerType"))
}

func TestHandleListOmitsUnsetFilters(t *testing.T) {
	var query url.Values
	client := metricIntegrationClient(t, func(req *http.Request) (*http.Response, error) {
		query = req.URL.Query()
		return atlasResponse(http.StatusOK, `{"results":[],"totalCount":0}`), nil
	})
	model := headerModel()
	model.IntegrationType = nil
	model.ProviderType = nil

	event := resource.HandleList(client, &model)

	require.Equal(t, handler.Success, event.OperationStatus)
	assert.Empty(t, query.Get("integrationType"))
	assert.Empty(t, query.Get("providerType"))
}
