# PresentationTracesPerspective

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ShowTraces** | **bool** | Set to false on a more specific presentation to suppress a Traces perspective enabled by a less specific one. | 
**SpanFilter** | [**PresentationSpanFilter**](PresentationSpanFilter.md) |  | 

## Methods

### NewPresentationTracesPerspective

`func NewPresentationTracesPerspective(showTraces bool, spanFilter PresentationSpanFilter, ) *PresentationTracesPerspective`

NewPresentationTracesPerspective instantiates a new PresentationTracesPerspective object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPresentationTracesPerspectiveWithDefaults

`func NewPresentationTracesPerspectiveWithDefaults() *PresentationTracesPerspective`

NewPresentationTracesPerspectiveWithDefaults instantiates a new PresentationTracesPerspective object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetShowTraces

`func (o *PresentationTracesPerspective) GetShowTraces() bool`

GetShowTraces returns the ShowTraces field if non-nil, zero value otherwise.

### GetShowTracesOk

`func (o *PresentationTracesPerspective) GetShowTracesOk() (*bool, bool)`

GetShowTracesOk returns a tuple with the ShowTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowTraces

`func (o *PresentationTracesPerspective) SetShowTraces(v bool)`

SetShowTraces sets ShowTraces field to given value.


### GetSpanFilter

`func (o *PresentationTracesPerspective) GetSpanFilter() PresentationSpanFilter`

GetSpanFilter returns the SpanFilter field if non-nil, zero value otherwise.

### GetSpanFilterOk

`func (o *PresentationTracesPerspective) GetSpanFilterOk() (*PresentationSpanFilter, bool)`

GetSpanFilterOk returns a tuple with the SpanFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpanFilter

`func (o *PresentationTracesPerspective) SetSpanFilter(v PresentationSpanFilter)`

SetSpanFilter sets SpanFilter field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


