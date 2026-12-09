# OtelDurationValue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Nanos** | **string** | The duration in nanoseconds, in decimal; a string for the same reason as &#x60;OtelInt64Value&#x60;. | 

## Methods

### NewOtelDurationValue

`func NewOtelDurationValue(type_ string, nanos string, ) *OtelDurationValue`

NewOtelDurationValue instantiates a new OtelDurationValue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelDurationValueWithDefaults

`func NewOtelDurationValueWithDefaults() *OtelDurationValue`

NewOtelDurationValueWithDefaults instantiates a new OtelDurationValue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelDurationValue) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelDurationValue) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelDurationValue) SetType(v string)`

SetType sets Type field to given value.


### GetNanos

`func (o *OtelDurationValue) GetNanos() string`

GetNanos returns the Nanos field if non-nil, zero value otherwise.

### GetNanosOk

`func (o *OtelDurationValue) GetNanosOk() (*string, bool)`

GetNanosOk returns a tuple with the Nanos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNanos

`func (o *OtelDurationValue) SetNanos(v string)`

SetNanos sets Nanos field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


