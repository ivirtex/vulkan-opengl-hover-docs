[**VkDataGraphPipelineInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineInfoARM.html) — Structure describing a data graph pipeline

The `VkDataGraphPipelineInfoARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph
typedef struct VkDataGraphPipelineInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkPipeline dataGraphPipeline;
} VkDataGraphPipelineInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `dataGraphPipeline` is a [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) handle.

### Valid Usage

- `dataGraphPipeline` **must** have been created with [vkCreateDataGraphPipelinesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDataGraphPipelinesARM.html)

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDataGraphPipelineAvailablePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelineAvailablePropertiesARM.html), [vkGetDataGraphPipelinePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelinePropertiesARM.html)
