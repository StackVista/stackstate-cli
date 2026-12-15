# OtelHistogramBucket

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Lower** | Pointer to **string** | Inclusive bound in the histogram unit. Absent for the underflow bucket. | [optional] 
**Upper** | Pointer to **string** | Exclusive bound in the histogram unit. Absent for the overflow bucket. | [optional] 
**Count** | **string** | Exact observation count, as a decimal integer. | 

## Methods

### NewOtelHistogramBucket

`func NewOtelHistogramBucket(count string, ) *OtelHistogramBucket`

NewOtelHistogramBucket instantiates a new OtelHistogramBucket object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelHistogramBucketWithDefaults

`func NewOtelHistogramBucketWithDefaults() *OtelHistogramBucket`

NewOtelHistogramBucketWithDefaults instantiates a new OtelHistogramBucket object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLower

`func (o *OtelHistogramBucket) GetLower() string`

GetLower returns the Lower field if non-nil, zero value otherwise.

### GetLowerOk

`func (o *OtelHistogramBucket) GetLowerOk() (*string, bool)`

GetLowerOk returns a tuple with the Lower field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLower

`func (o *OtelHistogramBucket) SetLower(v string)`

SetLower sets Lower field to given value.

### HasLower

`func (o *OtelHistogramBucket) HasLower() bool`

HasLower returns a boolean if a field has been set.

### GetUpper

`func (o *OtelHistogramBucket) GetUpper() string`

GetUpper returns the Upper field if non-nil, zero value otherwise.

### GetUpperOk

`func (o *OtelHistogramBucket) GetUpperOk() (*string, bool)`

GetUpperOk returns a tuple with the Upper field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpper

`func (o *OtelHistogramBucket) SetUpper(v string)`

SetUpper sets Upper field to given value.

### HasUpper

`func (o *OtelHistogramBucket) HasUpper() bool`

HasUpper returns a boolean if a field has been set.

### GetCount

`func (o *OtelHistogramBucket) GetCount() string`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *OtelHistogramBucket) GetCountOk() (*string, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *OtelHistogramBucket) SetCount(v string)`

SetCount sets Count field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


