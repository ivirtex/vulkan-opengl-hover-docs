[**VkSubpassShadingPipelineCreateInfoHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassShadingPipelineCreateInfoHUAWEI.html) — Structure specifying parameters of a newly created subpass shading pipeline

A subpass shading pipeline is a compute pipeline which **must** be called only in a subpass of a render pass with work dimensions specified by render area size. The subpass shading pipeline shader is a compute shader allowed to access input attachments specified in the calling subpass. To create a subpass shading pipeline, call [vkCreateComputePipelines](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateComputePipelines.html) with [VkSubpassShadingPipelineCreateInfoHUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassShadingPipelineCreateInfoHUAWEI.html) in the `pNext` chain of [VkComputePipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineCreateInfo.html).

The `VkSubpassShadingPipelineCreateInfoHUAWEI` structure is defined as:

```c
// Provided by VK_HUAWEI_subpass_shading
typedef struct VkSubpassShadingPipelineCreateInfoHUAWEI {
    VkStructureType sType;
    void* pNext;
    VkRenderPass renderPass;
    uint32_t subpass;
} VkSubpassShadingPipelineCreateInfoHUAWEI;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `renderPass` is a handle to a render pass object describing the environment in which the pipeline will be used. The pipeline **must** only be used with a render pass instance compatible with the one provided. See [Render Pass Compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-compatibility) for more information. The implementation **must** not access this object outside of the duration of the command this structure is passed to.
- `subpass` is the index of the subpass in the render pass where this pipeline will be used.

### Valid Usage

- `subpass` **must** be created with [VK\_PIPELINE\_BIND\_POINT\_SUBPASS\_SHADING\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) bind point

## See Also

[VK\_HUAWEI\_subpass\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_HUAWEI_subpass_shading.html), [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
