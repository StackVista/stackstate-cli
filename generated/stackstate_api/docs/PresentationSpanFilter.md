# PresentationSpanFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceName** | Pointer to **[]string** | Filter spans by service name | [optional] 
**SpanName** | Pointer to **[]string** | Filter spans by name | [optional] 
**Attributes** | Pointer to **map[string][]string** | Filter spans by 1 or more attributes | [optional] 
**SpanKind** | Pointer to [**[]SpanKind**](SpanKind.md) | Filter spans by kind | [optional] 
**SpanParentType** | Pointer to [**[]SpanParentType**](SpanParentType.md) | Filter spans by parent type | [optional] 
**StatusCode** | Pointer to [**[]SpanStatusCode**](SpanStatusCode.md) | Filter spans by status code | [optional] 
**DurationFromNanos** | Pointer to **int64** | Filter spans by duration &gt;&#x3D; value, in nanoseconds | [optional] 
**DurationToNanos** | Pointer to **int64** | Filter spans by duration &lt; value, in nanoseconds | [optional] 
**ScopeName** | Pointer to **[]string** | Filter spans by instrumentation scope name | [optional] 
**ScopeVersion** | Pointer to **[]string** | Filter spans by instrumentation scope version | [optional] 

## Methods

### NewPresentationSpanFilter

`func NewPresentationSpanFilter() *PresentationSpanFilter`

NewPresentationSpanFilter instantiates a new PresentationSpanFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPresentationSpanFilterWithDefaults

`func NewPresentationSpanFilterWithDefaults() *PresentationSpanFilter`

NewPresentationSpanFilterWithDefaults instantiates a new PresentationSpanFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceName

`func (o *PresentationSpanFilter) GetServiceName() []string`

GetServiceName returns the ServiceName field if non-nil, zero value otherwise.

### GetServiceNameOk

`func (o *PresentationSpanFilter) GetServiceNameOk() (*[]string, bool)`

GetServiceNameOk returns a tuple with the ServiceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceName

`func (o *PresentationSpanFilter) SetServiceName(v []string)`

SetServiceName sets ServiceName field to given value.

### HasServiceName

`func (o *PresentationSpanFilter) HasServiceName() bool`

HasServiceName returns a boolean if a field has been set.

### GetSpanName

`func (o *PresentationSpanFilter) GetSpanName() []string`

GetSpanName returns the SpanName field if non-nil, zero value otherwise.

### GetSpanNameOk

`func (o *PresentationSpanFilter) GetSpanNameOk() (*[]string, bool)`

GetSpanNameOk returns a tuple with the SpanName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpanName

`func (o *PresentationSpanFilter) SetSpanName(v []string)`

SetSpanName sets SpanName field to given value.

### HasSpanName

`func (o *PresentationSpanFilter) HasSpanName() bool`

HasSpanName returns a boolean if a field has been set.

### GetAttributes

`func (o *PresentationSpanFilter) GetAttributes() map[string][]string`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *PresentationSpanFilter) GetAttributesOk() (*map[string][]string, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *PresentationSpanFilter) SetAttributes(v map[string][]string)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *PresentationSpanFilter) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetSpanKind

`func (o *PresentationSpanFilter) GetSpanKind() []SpanKind`

GetSpanKind returns the SpanKind field if non-nil, zero value otherwise.

### GetSpanKindOk

`func (o *PresentationSpanFilter) GetSpanKindOk() (*[]SpanKind, bool)`

GetSpanKindOk returns a tuple with the SpanKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpanKind

`func (o *PresentationSpanFilter) SetSpanKind(v []SpanKind)`

SetSpanKind sets SpanKind field to given value.

### HasSpanKind

`func (o *PresentationSpanFilter) HasSpanKind() bool`

HasSpanKind returns a boolean if a field has been set.

### GetSpanParentType

`func (o *PresentationSpanFilter) GetSpanParentType() []SpanParentType`

GetSpanParentType returns the SpanParentType field if non-nil, zero value otherwise.

