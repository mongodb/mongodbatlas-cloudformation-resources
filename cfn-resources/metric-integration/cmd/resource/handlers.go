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

package resource

import (
	"context"
	"fmt"
	"net/http"

	"github.com/aws-cloudformation/cloudformation-cli-go-plugin/cfn/handler"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"go.mongodb.org/atlas-sdk/v20250312028/admin"

	"github.com/mongodb/mongodbatlas-cloudformation-resources/util"
	"github.com/mongodb/mongodbatlas-cloudformation-resources/util/progressevent"
)

const (
	authTypeHeader = "HEADER"
	authTypeOauth2 = "OAUTH2"

	clientAuthMethodClientSecret  = "CLIENT_SECRET"
	clientAuthMethodPrivateKeyJWT = "PRIVATE_KEY_JWT"
)

// validateAuthConfig enforces the pairing the API requires: HEADER needs headers, OAUTH2
// needs the oauth object, CLIENT_SECRET needs a secret, and PRIVATE_KEY_JWT must not carry
// one. On update the secret is optional, because omitting it keeps the stored value.
func validateAuthConfig(model *Model, isCreate bool) *handler.ProgressEvent {
	if model == nil {
		return failedEvent("Model is nil", types.HandlerErrorCodeInvalidRequest)
	}
	switch util.SafeString(model.AuthType) {
	case authTypeHeader:
		if len(model.Headers) == 0 {
			return failedEvent("Headers must be set when AuthType is HEADER", types.HandlerErrorCodeInvalidRequest)
		}
	case authTypeOauth2:
		if model.Oauth == nil {
			return failedEvent("Oauth must be set when AuthType is OAUTH2", types.HandlerErrorCodeInvalidRequest)
		}
		switch util.SafeString(model.Oauth.ClientAuthMethod) {
		case clientAuthMethodClientSecret:
			if isCreate && !util.IsStringPresent(model.Oauth.ClientSecret) {
				return failedEvent("Oauth.ClientSecret must be set when ClientAuthMethod is CLIENT_SECRET", types.HandlerErrorCodeInvalidRequest)
			}
		case clientAuthMethodPrivateKeyJWT:
			if util.IsStringPresent(model.Oauth.ClientSecret) {
				return failedEvent("Oauth.ClientSecret must not be set when ClientAuthMethod is PRIVATE_KEY_JWT", types.HandlerErrorCodeInvalidRequest)
			}
		default:
			return failedEvent("Oauth.ClientAuthMethod must be CLIENT_SECRET or PRIVATE_KEY_JWT", types.HandlerErrorCodeInvalidRequest)
		}
	default:
		return failedEvent("AuthType must be HEADER or OAUTH2", types.HandlerErrorCodeInvalidRequest)
	}
	return nil
}

func HandleCreate(req *handler.Request, client *util.MongoDBClient, model *Model) handler.ProgressEvent {
	if pe := validateAuthConfig(model, true); pe != nil {
		return *pe
	}
	resp, httpResp, err := client.AtlasSDK.MetricIntegrationsAPI.
		CreateGroupMetricIntegration(context.Background(), *model.ProjectId, NewMetricIntegrationCreateRequest(model)).
		Execute()
	if err != nil {
		return handleError(httpResp, err, "Error creating metric integration")
	}
	if resp.MetricIntegrationId == "" {
		return progressevent.GetFailedEventByCode("Metric integration was created but Atlas returned no id", string(types.HandlerErrorCodeInternalFailure))
	}
	UpdateMetricIntegrationModel(model, resp)
	return handler.ProgressEvent{
		OperationStatus: handler.Success,
		Message:         "Create Complete",
		ResourceModel:   model,
	}
}

func HandleRead(req *handler.Request, client *util.MongoDBClient, model *Model) handler.ProgressEvent {
	resp, httpResp, err := client.AtlasSDK.MetricIntegrationsAPI.
		GetGroupMetricIntegration(context.Background(), *model.ProjectId, *model.MetricIntegrationId).
		Execute()
	if err != nil {
		return handleError(httpResp, err, "Error reading metric integration")
	}
	UpdateMetricIntegrationModel(model, resp)
	return handler.ProgressEvent{
		OperationStatus: handler.Success,
		Message:         "Read Complete",
		ResourceModel:   model,
	}
}

func HandleUpdate(req *handler.Request, client *util.MongoDBClient, model *Model) handler.ProgressEvent {
	if pe := validateAuthConfig(model, false); pe != nil {
		return *pe
	}
	resp, httpResp, err := client.AtlasSDK.MetricIntegrationsAPI.
		UpdateGroupMetricIntegration(context.Background(), *model.ProjectId, *model.MetricIntegrationId, NewMetricIntegrationUpdateRequest(model)).
		Execute()
	if err != nil {
		return handleError(httpResp, err, "Error updating metric integration")
	}
	UpdateMetricIntegrationModel(model, resp)
	return handler.ProgressEvent{
		OperationStatus: handler.Success,
		Message:         "Update Complete",
		ResourceModel:   model,
	}
}

func HandleDelete(req *handler.Request, client *util.MongoDBClient, model *Model) handler.ProgressEvent {
	httpResp, err := client.AtlasSDK.MetricIntegrationsAPI.
		DeleteGroupMetricIntegration(context.Background(), *model.ProjectId, *model.MetricIntegrationId).
		Execute()
	if err != nil && !util.StatusNotFound(httpResp) {
		return handleError(httpResp, err, "Error deleting metric integration")
	}
	return handler.ProgressEvent{
		OperationStatus: handler.Success,
		Message:         "Delete Complete",
	}
}

func HandleList(req *handler.Request, client *util.MongoDBClient, model *Model) handler.ProgressEvent {
	resp, httpResp, err := client.AtlasSDK.MetricIntegrationsAPI.
		ListGroupMetricIntegrationsWithParams(context.Background(), &admin.ListGroupMetricIntegrationsApiParams{GroupId: *model.ProjectId}).
		Execute()
	if err != nil {
		return handleError(httpResp, err, "Error listing metric integrations")
	}
	results := resp.GetResults()
	models := make([]any, 0, len(results))
	for i := range results {
		item := &Model{
			Profile:   model.Profile,
			ProjectId: model.ProjectId,
		}
		UpdateMetricIntegrationModel(item, &results[i])
		models = append(models, item)
	}
	return handler.ProgressEvent{
		OperationStatus: handler.Success,
		Message:         "List Complete",
		ResourceModels:  models,
	}
}

func handleError(response *http.Response, err error, message string) handler.ProgressEvent {
	return progressevent.GetFailedEventByResponse(fmt.Sprintf("%s: %v", message, err), response)
}

func failedEvent(message string, code types.HandlerErrorCode) *handler.ProgressEvent {
	event := progressevent.GetFailedEventByCode(message, string(code))
	return &event
}
