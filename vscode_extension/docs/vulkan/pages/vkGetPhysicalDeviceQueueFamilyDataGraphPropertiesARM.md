[**vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM.html) — Query the data processing engines and the operations they support for a given queue family of a physical device

To query the data graph processing engines and operations they support for a specific queue family of a physical device, call:

```c
// Provided by VK_ARM_data_graph
VkResult vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM(
    VkPhysicalDevice physicalDevice,
    uint32_t queueFamilyIndex,
    uint32_t* pQueueFamilyDataGraphPropertyCount,
    VkQueueFamilyDataGraphPropertiesARM* pQueueFamilyDataGraphProperties);
```

## Parameters

- `physicalDevice` is the physical device to query.
- `queueFamilyIndex` is the index of the queue family being queried.
- `pQueueFamilyDataGraphPropertyCount` is a pointer to an integer related to the number of properties available or queried.
- `pQueueFamilyDataGraphProperties` is either `NULL` or a pointer to an array of [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html) structures.

## Description

If `pQueueFamilyDataGraphProperties` is `NULL`, then the number of properties available is returned in `pQueueFamilyDataGraphPropertyCount`. Otherwise, `pQueueFamilyDataGraphPropertyCount` **must** point to a variable set by the application to the number of elements in the `pQueueFamilyDataGraphProperties` array, and on return the variable is overwritten with the number of structures actually written to `pQueueFamilyDataGraphProperties`. If `pQueueFamilyDataGraphPropertyCount` is less than the number of properties available, at most `pQueueFamilyDataGraphPropertyCount` structures will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available properties were returned.

If the [dataGraphModel](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dataGraphModelQCOM) feature is supported, the implementation **must** return at least one property with engine type [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_NEURAL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) or [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_COMPUTE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html).

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html)
