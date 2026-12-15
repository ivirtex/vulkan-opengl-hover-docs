[**VkDataGraphPipelineSessionBindPointRequirementsInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointRequirementsInfoARM.html) — Structure specifying info to query the bind point requirements of a data graph pipeline session

```c
// Provided by VK_ARM_data_graph
typedef struct VkDataGraphPipelineSessionBindPointRequirementsInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkDataGraphPipelineSessionARM session;
} VkDataGraphPipelineSessionBindPointRequirementsInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `session` is a [VkDataGraphPipelineSessionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionARM.html) specifying the data graph pipeline session whose bind point requirements are being queried.

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineSessionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDataGraphPipelineSessionBindPointRequirementsARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelineSessionBindPointRequirementsARM.html)
