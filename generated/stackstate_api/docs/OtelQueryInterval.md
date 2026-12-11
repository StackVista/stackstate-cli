# OtelQueryInterval

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Start** | **int32** | Date/time representation in milliseconds since epoch (1970-01-01 00:00:00) | 
**End** | **int32** | Date/time representation in milliseconds since epoch (1970-01-01 00:00:00) | 

## Methods

### NewOtelQueryInterval

`func NewOtelQueryInterval(type_ string, start int32, end int32, ) *OtelQueryInterval`

NewOtelQueryInterval instantiates a new OtelQueryInterval object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryIntervalWithDefaults

`func NewOtelQueryIntervalWithDefaults() *OtelQueryInterval`

NewOtelQueryIntervalWithDefaults instantiates a new OtelQueryInterval object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelQueryInterval) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelQueryInterval) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelQueryInterval) SetType(v string)`

SetType sets Type field to given value.


### GetStart

`func (o *OtelQueryInterval) GetStart() int32`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *OtelQueryInterval) GetStartOk() (*int32, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *OtelQueryInterval) SetStart(v int32)`

SetStart sets Start field to given value.


### GetEnd

`func (o *OtelQueryInterval) GetEnd() int32`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *OtelQueryInterval) GetEndOk() (*int32, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *OtelQueryInterval) SetEnd(v int32)`

SetEnd sets End field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


