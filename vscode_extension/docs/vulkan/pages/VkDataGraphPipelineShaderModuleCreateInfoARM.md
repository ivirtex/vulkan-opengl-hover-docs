[**VkDataGraphPipelineShaderModuleCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineShaderModuleCreateInfoARM.html) — Structure specifying shader module parameters of a newly created data graph pipeline

The `VkDataGraphPipelineShaderModuleCreateInfoARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph
typedef struct VkDataGraphPipelineShaderModuleCreateInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkShaderModule module;
    const char* pName;
    const VkSpecializationInfo* pSpecializationInfo;
    uint32_t constantCount;
    const VkDataGraphPipelineConstantARM* pConstants;
} VkDataGraphPipelineShaderModuleCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `module` is optionally a [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html) object containing the description of the graph.
- `pName` is a pointer to a null-terminated UTF-8 string specifying the graph entry point name for this pipeline.
- `pSpecializationInfo` is a pointer to a [VkSpecializationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpecializationInfo.html) structure as described in [Specialization Constants](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-specialization-constants), or `NULL`.
- `constantCount` is the length of the `pConstants` array.
- `pConstants` is a pointer to an array of [VkDataGraphPipelineConstantARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantARM.html) structures.

## Description

If `module` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), the pipeline’s graph is defined by `module`. If `module` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), the pipeline’s graph is defined by the chained [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html).

### Valid Usage

- If the [`dataGraphSpecializationConstants`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dataGraphSpecializationConstants) feature is not enabled then `pSpecializationInfo` **must** be `NULL` and `module` **must** not contain any `OpSpec*` instructions
- `pName` **must** be the name of an `OpGraphEntryPointARM` in `module`
- If the `pNext` chain includes a [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) structure, then `module` **must** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- If the `pNext` chain does not include a [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) structure, then `module` **must** be a valid [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html)

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineConstantARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantARM.html), [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html), [VkSpecializationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpecializationInfo.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
