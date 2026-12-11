# OtelStructuredValue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Json** | **string** | The value as OTLP JSON AnyValue, for example &#x60;{\&quot;arrayValue\&quot;:{\&quot;values\&quot;:[{\&quot;intValue\&quot;:\&quot;1\&quot;}]}}&#x60;. | 

## Methods

### NewOtelStructuredValue

`func NewOtelStructuredValue(type_ string, json string, ) *OtelStructuredValue`

NewOtelStructuredValue instantiates a new OtelStructuredValue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelStructuredValueWithDefaults

`func NewOtelStructuredValueWithDefaults() *OtelStructuredValue`

NewOtelStructuredValueWithDefaults instantiates a new OtelStructuredValue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelStructuredValue) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelStructuredValue) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelStructuredValue) SetType(v string)`

SetType sets Type field to given value.


### GetJson

`func (o *OtelStructuredValue) GetJson() string`

GetJson returns the Json field if non-nil, zero value otherwise.

### GetJsonOk

`func (o *OtelStructuredValue) GetJsonOk() (*string, bool)`

GetJsonOk returns a tuple with the Json field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJson

`func (o *OtelStructuredValue) SetJson(v string)`

SetJson sets Json field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


