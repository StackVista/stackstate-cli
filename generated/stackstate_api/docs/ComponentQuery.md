# ComponentQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ResourceAttributes** | **map[string]string** | Set of key/value pairs providing extra contextual information. Keys are unique. | 
**SpanAttributes** | Pointer to **map[string]string** | Set of key/value pairs providing extra contextual information. Keys are unique. | [optional] 
**SpanName** | Pointer to **string** | A description of the span&#39;s operation. For example, the name can be a qualified method name or a file name and a line number where the operation is called | [optional] 
**SpanKind** | Pointer to [**SpanKind**](SpanKind.md) |  | [optional] 
**StatusCode** | Pointer to [**SpanStatusCode**](SpanStatusCode.md) |  | [optional] 
**StatusMessage** | Pointer to **string** | Human readable message for the status | [optional] 
**ScopeName** | Pointer to **string** | The name of the instrumentation scope for the span https://opentelemetry.io/docs/specs/otel/glossary/#instrumentation-scope | [optional] 
**ScopeVersion** | Pointer to **string** | The version for the instrumentation scope for the span https://opentelemetry.io/docs/specs/otel/glossary/#instrumentation-scope | [optional] 
**Instant** | Pointer to **int32** | Date/time representation in milliseconds since epoch (1970-01-01 00:00:00) | [optional] 

## Methods

### NewComponentQuery

`func NewComponentQuery(resourceAttributes map[string]string, ) *ComponentQuery`

NewComponentQuery instantiates a new ComponentQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewComponentQueryWithDefaults

`func NewComponentQueryWithDefaults() *ComponentQuery`

NewComponentQueryWithDefaults instantiates a new ComponentQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResourceAttributes

`func (o *ComponentQuery) GetResourceAttributes() map[string]string`

GetResourceAttributes returns the ResourceAttributes field if non-nil, zero value otherwise.

### GetResourceAttributesOk

`func (o *ComponentQuery) GetResourceAttributesOk() (*map[string]string, bool)`

GetResourceAttributesOk returns a tuple with the ResourceAttributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceAttributes

`func (o *ComponentQuery) SetResourceAttributes(v map[string]string)`

SetResourceAttributes sets ResourceAttributes field to given value.


### GetSpanAttributes

`func (o *ComponentQuery) GetSpanAttributes() map[string]string`

GetSpanAttributes returns the SpanAttributes field if non-nil, zero value otherwise.

### GetSpanAttributesOk

`func (o *ComponentQuery) GetSpanAttributesOk() (*map[string]string, bool)`

GetSpanAttributesOk returns a tuple with the SpanAttributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpanAttributes

`func (o *ComponentQuery) SetSpanAttributes(v map[string]string)`

SetSpanAttributes sets SpanAttributes field to given value.

### HasSpanAttributes

`func (o *ComponentQuery) HasSpanAttributes() bool`

HasSpanAttributes returns a boolean if a field has been set.

### GetSpanName

`func (o *ComponentQuery) GetSpanName() string`

GetSpanName returns the SpanName field if non-nil, zero value otherwise.

### GetSpanNameOk

`func (o *ComponentQuery) GetSpanNameOk() (*string, bool)`

GetSpanNameOk returns a tuple with the SpanName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpanName

`func (o *ComponentQuery) SetSpanName(v string)`

SetSpanName sets SpanName field to given value.

### HasSpanName

`func (o *ComponentQuery) HasSpanName() bool`

HasSpanName returns a boolean if a field has been set.

### GetSpanKind

`func (o *ComponentQuery) GetSpanKind() SpanKind`

GetSpanKind returns the SpanKind field if non-nil, zero value otherwise.

### GetSpanKindOk

`func (o *ComponentQuery) GetSpanKindOk() (*SpanKind, bool)`

GetSpanKindOk returns a tuple with the SpanKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpanKind

`func (o *ComponentQuery) SetSpanKind(v SpanKind)`

SetSpanKind sets SpanKind field to given value.

### HasSpanKind

`func (o *ComponentQuery) HasSpanKind() bool`

HasSpanKind returns a boolean if a field has been set.

### GetStatusCode

`func (o *ComponentQuery) GetStatusCode() SpanStatusCode`

GetStatusCode returns the StatusCode field if non-nil, zero value otherwise.

### GetStatusCodeOk

`func (o *ComponentQuery) GetStatusCodeOk() (*SpanStatusCode, bool)`

GetStatusCodeOk returns a tuple with the StatusCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusCode

`func (o *ComponentQuery) SetStatusCode(v SpanStatusCode)`

SetStatusCode sets StatusCode field to given value.

### HasStatusCode

`func (o *ComponentQuery) HasStatusCode() bool`

HasStatusCode returns a boolean if a field has been set.

### GetStatusMessage

`func (o *ComponentQuery) GetStatusMessage() string`

GetStatusMessage returns the StatusMessage field if non-nil, zero value otherwise.

### GetStatusMessageOk

`func (o *ComponentQuery) GetStatusMessageOk() (*string, bool)`

GetStatusMessageOk returns a tuple with the StatusMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusMessage

`func (o *ComponentQuery) SetStatusMessage(v string)`

SetStatusMessage sets StatusMessage field to given value.

### HasStatusMessage

`func (o *ComponentQuery) HasStatusMessage() bool`

HasStatusMessage returns a boolean if a field has been set.

### GetScopeName

`func (o *ComponentQuery) GetScopeName() string`

GetScopeName returns the ScopeName field if non-nil, zero value otherwise.

### GetScopeNameOk

`func (o *ComponentQuery) GetScopeNameOk() (*string, bool)`

GetScopeNameOk returns a tuple with the ScopeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopeName

`func (o *ComponentQuery) SetScopeName(v string)`

SetScopeName sets ScopeName field to given value.

### HasScopeName

`func (o *ComponentQuery) HasScopeName() bool`

HasScopeName returns a boolean if a field has been set.

### GetScopeVersion

`func (o *ComponentQuery) GetScopeVersion() string`

GetScopeVersion returns the ScopeVersion field if non-nil, zero value otherwise.

### GetScopeVersionOk

`func (o *ComponentQuery) GetScopeVersionOk() (*string, bool)`

GetScopeVersionOk returns a tuple with the ScopeVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopeVersion

`func (o *ComponentQuery) SetScopeVersion(v string)`

SetScopeVersion sets ScopeVersion field to given value.

### HasScopeVersion

`func (o *ComponentQuery) HasScopeVersion() bool`

HasScopeVersion returns a boolean if a field has been set.

### GetInstant

`func (o *ComponentQuery) GetInstant() int32`

GetInstant returns the Instant field if non-nil, zero value otherwise.

### GetInstantOk

`func (o *ComponentQuery) GetInstantOk() (*int32, bool)`

GetInstantOk returns a tuple with the Instant field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstant

`func (o *ComponentQuery) SetInstant(v int32)`

SetInstant sets Instant field to given value.

### HasInstant

`func (o *ComponentQuery) HasInstant() bool`

HasInstant returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


