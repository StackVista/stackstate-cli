# \SilencingRuleApi

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateSilencingRule**](SilencingRuleApi.md#CreateSilencingRule) | **Post** /silencing-rules | Create a silencing rule
[**DeleteSilencingRule**](SilencingRuleApi.md#DeleteSilencingRule) | **Delete** /silencing-rules/{identifier} | Delete a silencing rule
[**GetAllSilencingRules**](SilencingRuleApi.md#GetAllSilencingRules) | **Get** /silencing-rules | List silencing rules



## CreateSilencingRule

> SilencingRule CreateSilencingRule(ctx).CreateSilencingRule(createSilencingRule).Execute()

Create a silencing rule



### Example

```go
package main

import (
    "context"
    "fmt"
    "os"
    openapiclient "./openapi"
)

func main() {
    createSilencingRule := *openapiclient.NewCreateSilencingRule("Note_example", openapiclient.SilencingRuleSelector{MonitorCheckStateSelector: openapiclient.NewMonitorCheckStateSelector("Type_example", "CheckStateIdentifier_example")}) // CreateSilencingRule | 

    configuration := openapiclient.NewConfiguration()
    apiClient := openapiclient.NewAPIClient(configuration)
    resp, r, err := apiClient.SilencingRuleApi.CreateSilencingRule(context.Background()).CreateSilencingRule(createSilencingRule).Execute()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `SilencingRuleApi.CreateSilencingRule``: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    // response from `CreateSilencingRule`: SilencingRule
    fmt.Fprintf(os.Stdout, "Response from `SilencingRuleApi.CreateSilencingRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateSilencingRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createSilencingRule** | [**CreateSilencingRule**](CreateSilencingRule.md) |  | 

### Return type

[**SilencingRule**](SilencingRule.md)

### Authorization

[ApiToken](../README.md#ApiToken), [ServiceBearer](../README.md#ServiceBearer), [ServiceToken](../README.md#ServiceToken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteSilencingRule

> DeleteSilencingRule(ctx, identifier).Execute()

Delete a silencing rule



### Example

```go
package main

import (
    "context"
    "fmt"
    "os"
    openapiclient "./openapi"
)

func main() {
    identifier := "identifier_example" // string | The unique identifier (URN) of the silencing rule

    configuration := openapiclient.NewConfiguration()
    apiClient := openapiclient.NewAPIClient(configuration)
    resp, r, err := apiClient.SilencingRuleApi.DeleteSilencingRule(context.Background(), identifier).Execute()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `SilencingRuleApi.DeleteSilencingRule``: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**identifier** | **string** | The unique identifier (URN) of the silencing rule | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSilencingRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[ApiToken](../README.md#ApiToken), [ServiceBearer](../README.md#ServiceBearer), [ServiceToken](../README.md#ServiceToken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAllSilencingRules

> SilencingRuleList GetAllSilencingRules(ctx).Execute()

List silencing rules



### Example

```go
package main

import (
    "context"
    "fmt"
    "os"
    openapiclient "./openapi"
)

func main() {

    configuration := openapiclient.NewConfiguration()
    apiClient := openapiclient.NewAPIClient(configuration)
    resp, r, err := apiClient.SilencingRuleApi.GetAllSilencingRules(context.Background()).Execute()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `SilencingRuleApi.GetAllSilencingRules``: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    // response from `GetAllSilencingRules`: SilencingRuleList
    fmt.Fprintf(os.Stdout, "Response from `SilencingRuleApi.GetAllSilencingRules`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetAllSilencingRulesRequest struct via the builder pattern


### Return type

[**SilencingRuleList**](SilencingRuleList.md)

### Authorization

[ApiToken](../README.md#ApiToken), [ServiceBearer](../README.md#ServiceBearer), [ServiceToken](../README.md#ServiceToken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

