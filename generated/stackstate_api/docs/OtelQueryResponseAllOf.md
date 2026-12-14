# OtelQueryResponseAllOf

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Result** | [**OtelQueryResult**](OtelQueryResult.md) |  | 
**LinkedSpanResolution** | Pointer to [**OtelLinkedSpanResolution**](OtelLinkedSpanResolution.md) |  | [optional] 

## Methods

### NewOtelQueryResponseAllOf

`func NewOtelQueryResponseAllOf(result OtelQueryResult, ) *OtelQueryResponseAllOf`

NewOtelQueryResponseAllOf instantiates a new OtelQueryResponseAllOf object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryResponseAllOfWithDefaults

`func NewOtelQueryResponseAllOfWithDefaults() *OtelQueryResponseAllOf`

NewOtelQueryResponseAllOfWithDefaults instantiates a new OtelQueryResponseAllOf object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResult

`func (o *OtelQueryResponseAllOf) GetResult() OtelQueryResult`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OtelQueryResponseAllOf) GetResultOk() (*OtelQueryResult, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OtelQueryResponseAllOf) SetResult(v OtelQueryResult)`

SetResult sets Result field to given value.


### GetLinkedSpanResolution

`func (o *OtelQueryResponseAllOf) GetLinkedSpanResolution() OtelLinkedSpanResolution`

GetLinkedSpanResolution returns the LinkedSpanResolution field if non-nil, zero value otherwise.

### GetLinkedSpanResolutionOk

`func (o *OtelQueryResponseAllOf) GetLinkedSpanResolutionOk() (*OtelLinkedSpanResolution, bool)`

GetLinkedSpanResolutionOk returns a tuple with the LinkedSpanResolution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkedSpanResolution

`func (o *OtelQueryResponseAllOf) SetLinkedSpanResolution(v OtelLinkedSpanResolution)`

SetLinkedSpanResolution sets LinkedSpanResolution field to given value.

### HasLinkedSpanResolution

`func (o *OtelQueryResponseAllOf) HasLinkedSpanResolution() bool`

HasLinkedSpanResolution returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


