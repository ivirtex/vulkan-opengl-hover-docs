[**VkDataGraphPipelineCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html) — Structure specifying parameters of a newly created data graph pipeline

The `VkDataGraphPipelineCreateInfoARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph
typedef struct VkDataGraphPipelineCreateInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkPipelineCreateFlags2 flags;
    VkPipelineLayout layout;
    uint32_t resourceInfoCount;
    const VkDataGraphPipelineResourceInfoARM* pResourceInfos;
} VkDataGraphPipelineCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkPipelineCreateFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifying how the pipeline will be generated.
- `layout` is the description of binding locations used by both the pipeline and descriptor sets used with the pipeline.
- `resourceInfoCount` is the length of the `pResourceInfos` array.
- `pResourceInfos` is a pointer to an array of [VkDataGraphPipelineResourceInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineResourceInfoARM.html) structures.

## Description

Applications **can** create a data graph pipeline entirely from data present in a pipeline cache. This is done by including a [VkDataGraphPipelineIdentifierCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineIdentifierCreateInfoARM.html) structure in the `pNext` chain. If the required data is not found in the pipeline cache, creating the data graph pipeline is not possible and the implementation **must** fail as specified by [VK\_PIPELINE\_CREATE\_FAIL\_ON\_PIPELINE\_COMPILE\_REQUIRED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html).

Applications **can** create a data graph pipeline without providing a pipeline cache or shader module by invoking one of the models provided by the implementation. This is done by including [VkDataGraphPipelineBuiltinModelCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineBuiltinModelCreateInfoQCOM.html) in the `pNext` chain.

When an identifier or built-in model is used to create a data graph pipeline, implementations **may** fail pipeline creation with [VK\_PIPELINE\_COMPILE\_REQUIRED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) for any reason.

The data graph engines for this pipeline **can** be selected by including a [VkDataGraphProcessingEngineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphProcessingEngineCreateInfoARM.html) to the `pNext` chain of this structure. Otherwise, [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_DEFAULT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) will be used as the sole data graph engine.

The data graph operations that this pipeline uses **must** be supported for the data graph engines selected for this pipeline as retrieved by [vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html#_description)

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineResourceInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineResourceInfoARM.html), [VkPipelineCreateFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlags2.html), [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateDataGraphPipelinesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDataGraphPipelinesARM.html)
