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

func HandleCreate(client *util.MongoDBClient, model *Model) handler.ProgressEvent {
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
	clearWriteOnly(model)
	return handler.ProgressEvent{
		OperationStatus: handler.Success,
		Message:         "Create Complete",
		ResourceModel:   model,
	}
}

func HandleRead(client *util.MongoDBClient, model *Model) handler.ProgressEvent {
	resp, httpResp, err := client.AtlasSDK.MetricIntegrationsAPI.
		GetGroupMetricIntegration(context.Background(), *model.ProjectId, *model.MetricIntegrationId).
		Execute()
	if err != nil {
		return handleError(httpResp, err, "Error reading metric integration")
	}
	UpdateMetricIntegrationModel(model, resp)
	clearWriteOnly(model)
	return handler.ProgressEvent{
		OperationStatus: handler.Success,
		Message:         "Read Complete",
		ResourceModel:   model,
	}
}

func HandleUpdate(client *util.MongoDBClient, model *Model) handler.ProgressEvent {
	resp, httpResp, err := client.AtlasSDK.MetricIntegrationsAPI.
		UpdateGroupMetricIntegration(context.Background(), *model.ProjectId, *model.MetricIntegrationId, NewMetricIntegrationUpdateRequest(model)).
		Execute()
	if err != nil {
		return handleError(httpResp, err, "Error updating metric integration")
	}
	UpdateMetricIntegrationModel(model, resp)
	clearWriteOnly(model)
	return handler.ProgressEvent{
		OperationStatus: handler.Success,
		Message:         "Update Complete",
		ResourceModel:   model,
	}
}

func HandleDelete(client *util.MongoDBClient, model *Model) handler.ProgressEvent {
	httpResp, err := client.AtlasSDK.MetricIntegrationsAPI.
		DeleteGroupMetricIntegration(context.Background(), *model.ProjectId, *model.MetricIntegrationId).
		Execute()
	if err != nil {
		// A missing integration is a 404, which the shared mapping reports as NotFound.
		return handleError(httpResp, err, "Error deleting metric integration")
	}
	return handler.ProgressEvent{
		OperationStatus: handler.Success,
		Message:         "Delete Complete",
	}
}

func HandleList(client *util.MongoDBClient, model *Model) handler.ProgressEvent {
	params := &admin.ListGroupMetricIntegrationsApiParams{GroupId: *model.ProjectId}
	// Both filters are optional, so send them only when the caller set them.
	if util.IsStringPresent(model.IntegrationType) {
		params.IntegrationType = model.IntegrationType
	}
	if util.IsStringPresent(model.ProviderType) {
		params.ProviderType = model.ProviderType
	}
	resp, httpResp, err := client.AtlasSDK.MetricIntegrationsAPI.
		ListGroupMetricIntegrationsWithParams(context.Background(), params).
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

// clearWriteOnly drops the write-only properties, which the contract suite rejects in a response.
func clearWriteOnly(model *Model) {
	model.Headers = nil
	if model.Oauth != nil {
		model.Oauth.ClientSecret = nil
	}
}

func handleError(response *http.Response, err error, message string) handler.ProgressEvent {
	return progressevent.GetFailedEventByResponse(fmt.Sprintf("%s: %v", message, err), response)
}
