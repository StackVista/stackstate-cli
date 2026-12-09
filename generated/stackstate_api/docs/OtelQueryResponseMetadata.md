# OtelQueryResponseMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Diagnostics** | [**[]OtelQueryDiagnostic**](OtelQueryDiagnostic.md) |  | 
**Cost** | [**OtelQueryCost**](OtelQueryCost.md) |  | 

## Methods

### NewOtelQueryResponseMetadata

`func NewOtelQueryResponseMetadata(diagnostics []OtelQueryDiagnostic, cost OtelQueryCost, ) *OtelQueryResponseMetadata`

NewOtelQueryResponseMetadata instantiates a new OtelQueryResponseMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryResponseMetadataWithDefaults

`func NewOtelQueryResponseMetadataWithDefaults() *OtelQueryResponseMetadata`

NewOtelQueryResponseMetadataWithDefaults instantiates a new OtelQueryResponseMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDiagnostics

`func (o *OtelQueryResponseMetadata) GetDiagnostics() []OtelQueryDiagnostic`

GetDiagnostics returns the Diagnostics field if non-nil, zero value otherwise.

### GetDiagnosticsOk

`func (o *OtelQueryResponseMetadata) GetDiagnosticsOk() (*[]OtelQueryDiagnostic, bool)`

GetDiagnosticsOk returns a tuple with the Diagnostics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiagnostics

`func (o *OtelQueryResponseMetadata) SetDiagnostics(v []OtelQueryDiagnostic)`

SetDiagnostics sets Diagnostics field to given value.


### GetCost

`func (o *OtelQueryResponseMetadata) GetCost() OtelQueryCost`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *OtelQueryResponseMetadata) GetCostOk() (*OtelQueryCost, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *OtelQueryResponseMetadata) SetCost(v OtelQueryCost)`

SetCost sets Cost field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


