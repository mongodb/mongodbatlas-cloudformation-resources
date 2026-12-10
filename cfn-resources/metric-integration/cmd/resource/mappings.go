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
	"go.mongodb.org/atlas-sdk/v20250312029/admin"

	"github.com/mongodb/mongodbatlas-cloudformation-resources/util"
)

// NewMetricIntegrationCreateRequest leaves the auth pairing to Atlas, whose 400 maps to InvalidRequest.
func NewMetricIntegrationCreateRequest(model *Model) *admin.MetricIntegrationRequest {
	req := &admin.MetricIntegrationRequest{
		AggregationTemporality: util.SafeString(model.AggregationTemporality),
		AuthType:               util.SafeString(model.AuthType),
		Endpoint:               util.SafeString(model.Endpoint),
		IntegrationType:        util.SafeString(model.IntegrationType),
		ProviderType:           util.SafeString(model.ProviderType),
		MetricSelection:        model.MetricSelection,
	}
	if len(model.Headers) > 0 {
		req.Headers = toHeaders(model.Headers)
	}
	if model.Oauth != nil {
		req.Oauth = toOauthRequest(model.Oauth)
	}
	return req
}

func NewMetricIntegrationUpdateRequest(model *Model) *admin.MetricIntegrationUpdateRequest {
	req := &admin.MetricIntegrationUpdateRequest{
		AggregationTemporality: util.SafeString(model.AggregationTemporality),
		AuthType:               util.SafeString(model.AuthType),
		Endpoint:               util.SafeString(model.Endpoint),
		IntegrationType:        util.SafeString(model.IntegrationType),
		ProviderType:           util.SafeString(model.ProviderType),
		MetricSelection:        model.MetricSelection,
	}
	// Omit Headers when the model has none, so an OAUTH2 update sends no array; a HEADER update
	// must include them, since Atlas rejects one that drops them.
	if len(model.Headers) > 0 {
		req.Headers = toHeaders(model.Headers)
	}
	if model.Oauth != nil {
		req.Oauth = toOauthRequest(model.Oauth)
		// Atlas keeps the stored Scopes and TokenRequestParams when an update omits them, so send
		// empty ones to clear what the template no longer sets.
		if req.Oauth.Scopes == nil {
			req.Oauth.Scopes = &[]string{}
		}
		if req.Oauth.TokenRequestParams == nil {
			req.Oauth.TokenRequestParams = &map[string]string{}
		}
	}
	return req
}

func toHeaders(headers []Header) *[]admin.Header {
	out := make([]admin.Header, len(headers))
	for i := range headers {
		out[i] = admin.Header{
			Name:  util.SafeString(headers[i].Name),
			Value: util.SafeString(headers[i].Value),
		}
	}
	return &out
}

// toOauthRequest leaves ClientSecret unset when the model carries none, so Atlas keeps the
// stored secret. It omits a nil Scopes or TokenRequestParams, and the update request replaces
// those with empty ones.
func toOauthRequest(oauth *Oauth) *admin.OAuthConfigRequest {
	req := &admin.OAuthConfigRequest{
		ClientAuthMethod: util.SafeString(oauth.ClientAuthMethod),
		ClientId:         util.SafeString(oauth.ClientId),
		TokenEndpoint:    util.SafeString(oauth.TokenEndpoint),
	}
	if util.IsStringPresent(oauth.ClientSecret) {
		req.ClientSecret = oauth.ClientSecret
	}
	if oauth.Scopes != nil {
		req.Scopes = &oauth.Scopes
	}
	if oauth.TokenRequestParams != nil {
		req.TokenRequestParams = &oauth.TokenRequestParams
	}
	return req
}

// UpdateMetricIntegrationModel rebuilds the response-derived fields from the response. The
// write-only properties are never in the response, so they do not survive it.
func UpdateMetricIntegrationModel(model *Model, resp *admin.MetricIntegrationResponse) {
	// The model can arrive populated from a previous call, so the fields the response can carry
	// are reset first; otherwise a field Atlas no longer returns keeps its old value and hides
	// the drift. Headers is never in the response and is cleared before the model is returned.
	model.HeadersRedacted = nil
	model.Oauth = nil

	model.MetricIntegrationId = &resp.MetricIntegrationId
	model.IntegrationType = &resp.IntegrationType
	model.ProviderType = &resp.ProviderType
	model.AuthType = &resp.AuthType
	model.Endpoint = &resp.Endpoint
	model.AggregationTemporality = &resp.AggregationTemporality
	model.MetricSelection = resp.MetricSelection
	if resp.HeadersRedacted != nil {
		redacted := make([]RedactedHeader, len(*resp.HeadersRedacted))
		for i := range *resp.HeadersRedacted {
			redacted[i] = RedactedHeader{
				Name:  &(*resp.HeadersRedacted)[i].Name,
				Value: &(*resp.HeadersRedacted)[i].Value,
			}
		}
		model.HeadersRedacted = redacted
	}

	if resp.Oauth == nil {
		return
	}
	model.Oauth = &Oauth{}
	model.Oauth.ClientAuthMethod = &resp.Oauth.ClientAuthMethod
	model.Oauth.ClientId = &resp.Oauth.ClientId
	model.Oauth.TokenEndpoint = &resp.Oauth.TokenEndpoint
	if resp.Oauth.Scopes != nil {
		model.Oauth.Scopes = *resp.Oauth.Scopes
	}
	if resp.Oauth.TokenRequestParams != nil {
		model.Oauth.TokenRequestParams = *resp.Oauth.TokenRequestParams
	}
	if resp.Oauth.SigningKeyInfo == nil {
		return
	}
	signingKeyInfo := &SigningKeyInfo{
		Algorithm: resp.Oauth.SigningKeyInfo.Algorithm,
		JwksUri:   resp.Oauth.SigningKeyInfo.JwksUri,
		Kid:       resp.Oauth.SigningKeyInfo.Kid,
	}
	if resp.Oauth.SigningKeyInfo.CreatedAt != nil {
		createdAt := util.TimeToString(*resp.Oauth.SigningKeyInfo.CreatedAt)
		signingKeyInfo.CreatedAt = &createdAt
	}
	model.Oauth.SigningKeyInfo = signingKeyInfo
}
