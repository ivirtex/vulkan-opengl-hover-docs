[**VkPipelineViewportWScalingStateCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportWScalingStateCreateInfoNV.html) — Structure specifying parameters of a newly created pipeline viewport W scaling state

The `VkPipelineViewportWScalingStateCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_clip_space_w_scaling
typedef struct VkPipelineViewportWScalingStateCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkBool32 viewportWScalingEnable;
    uint32_t viewportCount;
    const VkViewportWScalingNV* pViewportWScalings;
} VkPipelineViewportWScalingStateCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `viewportWScalingEnable` controls whether viewport **W** scaling is enabled.
- `viewportCount` is the number of viewports used by **W** scaling, and **must** match the number of viewports in the pipeline if viewport **W** scaling is enabled.
- `pViewportWScalings` is a pointer to an array of [VkViewportWScalingNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportWScalingNV.html) structures defining the **W** scaling parameters for the corresponding viewports. If the viewport **W** scaling state is dynamic, this member is ignored.

## See Also

[VK\_NV\_clip\_space\_w\_scaling](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_clip_space_w_scaling.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkViewportWScalingNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportWScalingNV.html)
