[**VkPipelineInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineInfoKHR.html) — Structure describing a pipeline

The `VkPipelineInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_pipeline_executable_properties
typedef struct VkPipelineInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkPipeline pipeline;
} VkPipelineInfoKHR;
```

```c
// Provided by VK_EXT_pipeline_properties
// Equivalent to VkPipelineInfoKHR
typedef VkPipelineInfoKHR VkPipelineInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pipeline` is a `VkPipeline` handle.

## See Also

[VK\_EXT\_pipeline\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_properties.html), [VK\_KHR\_pipeline\_executable\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_executable_properties.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPipelineExecutablePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineExecutablePropertiesKHR.html), [vkGetPipelinePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelinePropertiesEXT.html)
