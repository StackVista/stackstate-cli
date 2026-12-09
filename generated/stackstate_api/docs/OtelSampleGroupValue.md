# OtelSampleGroupValue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Field** | **string** | Field name declared in by(...), even if its output column is renamed. | 
**Value** | [**OtelValue**](OtelValue.md) |  | 

## Methods

### NewOtelSampleGroupValue

`func NewOtelSampleGroupValue(field string, value OtelValue, ) *OtelSampleGroupValue`

NewOtelSampleGroupValue instantiates a new OtelSampleGroupValue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelSampleGroupValueWithDefaults

`func NewOtelSampleGroupValueWithDefaults() *OtelSampleGroupValue`

NewOtelSampleGroupValueWithDefaults instantiates a new OtelSampleGroupValue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetField

`func (o *OtelSampleGroupValue) GetField() string`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *OtelSampleGroupValue) GetFieldOk() (*string, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *OtelSampleGroupValue) SetField(v string)`

SetField sets Field field to given value.


### GetValue

`func (o *OtelSampleGroupValue) GetValue() OtelValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *OtelSampleGroupValue) GetValueOk() (*OtelValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *OtelSampleGroupValue) SetValue(v OtelValue)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


