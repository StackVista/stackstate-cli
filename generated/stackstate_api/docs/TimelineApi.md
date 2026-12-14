# \TimelineApi

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetTimelineSummary**](TimelineApi.md#GetTimelineSummary) | **Post** /timeline/summary | Timeline summary



## GetTimelineSummary

> TimelineSummary GetTimelineSummary(ctx).TimelineSummaryRequest(timelineSummaryRequest).XStsTimeMode(xStsTimeMode).XStsClientTime(xStsClientTime).Execute()

Timeline summary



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
    timelineSummaryRequest := *openapiclient.NewTimelineSummaryRequest(openapiclient.TimelineSummaryRequest_arguments{ComponentViewArguments: openapiclient.NewComponentViewArguments("Type_example", "ComponentIdentifier_example")}, int32(123), int32(123)) // TimelineSummaryRequest | Request for event summary and aggregated health over time
    xStsTimeMode := "xStsTimeMode_example" // string | The UI's timeframe mode. `live` answers with the latest topology the server has, and ignores the topology time in the request. `past` reads the topology exactly at the requested time, which is then required. Without the header the request is handled as before: an exact read when it has a topology time, the latest topology when it doesn't. Any other value is rejected with a 400.  (optional)
    xStsClientTime := int64(789) // int64 | The client's clock in milliseconds since epoch when it sent the request. The server only uses it to report clock skew, and ignores it when it is not an integer.  (optional)

    configuration := openapiclient.NewConfiguration()
    apiClient := openapiclient.NewAPIClient(configuration)
    resp, r, err := apiClient.TimelineApi.GetTimelineSummary(context.Background()).TimelineSummaryRequest(timelineSummaryRequest).XStsTimeMode(xStsTimeMode).XStsClientTime(xStsClientTime).Execute()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `TimelineApi.GetTimelineSummary``: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    // response from `GetTimelineSummary`: TimelineSummary
    fmt.Fprintf(os.Stdout, "Response from `TimelineApi.GetTimelineSummary`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetTimelineSummaryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **timelineSummaryRequest** | [**TimelineSummaryRequest**](TimelineSummaryRequest.md) | Request for event summary and aggregated health over time | 
 **xStsTimeMode** | **string** | The UI&#39;s timeframe mode. &#x60;live&#x60; answers with the latest topology the server has, and ignores the topology time in the request. &#x60;past&#x60; reads the topology exactly at the requested time, which is then required. Without the header the request is handled as before: an exact read when it has a topology time, the latest topology when it doesn&#39;t. Any other value is rejected with a 400.  | 
 **xStsClientTime** | **int64** | The client&#39;s clock in milliseconds since epoch when it sent the request. The server only uses it to report clock skew, and ignores it when it is not an integer.  | 

### Return type

[**TimelineSummary**](TimelineSummary.md)

### Authorization

[ApiToken](../README.md#ApiToken), [ServiceBearer](../README.md#ServiceBearer), [ServiceToken](../README.md#ServiceToken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

