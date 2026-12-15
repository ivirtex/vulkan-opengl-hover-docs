[**VkDataGraphPipelineResourceInfoImageLayoutARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineResourceInfoImageLayoutARM.html) — Structure specifying parameters of a graph pipeline image resource

The `VkDataGraphPipelineResourceInfoImageLayoutARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph_optical_flow
typedef struct VkDataGraphPipelineResourceInfoImageLayoutARM {
    VkStructureType sType;
    const void* pNext;
    VkImageLayout layout;
} VkDataGraphPipelineResourceInfoImageLayoutARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `layout` specifies the layout that the image subresource accessible from the view provided as a graph pipeline resource **must** be in at the time where the graph pipeline being created is dispatched.

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
