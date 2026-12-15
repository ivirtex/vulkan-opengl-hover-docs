[**VkPhysicalDeviceDataGraphProcessingEngineARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineARM.html) — Structure describing a data graph processing engine supported by a physical device

The `VkPhysicalDeviceDataGraphProcessingEngineARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph
typedef struct VkPhysicalDeviceDataGraphProcessingEngineARM {
    VkPhysicalDeviceDataGraphProcessingEngineTypeARM type;
    VkBool32 isForeign;
} VkPhysicalDeviceDataGraphProcessingEngineARM;
```

## Members

- `type` is a [VkPhysicalDeviceDataGraphProcessingEngineTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) that specifies the type of the processing engine.
- `isForeign` specifies whether the processing engine is foreign.

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDataGraphProcessingEngineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphProcessingEngineCreateInfoARM.html), [VkPhysicalDeviceDataGraphProcessingEngineTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html), [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html)
