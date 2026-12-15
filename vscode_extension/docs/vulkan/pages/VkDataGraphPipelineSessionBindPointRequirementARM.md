[**VkDataGraphPipelineSessionBindPointRequirementARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointRequirementARM.html) — Structure specifying the requirements of a bind point of a data graph pipeline session

```c
// Provided by VK_ARM_data_graph
typedef struct VkDataGraphPipelineSessionBindPointRequirementARM {
    VkStructureType sType;
    void* pNext;
    VkDataGraphPipelineSessionBindPointARM bindPoint;
    VkDataGraphPipelineSessionBindPointTypeARM bindPointType;
    uint32_t numObjects;
} VkDataGraphPipelineSessionBindPointRequirementARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `bindPoint` is a [VkDataGraphPipelineSessionBindPointARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html) specifying the data graph pipeline session bind point being required.
- `bindPointType` is a [VkDataGraphPipelineSessionBindPointTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointTypeARM.html) specifying the type of object required for `bindPoint`.
- `numObjects` is the number of objects required for `bindPoint`.

## Description

Implementations **must** always return 1 for `numObjects` if `bindPoint` is one of the following bind points:

- [VK\_DATA\_GRAPH\_PIPELINE\_SESSION\_BIND\_POINT\_TRANSIENT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html)
- [VK\_DATA\_GRAPH\_PIPELINE\_SESSION\_BIND\_POINT\_NEURAL\_ACCELERATOR\_STATISTICS\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html)

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineSessionBindPointARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html), [VkDataGraphPipelineSessionBindPointTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointTypeARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDataGraphPipelineSessionBindPointRequirementsARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelineSessionBindPointRequirementsARM.html)
