[**VkDataGraphProcessingEngineCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphProcessingEngineCreateInfoARM.html) — Structure describing a collection of data graph processing engines for which the object being created is specialized

The `VkDataGraphProcessingEngineCreateInfoARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph
typedef struct VkDataGraphProcessingEngineCreateInfoARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t processingEngineCount;
    VkPhysicalDeviceDataGraphProcessingEngineARM* pProcessingEngines;
} VkDataGraphProcessingEngineCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `processingEngineCount` is the number of elements in `pProcessingEngines`.
- `pProcessingEngines` is a pointer to an array of `processingEngineCount` [VkPhysicalDeviceDataGraphProcessingEngineARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineARM.html) structures.

### Valid Usage

- The [`dataGraph`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dataGraph) feature **must** be enabled
- `pProcessingEngines` **must** not contain identical [VkPhysicalDeviceDataGraphProcessingEngineARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineARM.html) structures
- For each element of `pProcessingEngines`, its `type` member **must** be a valid [VkPhysicalDeviceDataGraphProcessingEngineTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) value
- If any element of `pProcessingEngines` has a `type` of [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_NEURAL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) or [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_COMPUTE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) and `isForeign` set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), `processingEngineCount` **must** equal `1`
- If any element of `pProcessingEngines` has a `type` of [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_NEURAL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) or [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_COMPUTE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html), the [dataGraphModel](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dataGraphModelQCOM) feature **must** be enabled

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkPhysicalDeviceDataGraphProcessingEngineARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
