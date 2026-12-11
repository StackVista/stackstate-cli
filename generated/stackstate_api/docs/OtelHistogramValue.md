# OtelHistogramValue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Unit** | **string** |  | 
**TotalValidCount** | **string** | The sum of all bucket counts, as a decimal integer. | 
**Buckets** | [**[]OtelHistogramBucket**](OtelHistogramBucket.md) |  | 

## Methods

### NewOtelHistogramValue

`func NewOtelHistogramValue(type_ string, unit string, totalValidCount string, buckets []OtelHistogramBucket, ) *OtelHistogramValue`

NewOtelHistogramValue instantiates a new OtelHistogramValue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelHistogramValueWithDefaults

`func NewOtelHistogramValueWithDefaults() *OtelHistogramValue`

NewOtelHistogramValueWithDefaults instantiates a new OtelHistogramValue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelHistogramValue) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelHistogramValue) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelHistogramValue) SetType(v string)`

SetType sets Type field to given value.


### GetUnit

`func (o *OtelHistogramValue) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *OtelHistogramValue) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *OtelHistogramValue) SetUnit(v string)`

SetUnit sets Unit field to given value.


### GetTotalValidCount

`func (o *OtelHistogramValue) GetTotalValidCount() string`

GetTotalValidCount returns the TotalValidCount field if non-nil, zero value otherwise.

### GetTotalValidCountOk

`func (o *OtelHistogramValue) GetTotalValidCountOk() (*string, bool)`

GetTotalValidCountOk returns a tuple with the TotalValidCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalValidCount

`func (o *OtelHistogramValue) SetTotalValidCount(v string)`

SetTotalValidCount sets TotalValidCount field to given value.


### GetBuckets

`func (o *OtelHistogramValue) GetBuckets() []OtelHistogramBucket`

GetBuckets returns the Buckets field if non-nil, zero value otherwise.

### GetBucketsOk

`func (o *OtelHistogramValue) GetBucketsOk() (*[]OtelHistogramBucket, bool)`

GetBucketsOk returns a tuple with the Buckets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuckets

`func (o *OtelHistogramValue) SetBuckets(v []OtelHistogramBucket)`

SetBuckets sets Buckets field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


