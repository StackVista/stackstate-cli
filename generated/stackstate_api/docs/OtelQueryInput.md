# OtelQueryInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Start** | **int32** | Date/time representation in milliseconds since epoch (1970-01-01 00:00:00) | 
**End** | **int32** | Date/time representation in milliseconds since epoch (1970-01-01 00:00:00) | 
**At** | **int32** | Date/time representation in milliseconds since epoch (1970-01-01 00:00:00) | 
**StepNanos** | **string** | Positive Int64 decimal string giving the distance between evaluations in nanoseconds; independent of an explicit query lookback window. | 

## Methods

### NewOtelQueryInput

`func NewOtelQueryInput(type_ string, start int32, end int32, at int32, stepNanos string, ) *OtelQueryInput`

NewOtelQueryInput instantiates a new OtelQueryInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryInputWithDefaults

`func NewOtelQueryInputWithDefaults() *OtelQueryInput`

NewOtelQueryInputWithDefaults instantiates a new OtelQueryInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelQueryInput) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelQueryInput) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelQueryInput) SetType(v string)`

SetType sets Type field to given value.


### GetStart

`func (o *OtelQueryInput) GetStart() int32`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *OtelQueryInput) GetStartOk() (*int32, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *OtelQueryInput) SetStart(v int32)`

SetStart sets Start field to given value.


### GetEnd

`func (o *OtelQueryInput) GetEnd() int32`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *OtelQueryInput) GetEndOk() (*int32, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *OtelQueryInput) SetEnd(v int32)`

SetEnd sets End field to given value.


### GetAt

`func (o *OtelQueryInput) GetAt() int32`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *OtelQueryInput) GetAtOk() (*int32, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *OtelQueryInput) SetAt(v int32)`

SetAt sets At field to given value.


### GetStepNanos

`func (o *OtelQueryInput) GetStepNanos() string`

GetStepNanos returns the StepNanos field if non-nil, zero value otherwise.

### GetStepNanosOk

`func (o *OtelQueryInput) GetStepNanosOk() (*string, bool)`

GetStepNanosOk returns a tuple with the StepNanos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepNanos

`func (o *OtelQueryInput) SetStepNanos(v string)`

SetStepNanos sets StepNanos field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


