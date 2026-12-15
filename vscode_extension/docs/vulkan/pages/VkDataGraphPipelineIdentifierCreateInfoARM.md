[**VkDataGraphPipelineIdentifierCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineIdentifierCreateInfoARM.html) — Structure specifying an identifier for the newly created data graph pipeline

The `VkDataGraphPipelineIdentifierCreateInfoARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph
typedef struct VkDataGraphPipelineIdentifierCreateInfoARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t identifierSize;
    const uint8_t* pIdentifier;
} VkDataGraphPipelineIdentifierCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `identifierSize` is the size in bytes of the identifier data accessible via `pIdentifier`.
- `pIdentifier` is a pointer to `identifierSize` bytes of data that describe the pipeline being created.

## Description

The `pIdentifier` **can** be retrieved from the device by calling [vkGetDataGraphPipelinePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelinePropertiesARM.html) and searching the results for a [VkDataGraphPipelinePropertyQueryResultARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyQueryResultARM.html) structure with `property` set to [VK\_DATA\_GRAPH\_PIPELINE\_PROPERTY\_IDENTIFIER\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html).

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
