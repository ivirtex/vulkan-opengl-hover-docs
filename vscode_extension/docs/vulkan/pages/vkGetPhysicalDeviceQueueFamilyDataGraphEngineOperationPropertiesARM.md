[**vkGetPhysicalDeviceQueueFamilyDataGraphEngineOperationPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphEngineOperationPropertiesARM.html) — Query the properties of a data graph processing engine and operation set combination for a specific queue family of a physical device

To query the properties of a data graph processing engine and operation set combination for a specific queue family of a physical device, call:

```c
// Provided by VK_ARM_data_graph_instruction_set_tosa, VK_ARM_data_graph_optical_flow
VkResult vkGetPhysicalDeviceQueueFamilyDataGraphEngineOperationPropertiesARM(
    VkPhysicalDevice physicalDevice,
    uint32_t queueFamilyIndex,
    const VkQueueFamilyDataGraphPropertiesARM* pQueueFamilyDataGraphProperties,
    VkBaseOutStructure* pProperties);
```

## Parameters

- `physicalDevice` is the physical device to query.
- `queueFamilyIndex` is the index of the queue family being queried.
- `pQueueFamilyDataGraphProperties` is a pointer to a [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html) structure that selects the processing engine and operation set for which the properties are queried.
- `pProperties` is a pointer to a structure in which the properties are returned.

### Valid property queries for specific engines and operations

| Engine | Operation Type | Operation Name | Operation Version | Property structure |
|---|---|---|---|---|
| Any | Any | `TOSA.XXXXXX.X` where `X` is a digit between 0 and 9 | Any | [VkQueueFamilyDataGraphTOSAPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphTOSAPropertiesARM.html) |
| Any | Any | `OpticalFlow` | Any | [VkQueueFamilyDataGraphOpticalFlowPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphOpticalFlowPropertiesARM.html) |

### Valid Usage

- The [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html) structure pointed to by `pQueueFamilyDataGraphProperties` **must** have been obtained by a prior call to [vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM.html) with the same `physicalDevice` and `queueFamilyIndex`
- `pProperties` **must** be a valid structure of the appropriate type as defined in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#graphs-valid-engine-operation-queries](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#graphs-valid-engine-operation-queries)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_data\_graph\_instruction\_set\_tosa](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_instruction_set_tosa.html), [VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkBaseOutStructure](https://docs.vulkan.org/refpages/latest/refpages/source/VkBaseOutStructure.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html)
