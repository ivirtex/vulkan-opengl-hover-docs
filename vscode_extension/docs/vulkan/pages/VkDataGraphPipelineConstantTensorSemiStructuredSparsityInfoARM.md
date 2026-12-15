[**VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html) — Structure specifying semi-structured sparsity parameters of a tensor data graph pipeline constant

The `VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph with VK_ARM_tensors
typedef struct VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t dimension;
    uint32_t zeroCount;
    uint32_t groupSize;
} VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `dimension` is the dimension of the tensor along which its data is sparse.
- `zeroCount` is the number of tensor elements that **must** be zero in every group of `groupSize` elements.
- `groupSize` is the number of tensor elements in a group.

## Description

> This extension does not provide applications with a way of knowing which combinations of `dimension`, `zeroCount`, and `groupSize` an implementation **can** take advantage of. Providing sparsity information for a graph constant is always valid and recommended, regardless of the specific combinations an implementation **can** take advantage of. When they **cannot** take advantage of the sparsity information, implementations will ignore it and treat the data as dense.

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
