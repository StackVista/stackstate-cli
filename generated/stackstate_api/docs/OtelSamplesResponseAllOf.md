# OtelSamplesResponseAllOf

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Result** | [**OtelQueryRecords**](OtelQueryRecords.md) |  | 
**Truncated** | **bool** | The server count or byte limit omitted available records. The byte limit covers the serialized Records object, including column metadata and JSON escaping, and excludes the outer response envelope. Read-budget failures return an error. | 

## Methods

### NewOtelSamplesResponseAllOf

`func NewOtelSamplesResponseAllOf(result OtelQueryRecords, truncated bool, ) *OtelSamplesResponseAllOf`

NewOtelSamplesResponseAllOf instantiates a new OtelSamplesResponseAllOf object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelSamplesResponseAllOfWithDefaults

`func NewOtelSamplesResponseAllOfWithDefaults() *OtelSamplesResponseAllOf`

NewOtelSamplesResponseAllOfWithDefaults instantiates a new OtelSamplesResponseAllOf object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResult

`func (o *OtelSamplesResponseAllOf) GetResult() OtelQueryRecords`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OtelSamplesResponseAllOf) GetResultOk() (*OtelQueryRecords, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OtelSamplesResponseAllOf) SetResult(v OtelQueryRecords)`

SetResult sets Result field to given value.


### GetTruncated

`func (o *OtelSamplesResponseAllOf) GetTruncated() bool`

GetTruncated returns the Truncated field if non-nil, zero value otherwise.

### GetTruncatedOk

`func (o *OtelSamplesResponseAllOf) GetTruncatedOk() (*bool, bool)`

GetTruncatedOk returns a tuple with the Truncated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTruncated

`func (o *OtelSamplesResponseAllOf) SetTruncated(v bool)`

SetTruncated sets Truncated field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


