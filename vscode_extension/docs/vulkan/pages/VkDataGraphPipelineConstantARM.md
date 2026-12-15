[**VkDataGraphPipelineConstantARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantARM.html) — Structure specifying parameters of a data graph pipeline constant

The `VkDataGraphPipelineConstantARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph
typedef struct VkDataGraphPipelineConstantARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t id;
    const void* pConstantData;
} VkDataGraphPipelineConstantARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is a pointer to a structure extending this structure.
- `id` is the unique identifier of the graph constant this structure describes.
- `pConstantData` is a pointer to the data for this graph constant.

## Description

The size and layout of the data pointed to by `pConstantData` is specified by a specific structure in the `pNext` chain for each type of graph constant.

For graph constants of tensor type, the layout of the data is specified by a [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html) structure. The data **must** be laid out according to the following members of this structure:

- [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`tiling`
- [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`format`
- [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`dimensionCount`
- [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`pDimensions`
- [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`pStrides`

The presence of a [VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html) structure in the `pNext` chain has no impact on the expected layout of the data pointed to by `pConstantData`.

### Valid Usage

- If the `pNext` chain of this structure includes one or more [VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html) structures then it **must** also include a [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html) structure
- If the `pNext` chain of this structure includes one or more [VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html) structures then, for each structure, [VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html)::`dimension` **must** be less than [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`dimensionCount`
- If the `pNext` chain of this structure includes a [VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html) structure then, for each structure, [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`pDimensions`\[[VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html)::`dimension`] **must** be a multiple of [VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html)::`groupSize`
- If the `pNext` chain of this structure includes multiple [VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html) structures then no two structures **may** have their [VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html)::`dimension` member set to the same value
- If the `pNext` chain of this structure includes a [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html) structure, then its `usage` member **must** contain [VK\_TENSOR\_USAGE\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html)
- If the `pNext` chain of this structure includes a [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html) structure, then its `tiling` member **must** be [VK\_TENSOR\_TILING\_LINEAR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html)

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineShaderModuleCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineShaderModuleCreateInfoARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
