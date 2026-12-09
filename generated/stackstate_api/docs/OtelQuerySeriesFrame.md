# OtelQuerySeriesFrame

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Series** | [**[]OtelQuerySeries**](OtelQuerySeries.md) |  | 

## Methods

### NewOtelQuerySeriesFrame

`func NewOtelQuerySeriesFrame(type_ string, series []OtelQuerySeries, ) *OtelQuerySeriesFrame`

NewOtelQuerySeriesFrame instantiates a new OtelQuerySeriesFrame object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQuerySeriesFrameWithDefaults

`func NewOtelQuerySeriesFrameWithDefaults() *OtelQuerySeriesFrame`

NewOtelQuerySeriesFrameWithDefaults instantiates a new OtelQuerySeriesFrame object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelQuerySeriesFrame) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelQuerySeriesFrame) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelQuerySeriesFrame) SetType(v string)`

SetType sets Type field to given value.


### GetSeries

`func (o *OtelQuerySeriesFrame) GetSeries() []OtelQuerySeries`

GetSeries returns the Series field if non-nil, zero value otherwise.

### GetSeriesOk

`func (o *OtelQuerySeriesFrame) GetSeriesOk() (*[]OtelQuerySeries, bool)`

GetSeriesOk returns a tuple with the Series field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeries

`func (o *OtelQuerySeriesFrame) SetSeries(v []OtelQuerySeries)`

SetSeries sets Series field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


