[**vkGetPhysicalDeviceQueueFamilyDataGraphProcessingEnginePropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphProcessingEnginePropertiesARM.html) — Query the properties of a data graph processing engine for a specific queue family of a physical device

To query the properties of a data graph processing engine for a specific queue family of a physical device, call:

```c
// Provided by VK_ARM_data_graph
void vkGetPhysicalDeviceQueueFamilyDataGraphProcessingEnginePropertiesARM(
    VkPhysicalDevice physicalDevice,
    const VkPhysicalDeviceQueueFamilyDataGraphProcessingEngineInfoARM* pQueueFamilyDataGraphProcessingEngineInfo,
    VkQueueFamilyDataGraphProcessingEnginePropertiesARM* pQueueFamilyDataGraphProcessingEngineProperties);
```

## Parameters

- `physicalDevice` is the physical device to query.
- `pQueueFamilyDataGraphProcessingEngineInfo` is a pointer to a [VkPhysicalDeviceQueueFamilyDataGraphProcessingEngineInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceQueueFamilyDataGraphProcessingEngineInfoARM.html) structure that specifies the data graph processing engine and queue family to query.
- `pQueueFamilyDataGraphProcessingEngineProperties` is a pointer to a [VkQueueFamilyDataGraphProcessingEnginePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphProcessingEnginePropertiesARM.html) structure in which the queried properties are returned.

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkPhysicalDeviceQueueFamilyDataGraphProcessingEngineInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceQueueFamilyDataGraphProcessingEngineInfoARM.html), [VkQueueFamilyDataGraphProcessingEnginePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphProcessingEnginePropertiesARM.html)
