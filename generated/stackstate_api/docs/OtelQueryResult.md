# OtelQueryResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Columns** | [**[]OtelQueryColumn**](OtelQueryColumn.md) |  | 
**Rows** | [**[][]OtelValue**]([]OtelValue.md) | Each row has one value per column, in column order. | 
**Series** | [**[]OtelQuerySeries**](OtelQuerySeries.md) |  | 

## Methods

### NewOtelQueryResult

`func NewOtelQueryResult(type_ string, columns []OtelQueryColumn, rows [][]OtelValue, series []OtelQuerySeries, ) *OtelQueryResult`

NewOtelQueryResult instantiates a new OtelQueryResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryResultWithDefaults

`func NewOtelQueryResultWithDefaults() *OtelQueryResult`

NewOtelQueryResultWithDefaults instantiates a new OtelQueryResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelQueryResult) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelQueryResult) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelQueryResult) SetType(v string)`

SetType sets Type field to given value.


### GetColumns

`func (o *OtelQueryResult) GetColumns() []OtelQueryColumn`

GetColumns returns the Columns field if non-nil, zero value otherwise.

### GetColumnsOk

`func (o *OtelQueryResult) GetColumnsOk() (*[]OtelQueryColumn, bool)`

GetColumnsOk returns a tuple with the Columns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColumns

`func (o *OtelQueryResult) SetColumns(v []OtelQueryColumn)`

SetColumns sets Columns field to given value.


### GetRows

`func (o *OtelQueryResult) GetRows() [][]OtelValue`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *OtelQueryResult) GetRowsOk() (*[][]OtelValue, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *OtelQueryResult) SetRows(v [][]OtelValue)`

SetRows sets Rows field to given value.


### GetSeries

`func (o *OtelQueryResult) GetSeries() []OtelQuerySeries`

GetSeries returns the Series field if non-nil, zero value otherwise.

### GetSeriesOk

`func (o *OtelQueryResult) GetSeriesOk() (*[]OtelQuerySeries, bool)`

GetSeriesOk returns a tuple with the Series field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeries

`func (o *OtelQueryResult) SetSeries(v []OtelQuerySeries)`

SetSeries sets Series field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


