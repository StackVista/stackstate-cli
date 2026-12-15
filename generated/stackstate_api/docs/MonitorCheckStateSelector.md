# MonitorCheckStateSelector

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**CheckStateIdentifier** | **string** | The FullCheckStateId string identifying the targeted check state (see SyncedCheckState.identifier). | 

## Methods

### NewMonitorCheckStateSelector

`func NewMonitorCheckStateSelector(type_ string, checkStateIdentifier string, ) *MonitorCheckStateSelector`

NewMonitorCheckStateSelector instantiates a new MonitorCheckStateSelector object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorCheckStateSelectorWithDefaults

`func NewMonitorCheckStateSelectorWithDefaults() *MonitorCheckStateSelector`

NewMonitorCheckStateSelectorWithDefaults instantiates a new MonitorCheckStateSelector object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *MonitorCheckStateSelector) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorCheckStateSelector) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorCheckStateSelector) SetType(v string)`

SetType sets Type field to given value.


### GetCheckStateIdentifier

`func (o *MonitorCheckStateSelector) GetCheckStateIdentifier() string`

GetCheckStateIdentifier returns the CheckStateIdentifier field if non-nil, zero value otherwise.

### GetCheckStateIdentifierOk

`func (o *MonitorCheckStateSelector) GetCheckStateIdentifierOk() (*string, bool)`

GetCheckStateIdentifierOk returns a tuple with the CheckStateIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckStateIdentifier

`func (o *MonitorCheckStateSelector) SetCheckStateIdentifier(v string)`

SetCheckStateIdentifier sets CheckStateIdentifier field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


