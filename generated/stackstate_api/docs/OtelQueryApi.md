# \OtelQueryApi

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**QueryLogs**](OtelQueryApi.md#QueryLogs) | **Post** /logs/query | Query logs
[**QueryLogsRange**](OtelQueryApi.md#QueryLogsRange) | **Post** /logs/query_range | Query log series over a range
[**SampleLogs**](OtelQueryApi.md#SampleLogs) | **Post** /logs/samples | Retrieve contributing log samples



## QueryLogs

> OtelQueryResponse QueryLogs(ctx).OtelQueryRequest(otelQueryRequest).Execute()

Query logs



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
    otelQueryRequest := *openapiclient.NewOtelQueryRequest("Query_example", openapiclient.OtelQueryInput{OtelQueryEvaluationTime: openapiclient.NewOtelQueryEvaluationTime("Type_example", int32(123))}) // OtelQueryRequest | The query and how to evaluate it

    configuration := openapiclient.NewConfiguration()
    apiClient := openapiclient.NewAPIClient(configuration)
    resp, r, err := apiClient.OtelQueryApi.QueryLogs(context.Background()).OtelQueryRequest(otelQueryRequest).Execute()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `OtelQueryApi.QueryLogs``: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    // response from `QueryLogs`: OtelQueryResponse
    fmt.Fprintf(os.Stdout, "Response from `OtelQueryApi.QueryLogs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiQueryLogsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **otelQueryRequest** | [**OtelQueryRequest**](OtelQueryRequest.md) | The query and how to evaluate it | 

### Return type

[**OtelQueryResponse**](OtelQueryResponse.md)

### Authorization

[ApiToken](../README.md#ApiToken), [ServiceBearer](../README.md#ServiceBearer), [ServiceToken](../README.md#ServiceToken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## QueryLogsRange

> OtelQueryResponse QueryLogsRange(ctx).OtelQueryRequest(otelQueryRequest).Execute()

Query log series over a range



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
    otelQueryRequest := *openapiclient.NewOtelQueryRequest("Query_example", openapiclient.OtelQueryInput{OtelQueryEvaluationTime: openapiclient.NewOtelQueryEvaluationTime("Type_example", int32(123))}) // OtelQueryRequest | The query and how to evaluate it

    configuration := openapiclient.NewConfiguration()
    apiClient := openapiclient.NewAPIClient(configuration)
    resp, r, err := apiClient.OtelQueryApi.QueryLogsRange(context.Background()).OtelQueryRequest(otelQueryRequest).Execute()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `OtelQueryApi.QueryLogsRange``: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    // response from `QueryLogsRange`: OtelQueryResponse
    fmt.Fprintf(os.Stdout, "Response from `OtelQueryApi.QueryLogsRange`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiQueryLogsRangeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **otelQueryRequest** | [**OtelQueryRequest**](OtelQueryRequest.md) | The query and how to evaluate it | 

### Return type

[**OtelQueryResponse**](OtelQueryResponse.md)

### Authorization

[ApiToken](../README.md#ApiToken), [ServiceBearer](../README.md#ServiceBearer), [ServiceToken](../README.md#ServiceToken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SampleLogs

> OtelSamplesResponse SampleLogs(ctx).OtelSamplesRequest(otelSamplesRequest).Execute()

Retrieve contributing log samples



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
    otelSamplesRequest := *openapiclient.NewOtelSamplesRequest("Query_example", openapiclient.OtelQueryInput{OtelQueryEvaluationTime: openapiclient.NewOtelQueryEvaluationTime("Type_example", int32(123))}, *openapiclient.NewOtelSampleTarget("Measure_example", []openapiclient.OtelSampleGroupValue{*openapiclient.NewOtelSampleGroupValue("Field_example", openapiclient.OtelValue{OtelBoolValue: openapiclient.NewOtelBoolValue("Type_example", false)})}), int32(123)) // OtelSamplesRequest | 

    configuration := openapiclient.NewConfiguration()
    apiClient := openapiclient.NewAPIClient(configuration)
    resp, r, err := apiClient.OtelQueryApi.SampleLogs(context.Background()).OtelSamplesRequest(otelSamplesRequest).Execute()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `OtelQueryApi.SampleLogs``: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    // response from `SampleLogs`: OtelSamplesResponse
    fmt.Fprintf(os.Stdout, "Response from `OtelQueryApi.SampleLogs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSampleLogsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **otelSamplesRequest** | [**OtelSamplesRequest**](OtelSamplesRequest.md) |  | 

### Return type

[**OtelSamplesResponse**](OtelSamplesResponse.md)

### Authorization

[ApiToken](../README.md#ApiToken), [ServiceBearer](../README.md#ServiceBearer), [ServiceToken](../README.md#ServiceToken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

