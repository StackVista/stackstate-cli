# OtelTagMapping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Kind** | Pointer to **string** | &#x60;value&#x60; or &#x60;entries&#x60;, see OtelValueMapping and OtelEntriesMapping. Omit only for the compatibility form. | [optional] 
**Source** | **string** | An expression that can produce any type.  Variables use it to store any type of value. For example, to store a boolean in a variable named  &#x60;inTestNamespace&#x60; assign it the expression &#x60;resource.attributes[&#39;service.namespace&#39;] &#x3D;&#x3D; &#39;test&#39;&#x60;. The variable can now be used directly in the conditions like this: &#x60;vars.inTestNamespace&#x60;. | 
**Target** | Pointer to **string** | For &#x60;kind: value&#x60; and the compatibility form, the tag key. Not used with &#x60;kind: entries&#x60;. | [optional] 
**KeyPattern** | Pointer to **string** | For &#x60;kind: entries&#x60;, see OtelEntriesMapping. | [optional] 
**TargetTemplate** | Pointer to **string** | For &#x60;kind: entries&#x60;, see OtelEntriesMapping. | [optional] 
**Pattern** | Pointer to **string** | Compatibility form only: regex applied to the keys of the source map. Capturing groups can be referenced in the target (e.g., ${1}). Use &#x60;kind: entries&#x60; with a &#x60;keyPattern&#x60; instead.  | [optional] 

## Methods

### NewOtelTagMapping

`func NewOtelTagMapping(source string, ) *OtelTagMapping`

NewOtelTagMapping instantiates a new OtelTagMapping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelTagMappingWithDefaults

`func NewOtelTagMappingWithDefaults() *OtelTagMapping`

NewOtelTagMappingWithDefaults instantiates a new OtelTagMapping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKind

`func (o *OtelTagMapping) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *OtelTagMapping) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *OtelTagMapping) SetKind(v string)`

SetKind sets Kind field to given value.

### HasKind

`func (o *OtelTagMapping) HasKind() bool`

HasKind returns a boolean if a field has been set.

### GetSource

`func (o *OtelTagMapping) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *OtelTagMapping) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *OtelTagMapping) SetSource(v string)`

SetSource sets Source field to given value.


### GetTarget

`func (o *OtelTagMapping) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *OtelTagMapping) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *OtelTagMapping) SetTarget(v string)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *OtelTagMapping) HasTarget() bool`

HasTarget returns a boolean if a field has been set.

### GetKeyPattern

`func (o *OtelTagMapping) GetKeyPattern() string`

GetKeyPattern returns the KeyPattern field if non-nil, zero value otherwise.

### GetKeyPatternOk

`func (o *OtelTagMapping) GetKeyPatternOk() (*string, bool)`

GetKeyPatternOk returns a tuple with the KeyPattern field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyPattern

`func (o *OtelTagMapping) SetKeyPattern(v string)`

SetKeyPattern sets KeyPattern field to given value.

### HasKeyPattern

`func (o *OtelTagMapping) HasKeyPattern() bool`

HasKeyPattern returns a boolean if a field has been set.

### GetTargetTemplate

`func (o *OtelTagMapping) GetTargetTemplate() string`

GetTargetTemplate returns the TargetTemplate field if non-nil, zero value otherwise.

### GetTargetTemplateOk

`func (o *OtelTagMapping) GetTargetTemplateOk() (*string, bool)`

GetTargetTemplateOk returns a tuple with the TargetTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetTemplate

`func (o *OtelTagMapping) SetTargetTemplate(v string)`

SetTargetTemplate sets TargetTemplate field to given value.

### HasTargetTemplate

`func (o *OtelTagMapping) HasTargetTemplate() bool`

HasTargetTemplate returns a boolean if a field has been set.

### GetPattern

`func (o *OtelTagMapping) GetPattern() string`

GetPattern returns the Pattern field if non-nil, zero value otherwise.

### GetPatternOk

`func (o *OtelTagMapping) GetPatternOk() (*string, bool)`

GetPatternOk returns a tuple with the Pattern field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPattern

`func (o *OtelTagMapping) SetPattern(v string)`

SetPattern sets Pattern field to given value.

### HasPattern

`func (o *OtelTagMapping) HasPattern() bool`

HasPattern returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


