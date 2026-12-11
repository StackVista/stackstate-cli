# OtelQueryResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Diagnostics** | [**[]OtelQueryDiagnostic**](OtelQueryDiagnostic.md) |  | 
**Cost** | [**OtelQueryCost**](OtelQueryCost.md) |  | 
**Result** | [**OtelQueryResult**](OtelQueryResult.md) |  | 
**LinkedSpanResolution** | Pointer to [**OtelLinkedSpanResolution**](OtelLinkedSpanResolution.md) |  | [optional] 

## Methods

### NewOtelQueryResponse

`func NewOtelQueryResponse(diagnostics []OtelQueryDiagnostic, cost OtelQueryCost, result OtelQueryResult, ) *OtelQueryResponse`

NewOtelQueryResponse instantiates a new OtelQueryResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryResponseWithDefaults

`func NewOtelQueryResponseWithDefaults() *OtelQueryResponse`

NewOtelQueryResponseWithDefaults instantiates a new OtelQueryResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDiagnostics

`func (o *OtelQueryResponse) GetDiagnostics() []OtelQueryDiagnostic`

GetDiagnostics returns the Diagnostics field if non-nil, zero value otherwise.

### GetDiagnosticsOk

`func (o *OtelQueryResponse) GetDiagnosticsOk() (*[]OtelQueryDiagnostic, bool)`

GetDiagnosticsOk returns a tuple with the Diagnostics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiagnostics

`func (o *OtelQueryResponse) SetDiagnostics(v []OtelQueryDiagnostic)`

SetDiagnostics sets Diagnostics field to given value.


### GetCost

`func (o *OtelQueryResponse) GetCost() OtelQueryCost`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *OtelQueryResponse) GetCostOk() (*OtelQueryCost, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *OtelQueryResponse) SetCost(v OtelQueryCost)`

SetCost sets Cost field to given value.


### GetResult

`func (o *OtelQueryResponse) GetResult() OtelQueryResult`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OtelQueryResponse) GetResultOk() (*OtelQueryResult, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OtelQueryResponse) SetResult(v OtelQueryResult)`

SetResult sets Result field to given value.


### GetLinkedSpanResolution

`func (o *OtelQueryResponse) GetLinkedSpanResolution() OtelLinkedSpanResolution`

GetLinkedSpanResolution returns the LinkedSpanResolution field if non-nil, zero value otherwise.

### GetLinkedSpanResolutionOk

`func (o *OtelQueryResponse) GetLinkedSpanResolutionOk() (*OtelLinkedSpanResolution, bool)`

GetLinkedSpanResolutionOk returns a tuple with the LinkedSpanResolution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkedSpanResolution

`func (o *OtelQueryResponse) SetLinkedSpanResolution(v OtelLinkedSpanResolution)`

SetLinkedSpanResolution sets LinkedSpanResolution field to given value.

### HasLinkedSpanResolution

`func (o *OtelQueryResponse) HasLinkedSpanResolution() bool`

HasLinkedSpanResolution returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


