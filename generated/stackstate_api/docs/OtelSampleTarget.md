# OtelSampleTarget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Measure** | **string** | Alias declared for the measure in stats, even if its output column is renamed. For stats count() as n followed by n as total, use n. The measure must remain in the query result. Min/max samples match the extreme value, including infinity; a NaN result selects NaN inputs. Quantile samples are recent valid contributing inputs, not records nearest the selected percentile. Distinct counts select one representative per distinct value, subject to count and byte limits. Histogram samples belong to the selected bucket. | 
**Group** | [**[]OtelSampleGroupValue**](OtelSampleGroupValue.md) | Every field declared in by(...) and its value; empty for an ungrouped aggregate. Table group fields must remain in the query result, including through output renames. Series groups use their query field names; omitted by uses resource.identity. | 
**At** | Pointer to [**OtelSampleTargetAt**](OtelSampleTargetAt.md) |  | [optional] 
**Bucket** | Pointer to **int32** | Zero-based histogram bucket index; required for histogram measures and omitted otherwise. | [optional] 

## Methods

### NewOtelSampleTarget

`func NewOtelSampleTarget(measure string, group []OtelSampleGroupValue, ) *OtelSampleTarget`

NewOtelSampleTarget instantiates a new OtelSampleTarget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelSampleTargetWithDefaults

`func NewOtelSampleTargetWithDefaults() *OtelSampleTarget`

NewOtelSampleTargetWithDefaults instantiates a new OtelSampleTarget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMeasure

`func (o *OtelSampleTarget) GetMeasure() string`

GetMeasure returns the Measure field if non-nil, zero value otherwise.

### GetMeasureOk

`func (o *OtelSampleTarget) GetMeasureOk() (*string, bool)`

GetMeasureOk returns a tuple with the Measure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasure

`func (o *OtelSampleTarget) SetMeasure(v string)`

SetMeasure sets Measure field to given value.


### GetGroup

`func (o *OtelSampleTarget) GetGroup() []OtelSampleGroupValue`

GetGroup returns the Group field if non-nil, zero value otherwise.

### GetGroupOk

`func (o *OtelSampleTarget) GetGroupOk() (*[]OtelSampleGroupValue, bool)`

GetGroupOk returns a tuple with the Group field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroup

`func (o *OtelSampleTarget) SetGroup(v []OtelSampleGroupValue)`

SetGroup sets Group field to given value.


### GetAt

`func (o *OtelSampleTarget) GetAt() OtelSampleTargetAt`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *OtelSampleTarget) GetAtOk() (*OtelSampleTargetAt, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *OtelSampleTarget) SetAt(v OtelSampleTargetAt)`

SetAt sets At field to given value.

### HasAt

`func (o *OtelSampleTarget) HasAt() bool`

HasAt returns a boolean if a field has been set.

### GetBucket

`func (o *OtelSampleTarget) GetBucket() int32`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *OtelSampleTarget) GetBucketOk() (*int32, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *OtelSampleTarget) SetBucket(v int32)`

SetBucket sets Bucket field to given value.

### HasBucket

`func (o *OtelSampleTarget) HasBucket() bool`

HasBucket returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


