# OtelQuerySeries

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Measure** | **string** |  | 
**ValueType** | [**OtelValueType**](OtelValueType.md) |  | 
**Unit** | Pointer to **string** | Declared unit of the numeric values. Values retain this unit without implicit rescaling. | [optional] 
**Labels** | [**[]OtelQuerySeriesLabel**](OtelQuerySeriesLabel.md) |  | 
**Samples** | [**[]OtelQuerySample**](OtelQuerySample.md) |  | 

## Methods

### NewOtelQuerySeries

`func NewOtelQuerySeries(measure string, valueType OtelValueType, labels []OtelQuerySeriesLabel, samples []OtelQuerySample, ) *OtelQuerySeries`

NewOtelQuerySeries instantiates a new OtelQuerySeries object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQuerySeriesWithDefaults

`func NewOtelQuerySeriesWithDefaults() *OtelQuerySeries`

NewOtelQuerySeriesWithDefaults instantiates a new OtelQuerySeries object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMeasure

`func (o *OtelQuerySeries) GetMeasure() string`

GetMeasure returns the Measure field if non-nil, zero value otherwise.

### GetMeasureOk

`func (o *OtelQuerySeries) GetMeasureOk() (*string, bool)`

GetMeasureOk returns a tuple with the Measure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasure

`func (o *OtelQuerySeries) SetMeasure(v string)`

SetMeasure sets Measure field to given value.


### GetValueType

`func (o *OtelQuerySeries) GetValueType() OtelValueType`

GetValueType returns the ValueType field if non-nil, zero value otherwise.

### GetValueTypeOk

`func (o *OtelQuerySeries) GetValueTypeOk() (*OtelValueType, bool)`

GetValueTypeOk returns a tuple with the ValueType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValueType

`func (o *OtelQuerySeries) SetValueType(v OtelValueType)`

SetValueType sets ValueType field to given value.


### GetUnit

`func (o *OtelQuerySeries) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *OtelQuerySeries) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *OtelQuerySeries) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *OtelQuerySeries) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### GetLabels

`func (o *OtelQuerySeries) GetLabels() []OtelQuerySeriesLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *OtelQuerySeries) GetLabelsOk() (*[]OtelQuerySeriesLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *OtelQuerySeries) SetLabels(v []OtelQuerySeriesLabel)`

SetLabels sets Labels field to given value.


### GetSamples

`func (o *OtelQuerySeries) GetSamples() []OtelQuerySample`

GetSamples returns the Samples field if non-nil, zero value otherwise.

### GetSamplesOk

`func (o *OtelQuerySeries) GetSamplesOk() (*[]OtelQuerySample, bool)`

GetSamplesOk returns a tuple with the Samples field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSamples

`func (o *OtelQuerySeries) SetSamples(v []OtelQuerySample)`

SetSamples sets Samples field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


