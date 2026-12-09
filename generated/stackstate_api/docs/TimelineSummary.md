# TimelineSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Buckets** | [**[]TimelineSummaryEventBucket**](TimelineSummaryEventBucket.md) |  | 
**HealthHistory** | [**[]TimelineSummaryHealthChange**](TimelineSummaryHealthChange.md) |  | 
**MutedIntervals** | [**[]MuteInterval**](MuteInterval.md) |  | 
**FromTime** | **int64** |  | 
**ServedTopologyTime** | Pointer to **int32** | The time, in milliseconds since epoch, of the topology the response was computed from. In live mode this can be older than the time in the request. | [optional] 

## Methods

### NewTimelineSummary

`func NewTimelineSummary(buckets []TimelineSummaryEventBucket, healthHistory []TimelineSummaryHealthChange, mutedIntervals []MuteInterval, fromTime int64, ) *TimelineSummary`

NewTimelineSummary instantiates a new TimelineSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimelineSummaryWithDefaults

`func NewTimelineSummaryWithDefaults() *TimelineSummary`

NewTimelineSummaryWithDefaults instantiates a new TimelineSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuckets

`func (o *TimelineSummary) GetBuckets() []TimelineSummaryEventBucket`

GetBuckets returns the Buckets field if non-nil, zero value otherwise.

### GetBucketsOk

`func (o *TimelineSummary) GetBucketsOk() (*[]TimelineSummaryEventBucket, bool)`

GetBucketsOk returns a tuple with the Buckets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuckets

`func (o *TimelineSummary) SetBuckets(v []TimelineSummaryEventBucket)`

SetBuckets sets Buckets field to given value.


### GetHealthHistory

`func (o *TimelineSummary) GetHealthHistory() []TimelineSummaryHealthChange`

GetHealthHistory returns the HealthHistory field if non-nil, zero value otherwise.

### GetHealthHistoryOk

`func (o *TimelineSummary) GetHealthHistoryOk() (*[]TimelineSummaryHealthChange, bool)`

GetHealthHistoryOk returns a tuple with the HealthHistory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHealthHistory

`func (o *TimelineSummary) SetHealthHistory(v []TimelineSummaryHealthChange)`

SetHealthHistory sets HealthHistory field to given value.


### GetMutedIntervals

`func (o *TimelineSummary) GetMutedIntervals() []MuteInterval`

GetMutedIntervals returns the MutedIntervals field if non-nil, zero value otherwise.

### GetMutedIntervalsOk

`func (o *TimelineSummary) GetMutedIntervalsOk() (*[]MuteInterval, bool)`

GetMutedIntervalsOk returns a tuple with the MutedIntervals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMutedIntervals

`func (o *TimelineSummary) SetMutedIntervals(v []MuteInterval)`

SetMutedIntervals sets MutedIntervals field to given value.


### GetFromTime

`func (o *TimelineSummary) GetFromTime() int64`

GetFromTime returns the FromTime field if non-nil, zero value otherwise.

### GetFromTimeOk

`func (o *TimelineSummary) GetFromTimeOk() (*int64, bool)`

GetFromTimeOk returns a tuple with the FromTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromTime

`func (o *TimelineSummary) SetFromTime(v int64)`

SetFromTime sets FromTime field to given value.


### GetServedTopologyTime

`func (o *TimelineSummary) GetServedTopologyTime() int32`

GetServedTopologyTime returns the ServedTopologyTime field if non-nil, zero value otherwise.

### GetServedTopologyTimeOk

`func (o *TimelineSummary) GetServedTopologyTimeOk() (*int32, bool)`

GetServedTopologyTimeOk returns a tuple with the ServedTopologyTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServedTopologyTime

`func (o *TimelineSummary) SetServedTopologyTime(v int32)`

SetServedTopologyTime sets ServedTopologyTime field to given value.

### HasServedTopologyTime

`func (o *TimelineSummary) HasServedTopologyTime() bool`

HasServedTopologyTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