### GetSpanParentTypeOk

`func (o *PresentationSpanFilter) GetSpanParentTypeOk() (*[]SpanParentType, bool)`

GetSpanParentTypeOk returns a tuple with the SpanParentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpanParentType

`func (o *PresentationSpanFilter) SetSpanParentType(v []SpanParentType)`

SetSpanParentType sets SpanParentType field to given value.

### HasSpanParentType

`func (o *PresentationSpanFilter) HasSpanParentType() bool`

HasSpanParentType returns a boolean if a field has been set.

### GetStatusCode

`func (o *PresentationSpanFilter) GetStatusCode() []SpanStatusCode`

GetStatusCode returns the StatusCode field if non-nil, zero value otherwise.

### GetStatusCodeOk

`func (o *PresentationSpanFilter) GetStatusCodeOk() (*[]SpanStatusCode, bool)`

GetStatusCodeOk returns a tuple with the StatusCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusCode

`func (o *PresentationSpanFilter) SetStatusCode(v []SpanStatusCode)`

SetStatusCode sets StatusCode field to given value.

### HasStatusCode

`func (o *PresentationSpanFilter) HasStatusCode() bool`

HasStatusCode returns a boolean if a field has been set.

### GetDurationFromNanos

`func (o *PresentationSpanFilter) GetDurationFromNanos() int64`

GetDurationFromNanos returns the DurationFromNanos field if non-nil, zero value otherwise.

### GetDurationFromNanosOk

`func (o *PresentationSpanFilter) GetDurationFromNanosOk() (*int64, bool)`

GetDurationFromNanosOk returns a tuple with the DurationFromNanos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationFromNanos

`func (o *PresentationSpanFilter) SetDurationFromNanos(v int64)`

SetDurationFromNanos sets DurationFromNanos field to given value.

### HasDurationFromNanos

`func (o *PresentationSpanFilter) HasDurationFromNanos() bool`

HasDurationFromNanos returns a boolean if a field has been set.

### GetDurationToNanos

`func (o *PresentationSpanFilter) GetDurationToNanos() int64`

GetDurationToNanos returns the DurationToNanos field if non-nil, zero value otherwise.

### GetDurationToNanosOk

`func (o *PresentationSpanFilter) GetDurationToNanosOk() (*int64, bool)`

GetDurationToNanosOk returns a tuple with the DurationToNanos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationToNanos

`func (o *PresentationSpanFilter) SetDurationToNanos(v int64)`

SetDurationToNanos sets DurationToNanos field to given value.

### HasDurationToNanos

`func (o *PresentationSpanFilter) HasDurationToNanos() bool`

HasDurationToNanos returns a boolean if a field has been set.

### GetScopeName

`func (o *PresentationSpanFilter) GetScopeName() []string`

GetScopeName returns the ScopeName field if non-nil, zero value otherwise.

### GetScopeNameOk

`func (o *PresentationSpanFilter) GetScopeNameOk() (*[]string, bool)`

GetScopeNameOk returns a tuple with the ScopeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopeName

`func (o *PresentationSpanFilter) SetScopeName(v []string)`

SetScopeName sets ScopeName field to given value.

### HasScopeName

`func (o *PresentationSpanFilter) HasScopeName() bool`

HasScopeName returns a boolean if a field has been set.

### GetScopeVersion

`func (o *PresentationSpanFilter) GetScopeVersion() []string`

GetScopeVersion returns the ScopeVersion field if non-nil, zero value otherwise.

### GetScopeVersionOk

`func (o *PresentationSpanFilter) GetScopeVersionOk() (*[]string, bool)`

GetScopeVersionOk returns a tuple with the ScopeVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopeVersion

`func (o *PresentationSpanFilter) SetScopeVersion(v []string)`

SetScopeVersion sets ScopeVersion field to given value.

### HasScopeVersion

`func (o *PresentationSpanFilter) HasScopeVersion() bool`

HasScopeVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


