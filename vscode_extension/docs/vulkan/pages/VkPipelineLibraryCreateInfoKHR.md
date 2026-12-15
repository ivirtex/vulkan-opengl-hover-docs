[**VkPipelineLibraryCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLibraryCreateInfoKHR.html) — Structure specifying pipeline libraries to use when creating a pipeline

The `VkPipelineLibraryCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_pipeline_library
typedef struct VkPipelineLibraryCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t libraryCount;
    const VkPipeline* pLibraries;
} VkPipelineLibraryCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `libraryCount` is the number of pipeline libraries in `pLibraries`.
- `pLibraries` is a pointer to an array of [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) structures specifying pipeline libraries to use when creating a pipeline.

### Valid Usage

- Each element of `pLibraries` **must** have been created with [VK\_PIPELINE\_CREATE\_LIBRARY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- If any library in `pLibraries` was created with a shader stage with [VkPipelineShaderStageModuleIdentifierCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageModuleIdentifierCreateInfoEXT.html) and `identifierSize` not equal to 0, the pipeline **must** be created with the [VK\_PIPELINE\_CREATE\_FAIL\_ON\_PIPELINE\_COMPILE\_REQUIRED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) flag set

## See Also

[VK\_KHR\_pipeline\_library](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_library.html), [VkExecutionGraphPipelineCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineCreateInfoAMDX.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkRayTracingPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
