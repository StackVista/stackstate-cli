# OtelQueryRange

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Start** | **int32** | Date/time representation in milliseconds since epoch (1970-01-01 00:00:00) | 
**End** | **int32** | Date/time representation in milliseconds since epoch (1970-01-01 00:00:00) | 
**StepNanos** | **string** | Positive Int64 decimal string giving the distance between evaluations in nanoseconds; independent of an explicit query lookback window. | 

## Methods

### NewOtelQueryRange

`func NewOtelQueryRange(type_ string, start int32, end int32, stepNanos string, ) *OtelQueryRange`

NewOtelQueryRange instantiates a new OtelQueryRange object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryRangeWithDefaults

`func NewOtelQueryRangeWithDefaults() *OtelQueryRange`

NewOtelQueryRangeWithDefaults instantiates a new OtelQueryRange object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelQueryRange) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelQueryRange) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelQueryRange) SetType(v string)`

SetType sets Type field to given value.


### GetStart

`func (o *OtelQueryRange) GetStart() int32`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *OtelQueryRange) GetStartOk() (*int32, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *OtelQueryRange) SetStart(v int32)`

SetStart sets Start field to given value.


### GetEnd

`func (o *OtelQueryRange) GetEnd() int32`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *OtelQueryRange) GetEndOk() (*int32, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *OtelQueryRange) SetEnd(v int32)`

SetEnd sets End field to given value.


### GetStepNanos

`func (o *OtelQueryRange) GetStepNanos() string`

GetStepNanos returns the StepNanos field if non-nil, zero value otherwise.

### GetStepNanosOk

`func (o *OtelQueryRange) GetStepNanosOk() (*string, bool)`

GetStepNanosOk returns a tuple with the StepNanos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepNanos

`func (o *OtelQueryRange) SetStepNanos(v string)`

SetStepNanos sets StepNanos field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


