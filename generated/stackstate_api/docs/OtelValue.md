# OtelValue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Value** | [**InstantNanoPrecision**](InstantNanoPrecision.md) |  | 
**Nanos** | **string** | The duration in nanoseconds, in decimal; a string for the same reason as &#x60;OtelInt64Value&#x60;. | 
**Unit** | **string** |  | 
**TotalValidCount** | **string** | The sum of all bucket counts, as a decimal integer. | 
**Buckets** | [**[]OtelHistogramBucket**](OtelHistogramBucket.md) |  | 
**Json** | **string** | The value as OTLP JSON AnyValue, for example &#x60;{\&quot;arrayValue\&quot;:{\&quot;values\&quot;:[{\&quot;intValue\&quot;:\&quot;1\&quot;}]}}&#x60;. | 

## Methods

### NewOtelValue

`func NewOtelValue(type_ string, value InstantNanoPrecision, nanos string, unit string, totalValidCount string, buckets []OtelHistogramBucket, json string, ) *OtelValue`

NewOtelValue instantiates a new OtelValue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelValueWithDefaults

`func NewOtelValueWithDefaults() *OtelValue`

NewOtelValueWithDefaults instantiates a new OtelValue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelValue) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelValue) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelValue) SetType(v string)`

SetType sets Type field to given value.


### GetValue

`func (o *OtelValue) GetValue() InstantNanoPrecision`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *OtelValue) GetValueOk() (*InstantNanoPrecision, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *OtelValue) SetValue(v InstantNanoPrecision)`

SetValue sets Value field to given value.


### GetNanos

`func (o *OtelValue) GetNanos() string`

GetNanos returns the Nanos field if non-nil, zero value otherwise.

### GetNanosOk

`func (o *OtelValue) GetNanosOk() (*string, bool)`

GetNanosOk returns a tuple with the Nanos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNanos

`func (o *OtelValue) SetNanos(v string)`

SetNanos sets Nanos field to given value.


### GetUnit

`func (o *OtelValue) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *OtelValue) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *OtelValue) SetUnit(v string)`

SetUnit sets Unit field to given value.


### GetTotalValidCount

`func (o *OtelValue) GetTotalValidCount() string`

GetTotalValidCount returns the TotalValidCount field if non-nil, zero value otherwise.

### GetTotalValidCountOk

`func (o *OtelValue) GetTotalValidCountOk() (*string, bool)`

GetTotalValidCountOk returns a tuple with the TotalValidCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalValidCount

`func (o *OtelValue) SetTotalValidCount(v string)`

SetTotalValidCount sets TotalValidCount field to given value.


### GetBuckets

`func (o *OtelValue) GetBuckets() []OtelHistogramBucket`

GetBuckets returns the Buckets field if non-nil, zero value otherwise.

### GetBucketsOk

`func (o *OtelValue) GetBucketsOk() (*[]OtelHistogramBucket, bool)`

GetBucketsOk returns a tuple with the Buckets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuckets

`func (o *OtelValue) SetBuckets(v []OtelHistogramBucket)`

SetBuckets sets Buckets field to given value.


### GetJson

`func (o *OtelValue) GetJson() string`

GetJson returns the Json field if non-nil, zero value otherwise.

### GetJsonOk

`func (o *OtelValue) GetJsonOk() (*string, bool)`

GetJsonOk returns a tuple with the Json field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJson

`func (o *OtelValue) SetJson(v string)`

SetJson sets Json field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


