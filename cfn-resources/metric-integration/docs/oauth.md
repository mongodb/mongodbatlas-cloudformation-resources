# MongoDB::Atlas::MetricIntegration Oauth

OAuth 2.0 client credentials configuration. Required when AuthType is `OAUTH2`. Secrets are never returned.

## Syntax

To declare this entity in your AWS CloudFormation template, use the following syntax:

### JSON

<pre>
{
    "<a href="#clientauthmethod" title="ClientAuthMethod">ClientAuthMethod</a>" : <i>String</i>,
    "<a href="#clientid" title="ClientId">ClientId</a>" : <i>String</i>,
    "<a href="#clientsecret" title="ClientSecret">ClientSecret</a>" : <i>String</i>,
    "<a href="#tokenendpoint" title="TokenEndpoint">TokenEndpoint</a>" : <i>String</i>,
    "<a href="#scopes" title="Scopes">Scopes</a>" : <i>[ String, ... ]</i>,
    "<a href="#tokenrequestparams" title="TokenRequestParams">TokenRequestParams</a>" : <i><a href="oauth-tokenrequestparams.md">TokenRequestParams</a></i>,
    "<a href="#signingkeyinfo" title="SigningKeyInfo">SigningKeyInfo</a>" : <i><a href="signingkeyinfo.md">SigningKeyInfo</a></i>
}
</pre>

### YAML

<pre>
<a href="#clientauthmethod" title="ClientAuthMethod">ClientAuthMethod</a>: <i>String</i>
<a href="#clientid" title="ClientId">ClientId</a>: <i>String</i>
<a href="#clientsecret" title="ClientSecret">ClientSecret</a>: <i>String</i>
<a href="#tokenendpoint" title="TokenEndpoint">TokenEndpoint</a>: <i>String</i>
<a href="#scopes" title="Scopes">Scopes</a>: <i>
      - String</i>
<a href="#tokenrequestparams" title="TokenRequestParams">TokenRequestParams</a>: <i><a href="oauth-tokenrequestparams.md">TokenRequestParams</a></i>
<a href="#signingkeyinfo" title="SigningKeyInfo">SigningKeyInfo</a>: <i><a href="signingkeyinfo.md">SigningKeyInfo</a></i>
</pre>

## Properties

#### ClientAuthMethod

How the client authenticates to the token endpoint. `CLIENT_SECRET` sends a shared secret. `PRIVATE_KEY_JWT` signs a client assertion with an Atlas-generated, Atlas-managed key. Register the returned JWKS URL with your identity provider.

_Required_: Yes

_Type_: String

_Allowed Values_: <code>CLIENT_SECRET</code> | <code>PRIVATE_KEY_JWT</code>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### ClientId

OAuth 2.0 client identifier registered with the token endpoint.

_Required_: Yes

_Type_: String

_Maximum Length_: <code>2048</code>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### ClientSecret

Shared client secret. Required when ClientAuthMethod is `CLIENT_SECRET`, and rejected for `PRIVATE_KEY_JWT`. Encrypted at rest and never returned.

_Required_: No

_Type_: String

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### TokenEndpoint

OAuth 2.0 token endpoint URL. Must use HTTPS.

_Required_: Yes

_Type_: String

_Maximum Length_: <code>2048</code>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### Scopes

Optional OAuth 2.0 scopes requested on the token, sent as a space delimited `scope` parameter. Applies to both client authentication methods.

_Required_: No

_Type_: List of String

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### TokenRequestParams

Optional provider-specific parameters added to the token request, for example a resource indicator. Applies to both client authentication methods.

_Required_: No

_Type_: <a href="oauth-tokenrequestparams.md">TokenRequestParams</a>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### SigningKeyInfo

Read-only metadata for the Atlas-managed signing key used by `PRIVATE_KEY_JWT`. Present only for that method. Register the JwksUri with your identity provider. Atlas rotates the underlying key without changing this URL.

_Required_: No

_Type_: <a href="signingkeyinfo.md">SigningKeyInfo</a>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

