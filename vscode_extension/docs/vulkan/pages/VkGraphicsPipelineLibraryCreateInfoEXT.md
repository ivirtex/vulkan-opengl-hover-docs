[**VkGraphicsPipelineLibraryCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryCreateInfoEXT.html) — Structure specifying the subsets of the graphics pipeline being compiled

The `VkGraphicsPipelineLibraryCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_graphics_pipeline_library
typedef struct VkGraphicsPipelineLibraryCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkGraphicsPipelineLibraryFlagsEXT flags;
} VkGraphicsPipelineLibraryCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkGraphicsPipelineLibraryFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagBitsEXT.html) specifying the subsets of the graphics pipeline that are being compiled.

## Description

If a `VkGraphicsPipelineLibraryCreateInfoEXT` structure is included in the `pNext` chain of [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), it specifies the [subsets of the graphics pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets) being created, excluding any subsets from linked pipeline libraries. If the pipeline is created with pipeline libraries, state from those libraries is aggregated with said subset.

If this structure is omitted, and either [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html)::`flags` includes [VK\_PIPELINE\_CREATE\_LIBRARY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) or the [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html)::`pNext` chain includes a [VkPipelineLibraryCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLibraryCreateInfoKHR.html) structure with a `libraryCount` greater than `0`, it is as if `flags` is `0`. Otherwise if this structure is omitted, it is as if `flags` includes all possible subsets of the graphics pipeline (i.e. a [complete graphics pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-complete)).

## See Also

[VK\_EXT\_graphics\_pipeline\_library](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_graphics_pipeline_library.html), [VkGraphicsPipelineLibraryFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
