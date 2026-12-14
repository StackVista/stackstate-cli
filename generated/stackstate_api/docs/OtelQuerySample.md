# OtelQuerySample

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**At** | [**InstantNanoPrecision**](InstantNanoPrecision.md) |  | 
**Value** | [**OtelValue**](OtelValue.md) |  | 

## Methods

### NewOtelQuerySample

`func NewOtelQuerySample(at InstantNanoPrecision, value OtelValue, ) *OtelQuerySample`

NewOtelQuerySample instantiates a new OtelQuerySample object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQuerySampleWithDefaults

`func NewOtelQuerySampleWithDefaults() *OtelQuerySample`

NewOtelQuerySampleWithDefaults instantiates a new OtelQuerySample object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAt

`func (o *OtelQuerySample) GetAt() InstantNanoPrecision`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *OtelQuerySample) GetAtOk() (*InstantNanoPrecision, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *OtelQuerySample) SetAt(v InstantNanoPrecision)`

SetAt sets At field to given value.


### GetValue

`func (o *OtelQuerySample) GetValue() OtelValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *OtelQuerySample) GetValueOk() (*OtelValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *OtelQuerySample) SetValue(v OtelValue)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


