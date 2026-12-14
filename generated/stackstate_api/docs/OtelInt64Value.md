# OtelInt64Value

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Value** | **string** | A 64-bit integer in decimal. A string because JavaScript numbers are exact only up to 2^53. | 

## Methods

### NewOtelInt64Value

`func NewOtelInt64Value(type_ string, value string, ) *OtelInt64Value`

NewOtelInt64Value instantiates a new OtelInt64Value object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelInt64ValueWithDefaults

`func NewOtelInt64ValueWithDefaults() *OtelInt64Value`

NewOtelInt64ValueWithDefaults instantiates a new OtelInt64Value object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelInt64Value) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelInt64Value) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelInt64Value) SetType(v string)`

SetType sets Type field to given value.


### GetValue

`func (o *OtelInt64Value) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *OtelInt64Value) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *OtelInt64Value) SetValue(v string)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


