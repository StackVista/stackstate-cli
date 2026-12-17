# OtelPropertyMapping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Kind** | **string** |  | 
**Source** | **string** | An expression that can produce any type.  Variables use it to store any type of value. For example, to store a boolean in a variable named  &#x60;inTestNamespace&#x60; assign it the expression &#x60;resource.attributes[&#39;service.namespace&#39;] &#x3D;&#x3D; &#39;test&#39;&#x60;. The variable can now be used directly in the conditions like this: &#x60;vars.inTestNamespace&#x60;. | 
**Target** | **string** | The key to store the value under. | 
**KeyPattern** | Pointer to **string** | Optional regex matched against each key of the map. Entries whose key does not match are skipped. Without a &#x60;keyPattern&#x60;, every entry is mapped.  | [optional] 
**TargetTemplate** | Pointer to **string** | Optional template for the target key. &#x60;${1}&#x60;, &#x60;${2}&#x60;, ... refer to capturing groups of the &#x60;keyPattern&#x60; and &#x60;${0}&#x60; to the whole match, which is the whole key when there is no &#x60;keyPattern&#x60;. Without a &#x60;targetTemplate&#x60;, the source key is used as is.  | [optional] 

## Methods

### NewOtelPropertyMapping

`func NewOtelPropertyMapping(kind string, source string, target string, ) *OtelPropertyMapping`

NewOtelPropertyMapping instantiates a new OtelPropertyMapping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelPropertyMappingWithDefaults

`func NewOtelPropertyMappingWithDefaults() *OtelPropertyMapping`

NewOtelPropertyMappingWithDefaults instantiates a new OtelPropertyMapping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKind

`func (o *OtelPropertyMapping) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *OtelPropertyMapping) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *OtelPropertyMapping) SetKind(v string)`

SetKind sets Kind field to given value.


### GetSource

`func (o *OtelPropertyMapping) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *OtelPropertyMapping) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *OtelPropertyMapping) SetSource(v string)`

SetSource sets Source field to given value.


### GetTarget

`func (o *OtelPropertyMapping) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *OtelPropertyMapping) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *OtelPropertyMapping) SetTarget(v string)`

SetTarget sets Target field to given value.


### GetKeyPattern

`func (o *OtelPropertyMapping) GetKeyPattern() string`

GetKeyPattern returns the KeyPattern field if non-nil, zero value otherwise.

### GetKeyPatternOk

`func (o *OtelPropertyMapping) GetKeyPatternOk() (*string, bool)`

GetKeyPatternOk returns a tuple with the KeyPattern field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyPattern

`func (o *OtelPropertyMapping) SetKeyPattern(v string)`

SetKeyPattern sets KeyPattern field to given value.

### HasKeyPattern

`func (o *OtelPropertyMapping) HasKeyPattern() bool`

HasKeyPattern returns a boolean if a field has been set.

### GetTargetTemplate

`func (o *OtelPropertyMapping) GetTargetTemplate() string`

GetTargetTemplate returns the TargetTemplate field if non-nil, zero value otherwise.

### GetTargetTemplateOk

`func (o *OtelPropertyMapping) GetTargetTemplateOk() (*string, bool)`

GetTargetTemplateOk returns a tuple with the TargetTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetTemplate

`func (o *OtelPropertyMapping) SetTargetTemplate(v string)`

SetTargetTemplate sets TargetTemplate field to given value.

### HasTargetTemplate

`func (o *OtelPropertyMapping) HasTargetTemplate() bool`

HasTargetTemplate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


