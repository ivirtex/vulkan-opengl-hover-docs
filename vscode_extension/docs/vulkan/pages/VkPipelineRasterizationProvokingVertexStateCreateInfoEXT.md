[**VkPipelineRasterizationProvokingVertexStateCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationProvokingVertexStateCreateInfoEXT.html) — Structure specifying provoking vertex mode used by a graphics pipeline

For a given primitive topology, the pipeline’s provoking vertex mode determines which vertex is the provoking vertex. To specify the provoking vertex mode, include a `VkPipelineRasterizationProvokingVertexStateCreateInfoEXT` structure in the [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html)::`pNext` chain when creating the pipeline.

The `VkPipelineRasterizationProvokingVertexStateCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_provoking_vertex
typedef struct VkPipelineRasterizationProvokingVertexStateCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkProvokingVertexModeEXT provokingVertexMode;
} VkPipelineRasterizationProvokingVertexStateCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `provokingVertexMode` is a [VkProvokingVertexModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html) value selecting the provoking vertex mode.

## Description

If this structure is not provided when creating the pipeline, the pipeline will use the [VK\_PROVOKING\_VERTEX\_MODE\_FIRST\_VERTEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html) mode.

If the [`provokingVertexModePerPipeline`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-provokingVertexModePerPipeline) limit is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then all pipelines bound within a render pass instance **must** have the same `provokingVertexMode`.

### Valid Usage

- If `provokingVertexMode` is [VK\_PROVOKING\_VERTEX\_MODE\_LAST\_VERTEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html), then the [`provokingVertexLast`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-provokingVertexLast) feature **must** be enabled

## See Also

[VK\_EXT\_provoking\_vertex](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_provoking_vertex.html), [VkProvokingVertexModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
