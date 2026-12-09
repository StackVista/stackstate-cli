# \SnapshotApi

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**QuerySnapshot**](SnapshotApi.md#QuerySnapshot) | **Post** /snapshot | Query topology snapshot



## QuerySnapshot

> QuerySnapshotResult QuerySnapshot(ctx).ViewSnapshotRequest(viewSnapshotRequest).TimeoutMs(timeoutMs).XStsTimeMode(xStsTimeMode).XStsClientTime(xStsClientTime).Execute()

Query topology snapshot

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
    viewSnapshotRequest := *openapiclient.NewViewSnapshotRequest("Query_example", "0.0.1", *openapiclient.NewQueryMetadata(false, false, int64(123), false, false, false, false, false, false, false)) // ViewSnapshotRequest | Request body for querying a topology snapshot
    timeoutMs := int64(789) // int64 | Query timeout in milliseconds (optional) (default to 30000)
    xStsTimeMode := "xStsTimeMode_example" // string | The UI's timeframe mode. `live` answers with the latest topology the server has, and ignores the topology time in the request. `past` reads the topology exactly at the requested time, which is then required. Without the header the request is handled as before: an exact read when it has a topology time, the latest topology when it doesn't. Any other value is rejected with a 400.  (optional)
    xStsClientTime := int64(789) // int64 | The client's clock in milliseconds since epoch when it sent the request. The server only uses it to report clock skew, and ignores it when it is not an integer.  (optional)

    configuration := openapiclient.NewConfiguration()
    apiClient := openapiclient.NewAPIClient(configuration)
    resp, r, err := apiClient.SnapshotApi.QuerySnapshot(context.Background()).ViewSnapshotRequest(viewSnapshotRequest).TimeoutMs(timeoutMs).XStsTimeMode(xStsTimeMode).XStsClientTime(xStsClientTime).Execute()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `SnapshotApi.QuerySnapshot``: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    // response from `QuerySnapshot`: QuerySnapshotResult
    fmt.Fprintf(os.Stdout, "Response from `SnapshotApi.QuerySnapshot`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiQuerySnapshotRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **viewSnapshotRequest** | [**ViewSnapshotRequest**](ViewSnapshotRequest.md) | Request body for querying a topology snapshot | 
 **timeoutMs** | **int64** | Query timeout in milliseconds | [default to 30000]
 **xStsTimeMode** | **string** | The UI&#39;s timeframe mode. &#x60;live&#x60; answers with the latest topology the server has, and ignores the topology time in the request. &#x60;past&#x60; reads the topology exactly at the requested time, which is then required. Without the header the request is handled as before: an exact read when it has a topology time, the latest topology when it doesn&#39;t. Any other value is rejected with a 400.  | 
 **xStsClientTime** | **int64** | The client&#39;s clock in milliseconds since epoch when it sent the request. The server only uses it to report clock skew, and ignores it when it is not an integer.  | 

### Return type

[**QuerySnapshotResult**](QuerySnapshotResult.md)

### Authorization

[ApiToken](../README.md#ApiToken), [ServiceBearer](../README.md#ServiceBearer), [ServiceToken](../README.md#ServiceToken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

