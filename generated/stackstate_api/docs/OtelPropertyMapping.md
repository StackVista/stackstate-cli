# OtelPropertyMapping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Source** | **string** | An expression that can produce any type.  Variables use it to store any type of value. For example, to store a boolean in a variable named  &#x60;inTestNamespace&#x60; assign it the expression &#x60;resource.attributes[&#39;service.namespace&#39;] &#x3D;&#x3D; &#39;test&#39;&#x60;. The variable can now be used directly in the conditions like this: &#x60;vars.inTestNamespace&#x60;. | 
**Target** | **string** | Name of the target property key to which the value should be mapped. | 
**Pattern** | Pointer to **string** | Optional regex pattern applied to the source value. Capturing groups can be referenced in the target (e.g., ${1}). | [optional] 

## Methods

### NewOtelPropertyMapping

`func NewOtelPropertyMapping(source string, target string, ) *OtelPropertyMapping`

NewOtelPropertyMapping instantiates a new OtelPropertyMapping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelPropertyMappingWithDefaults

`func NewOtelPropertyMappingWithDefaults() *OtelPropertyMapping`

NewOtelPropertyMappingWithDefaults instantiates a new OtelPropertyMapping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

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


### GetPattern

`func (o *OtelPropertyMapping) GetPattern() string`

GetPattern returns the Pattern field if non-nil, zero value otherwise.

### GetPatternOk

`func (o *OtelPropertyMapping) GetPatternOk() (*string, bool)`

GetPatternOk returns a tuple with the Pattern field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPattern

`func (o *OtelPropertyMapping) SetPattern(v string)`

SetPattern sets Pattern field to given value.

### HasPattern

`func (o *OtelPropertyMapping) HasPattern() bool`

HasPattern returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


