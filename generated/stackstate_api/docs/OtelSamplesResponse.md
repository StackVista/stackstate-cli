# OtelSamplesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Diagnostics** | [**[]OtelQueryDiagnostic**](OtelQueryDiagnostic.md) |  | 
**Cost** | [**OtelQueryCost**](OtelQueryCost.md) |  | 
**Result** | [**OtelQueryRecords**](OtelQueryRecords.md) |  | 
**Truncated** | **bool** | The server count or byte limit omitted available records. The byte limit covers the serialized Records object, including column metadata and JSON escaping, and excludes the outer response envelope. Read-budget failures return an error. | 

## Methods

### NewOtelSamplesResponse

`func NewOtelSamplesResponse(diagnostics []OtelQueryDiagnostic, cost OtelQueryCost, result OtelQueryRecords, truncated bool, ) *OtelSamplesResponse`

NewOtelSamplesResponse instantiates a new OtelSamplesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelSamplesResponseWithDefaults

`func NewOtelSamplesResponseWithDefaults() *OtelSamplesResponse`

NewOtelSamplesResponseWithDefaults instantiates a new OtelSamplesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDiagnostics

`func (o *OtelSamplesResponse) GetDiagnostics() []OtelQueryDiagnostic`

GetDiagnostics returns the Diagnostics field if non-nil, zero value otherwise.

### GetDiagnosticsOk

`func (o *OtelSamplesResponse) GetDiagnosticsOk() (*[]OtelQueryDiagnostic, bool)`

GetDiagnosticsOk returns a tuple with the Diagnostics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiagnostics

`func (o *OtelSamplesResponse) SetDiagnostics(v []OtelQueryDiagnostic)`

SetDiagnostics sets Diagnostics field to given value.


### GetCost

`func (o *OtelSamplesResponse) GetCost() OtelQueryCost`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *OtelSamplesResponse) GetCostOk() (*OtelQueryCost, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *OtelSamplesResponse) SetCost(v OtelQueryCost)`

SetCost sets Cost field to given value.


### GetResult

`func (o *OtelSamplesResponse) GetResult() OtelQueryRecords`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OtelSamplesResponse) GetResultOk() (*OtelQueryRecords, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OtelSamplesResponse) SetResult(v OtelQueryRecords)`

SetResult sets Result field to given value.


### GetTruncated

`func (o *OtelSamplesResponse) GetTruncated() bool`

GetTruncated returns the Truncated field if non-nil, zero value otherwise.

### GetTruncatedOk

`func (o *OtelSamplesResponse) GetTruncatedOk() (*bool, bool)`

GetTruncatedOk returns a tuple with the Truncated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTruncated

`func (o *OtelSamplesResponse) SetTruncated(v bool)`

SetTruncated sets Truncated field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


